package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// DefaultGeminiModel is the default model used when the user does not pick one.
	DefaultGeminiModel = "gemini-2.5-flash"
	geminiAPIBaseURL   = "https://generativelanguage.googleapis.com/v1beta/models"
)

// ChatMessage represents a single turn in the Gemini conversation history.
type ChatMessage struct {
	Role string `json:"role"` // "user" or "model"
	Text string `json:"text"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiGenerateRequest struct {
	SystemInstruction *geminiContent  `json:"system_instruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
}

type geminiGenerateResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

const geminiSystemPrompt = `Eres el asistente de IA integrado en LimpIA (aplicación de escritorio para Windows que ayuda a liberar espacio de forma segura).
Tu trabajo es responder en español de forma clara, concisa y práctica si un archivo, carpeta o ruta de Windows es segura de borrar o no.

Reglas:
- Si el usuario proporciona una o varias rutas, analiza cada una e indica claramente el nivel de riesgo (bajo, medio, alto o protegido/no borrar) y qué es ese archivo o carpeta.
- Nunca recomiendes borrar archivos críticos de Windows (System32, WinSxS, drivers, .dll/.sys del sistema, registro).
- Para archivos temporales o de caché, recomienda usar primero Cuarentena o la Papelera de reciclaje por si alguna app los está usando.
- Si no estás seguro de una ruta desconocida, recomienda no borrarla o moverla a cuarentena.
- Sé directo y fácil de leer.`

// AskGemini sends the user's question (and optional file path(s) + conversation history)
// to the Google Gemini API and returns a Reply.
func (s *Service) AskGemini(
	ctx context.Context,
	apiKey string,
	model string,
	question string,
	targetPath string,
	history []ChatMessage,
) (Reply, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	}
	if key == "" {
		return Reply{}, fmt.Errorf("falta la API key de Gemini. Configúrala en el ícono de engranaje o en la variable de entorno GEMINI_API_KEY")
	}

	chosenModel := strings.TrimSpace(model)
	if chosenModel == "" {
		chosenModel = DefaultGeminiModel
	}

	// Build conversation contents.
	var contents []geminiContent
	for _, msg := range history {
		text := strings.TrimSpace(msg.Text)
		if text == "" {
			continue
		}
		role := "user"
		if msg.Role == "model" || msg.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: text}},
		})
	}

	userPrompt := strings.TrimSpace(question)
	trimmedPath := strings.TrimSpace(targetPath)
	if trimmedPath != "" {
		if userPrompt == "" {
			userPrompt = fmt.Sprintf("¿Es seguro borrar estas rutas?\n%s", trimmedPath)
		} else {
			userPrompt = fmt.Sprintf("%s\n\nRutas a evaluar:\n%s", userPrompt, trimmedPath)
		}
	}
	if userPrompt == "" {
		return Reply{}, fmt.Errorf("escribe una pregunta o pega una ruta para consultar a Gemini")
	}

	contents = append(contents, geminiContent{
		Role:  "user",
		Parts: []geminiPart{{Text: userPrompt}},
	})

	reqBody := geminiGenerateRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{{Text: geminiSystemPrompt}},
		},
		Contents: contents,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return Reply{}, fmt.Errorf("error preparando la solicitud a Gemini: %w", err)
	}

	endpoint := fmt.Sprintf("%s/%s:generateContent?key=%s", geminiAPIBaseURL, chosenModel, key)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Reply{}, fmt.Errorf("error creando la solicitud HTTP: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Reply{}, fmt.Errorf("no se pudo conectar con Gemini: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Reply{}, fmt.Errorf("error leyendo la respuesta de Gemini: %w", err)
	}

	var parsed geminiGenerateResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Reply{}, fmt.Errorf("respuesta inválida de Gemini (HTTP %d)", resp.StatusCode)
	}
	if parsed.Error != nil {
		return Reply{}, fmt.Errorf("Gemini devolvió un error (%d): %s", parsed.Error.Code, parsed.Error.Message)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Reply{}, fmt.Errorf("Gemini devolvió HTTP %d", resp.StatusCode)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return Reply{}, fmt.Errorf("Gemini no devolvió texto en la respuesta")
	}

	var answerParts []string
	for _, p := range parsed.Candidates[0].Content.Parts {
		if t := strings.TrimSpace(p.Text); t != "" {
			answerParts = append(answerParts, t)
		}
	}
	answer := strings.Join(answerParts, "\n")

	reply := Reply{
		Answer:  answer,
		Summary: fmt.Sprintf("Respuesta de Gemini (%s)", chosenModel),
		Source:  "gemini",
		Model:   chosenModel,
	}

	// Enrich with local safety rules when a path is provided so risk badges and protected blocks stay accurate.
	if trimmedPath != "" {
		local := s.Ask(question, trimmedPath, nil)
		reply.Risk = local.Risk
		reply.SafeToDelete = local.SafeToDelete
		reply.Path = local.Path
		reply.SafePaths = local.SafePaths
		reply.ReviewPaths = local.ReviewPaths
	}

	return reply, nil
}
