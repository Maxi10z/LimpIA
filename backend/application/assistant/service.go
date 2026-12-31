package assistant

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smartcleaner/backend/domain/file"
	"smartcleaner/backend/infrastructure/windows"
)

// RiskLevel indicates how safe it is to delete a given file or path.
type RiskLevel string

const (
	RiskLow     RiskLevel = "low"
	RiskMedium  RiskLevel = "medium"
	RiskHigh    RiskLevel = "high"
	RiskBlocked RiskLevel = "blocked"
)

// Reply is the structured response returned to the safety chat UI.
type Reply struct {
	Answer       string    `json:"answer"`
	Risk         RiskLevel `json:"risk"`
	SafeToDelete bool      `json:"safeToDelete"`
	Summary      string    `json:"summary"`
	Path         string    `json:"path,omitempty"`
	SafePaths    []string  `json:"safePaths,omitempty"`
	ReviewPaths  []string  `json:"reviewPaths,omitempty"`
	Source       string    `json:"source,omitempty"`
	Model        string    `json:"model,omitempty"`
}

// Service evaluates file safety using deterministic local rules.
// It is designed so an optional LLM provider (Gemini, Ollama, etc.) can be plugged in later.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// Ask analyzes the user's question and optional file path to explain how safe it is to delete.
func (s *Service) Ask(question string, targetPath string, entry *file.FileEntry) Reply {
	q := strings.ToLower(strings.TrimSpace(question))
	cleanPath := strings.TrimSpace(targetPath)
	if cleanPath != "" {
		cleanPath = filepath.Clean(cleanPath)
	}

	// 1. If one or more paths are provided, evaluate them (supports batch multi-line paste).
	if raw := strings.TrimSpace(targetPath); raw != "" {
		paths := splitPaths(raw)
		if len(paths) > 1 {
			return s.askBatch(question, paths)
		}
		cleanPath = filepath.Clean(paths[0])
		lowerPath := strings.ToLower(cleanPath)
		ext := strings.ToLower(filepath.Ext(cleanPath))
		if entry != nil && entry.Extension != "" {
			ext = strings.ToLower(entry.Extension)
		}

		// Check if it is an explicitly allowed Windows temp/cache folder.
		if windows.IsAllowedTempPath(cleanPath) || isUserTempPath(lowerPath) {
			return s.buildTempReply(cleanPath, lowerPath, ext)
		}

		// Check critical protected system paths, installed apps, internal AppData, and dot/tool dirs.
		if windows.IsProtectedPath(cleanPath, windows.AllProtectedPaths()) ||
			windows.IsAppDataInternalPath(cleanPath) ||
			windows.IsProtectedDotOrToolDir(cleanPath, false) {
			return Reply{
				Path:         cleanPath,
				Risk:         RiskBlocked,
				SafeToDelete: false,
				Summary:      "Archivo o carpeta protegida",
				Answer: fmt.Sprintf(
					"No es seguro borrar `%s`. Esta ruta pertenece al sistema, a una aplicación instalada o a una carpeta de herramientas/repositorio (como `.git`, `.gemini`, `.gradle`, `AppData`) que LimpIA bloquea automáticamente.",
					cleanPath,
				),
			}
		}

		// Check by extension / category.
		switch ext {
		case ".tmp", ".temp", ".bak", ".old", ".dmp", ".log", ".cache", ".pf":
			return Reply{
				Path:         cleanPath,
				Risk:         RiskLow,
				SafeToDelete: true,
				Summary:      "Archivo temporal o caché",
				Answer: fmt.Sprintf(
					"Suele ser seguro borrar `%s` (extensión `%s`). Son archivos temporales, logs o caché que el sistema o las aplicaciones pueden volver a crear. Recomendación: envíalo primero a **cuarentena** o a la **Papelera** por si una app abierta lo está usando.",
					filepath.Base(cleanPath),
					ext,
				),
			}
		case ".exe", ".dll", ".sys", ".drv":
			return Reply{
				Path:         cleanPath,
				Risk:         RiskHigh,
				SafeToDelete: false,
				Summary:      "Ejecutable o biblioteca del sistema",
				Answer: fmt.Sprintf(
					"Ten mucha precaución con `%s` (`%s`). Los ejecutables y bibliotecas son necesarios para que programas o controladores funcionen. Si ya no usas el programa, es más seguro **desinstalarlo desde Configuración de Windows** en lugar de borrar el archivo suelto.",
					filepath.Base(cleanPath),
					ext,
				),
			}
		case ".msi", ".iso", ".dmg", ".pkg", ".deb":
			return Reply{
				Path:         cleanPath,
				Risk:         RiskLow,
				SafeToDelete: true,
				Summary:      "Instalador o imagen de disco",
				Answer: fmt.Sprintf(
					"Si ya instalaste el programa correspondiente, suele ser seguro borrar `%s` (`%s`). Si lo conservas como copia de respaldo para reinstalar sin internet, muévelo a la nube o a un disco externo.",
					filepath.Base(cleanPath),
					ext,
				),
			}
		case ".zip", ".rar", ".7z", ".tar", ".gz":
			return Reply{
				Path:         cleanPath,
				Risk:         RiskMedium,
				SafeToDelete: false,
				Summary:      "Archivo comprimido",
				Answer: fmt.Sprintf(
					"`%s` es un archivo comprimido. Revisa antes que ya hayas extraído y conservado su contenido en otro lugar antes de enviarlo a la Papelera o a cuarentena.",
					filepath.Base(cleanPath),
				),
			}
		case ".mp4", ".mkv", ".avi", ".mov", ".jpg", ".jpeg", ".png", ".pdf", ".doc", ".docx", ".xls", ".xlsx":
			return Reply{
				Path:         cleanPath,
				Risk:         RiskMedium,
				SafeToDelete: false,
				Summary:      "Archivo personal o multimedia",
				Answer: fmt.Sprintf(
					"`%s` parece ser un documento o archivo multimedia personal. LimpIA no recomienda borrarlo automáticamente: verifica su contenido y, si quieres liberar espacio, considera moverlo a cuarentena o hacer respaldo.",
					filepath.Base(cleanPath),
				),
			}
		}

		// Check metadata if available.
		if entry != nil && !entry.ModifiedAt.IsZero() && time.Since(entry.ModifiedAt) > 180*24*time.Hour {
			return Reply{
				Path:         cleanPath,
				Risk:         RiskMedium,
				SafeToDelete: false,
				Summary:      "Archivo antiguo sin clasificar",
				Answer: fmt.Sprintf(
					"`%s` lleva más de 180 días sin modificarse, pero no tiene una extensión temporal conocida. Revísalo antes de borrarlo y prefiere **cuarentena** para poder restaurarlo si hace falta.",
					filepath.Base(cleanPath),
				),
			}
		}

		return Reply{
			Path:         cleanPath,
			Risk:         RiskMedium,
			SafeToDelete: false,
			Summary:      "Riesgo medio — revisar antes de borrar",
			Answer: fmt.Sprintf(
				"No hay reglas que marquen `%s` como archivo temporal seguro ni como archivo crítico del sistema. Si no sabes qué programa lo creó, muévelo primero a **cuarentena** en lugar de eliminarlo.",
				filepath.Base(cleanPath),
			),
		}
	}

	// 2. General Q&A when no specific path is provided.
	switch {
	case strings.Contains(q, "prefetch") || strings.Contains(q, ".pf"):
		return Reply{
			Risk:         RiskLow,
			SafeToDelete: true,
			Summary:      "Prefetch de Windows — seguro con precaución",
			Answer:       "Los archivos en `C:\\Windows\\Prefetch` (`.pf`) ayudan a Windows a abrir programas más rápido. Borrarlos es seguro (Windows los regenera solos), pero puede hacer que las apps tarden un poco más en abrir las primeras veces.",
		}
	case strings.Contains(q, "temp") || strings.Contains(q, "%temp%"):
		return Reply{
			Risk:         RiskLow,
			SafeToDelete: true,
			Summary:      "Carpetas Temp / %TEMP% — bajo riesgo",
			Answer:       "Tanto `%TEMP%` (`AppData\\Local\\Temp`) como `C:\\Windows\\Temp` almacenan archivos temporales de instaladores y aplicaciones. En general es seguro limpiarlos; si un archivo está en uso, Windows simplemente impedirá borrarlo.",
		}
	case strings.Contains(q, "dll") || strings.Contains(q, "sys") || strings.Contains(q, "system32"):
		return Reply{
			Risk:         RiskBlocked,
			SafeToDelete: false,
			Summary:      "Archivos críticos — no borrar",
			Answer:       "Nunca borres archivos `.dll`, `.sys` ni nada dentro de `System32` de forma manual. Podrías romper programas o impedir que Windows arranque.",
		}
	case strings.Contains(q, "cuarentena") || strings.Contains(q, "papelera"):
		return Reply{
			Risk:         RiskLow,
			SafeToDelete: true,
			Summary:      "Recomendación de seguridad",
			Answer:       "LimpIA nunca borra archivos de forma permanente automáticamente. Siempre conviene usar **Cuarentena** (puedes restaurar desde Historial) o la **Papelera de reciclaje** antes de liberar espacio definitivamente.",
		}
	default:
		return Reply{
			Risk:         RiskMedium,
			SafeToDelete: false,
			Summary:      "Consulta general",
			Answer:       "Pega la ruta de un archivo arriba para analizar si es seguro borrarlo, o pregúntame sobre `Temp`, `%TEMP%`, `Prefetch`, `.dll`, instaladores o cuarentena.",
		}
	}
}

func (s *Service) buildTempReply(cleanPath, lowerPath, ext string) Reply {
	if strings.Contains(lowerPath, `\windows\prefetch`) || ext == ".pf" {
		return Reply{
			Path:         cleanPath,
			Risk:         RiskLow,
			SafeToDelete: true,
			Summary:      "Prefetch de Windows — bajo riesgo",
			Answer: fmt.Sprintf(
				"Es seguro borrar `%s`. Está en la carpeta **Prefetch** de Windows; el sistema volverá a crear los archivos necesarios automáticamente, aunque algunas apps pueden abrir ligeramente más lento la próxima vez.",
				filepath.Base(cleanPath),
			),
		}
	}
	if strings.Contains(lowerPath, `\softwaredistribution\download`) {
		return Reply{
			Path:         cleanPath,
			Risk:         RiskLow,
			SafeToDelete: true,
			Summary:      "Caché de Windows Update — bajo riesgo",
			Answer: fmt.Sprintf(
				"Suele ser seguro borrar `%s` si no hay una actualización de Windows instalándose en este momento. Es caché de descargas de Windows Update.",
				filepath.Base(cleanPath),
			),
		}
	}
	return Reply{
		Path:         cleanPath,
		Risk:         RiskLow,
		SafeToDelete: true,
		Summary:      "Archivo temporal — bajo riesgo",
		Answer: fmt.Sprintf(
			"Es generalmente seguro borrar `%s`. Pertenece a una carpeta temporal (`Temp` / `%%TEMP%%` / `CrashDumps`). Si alguna aplicación lo está usando en este momento, simplemente omítelo.",
			filepath.Base(cleanPath),
		),
	}
}

func splitPaths(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	parts := strings.Split(normalized, "\n")
	var out []string
	for _, p := range parts {
		trimmed := strings.Trim(strings.TrimSpace(p), `"`)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (s *Service) askBatch(question string, paths []string) Reply {
	var lowCount, medCount, highCount, blockedCount int
	var safePaths, reviewPaths []string

	for _, p := range paths {
		r := s.Ask(question, p, nil)
		switch r.Risk {
		case RiskLow:
			lowCount++
			safePaths = append(safePaths, p)
		case RiskMedium:
			medCount++
			reviewPaths = append(reviewPaths, fmt.Sprintf("[Medio] %s", p))
		case RiskHigh:
			highCount++
			reviewPaths = append(reviewPaths, fmt.Sprintf("[Alto] %s", p))
		case RiskBlocked:
			blockedCount++
			reviewPaths = append(reviewPaths, fmt.Sprintf("[Protegido] %s", p))
		}
	}

	overall := RiskLow
	safe := true
	if blockedCount > 0 {
		overall = RiskBlocked
		safe = false
	} else if highCount > 0 {
		overall = RiskHigh
		safe = false
	} else if medCount > 0 {
		overall = RiskMedium
		safe = false
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Analicé %d rutas:\n", len(paths))
	fmt.Fprintf(&b, "• Seguros (bajo riesgo): %d\n", lowCount)
	fmt.Fprintf(&b, "• Medio (revisar): %d\n", medCount)
	fmt.Fprintf(&b, "• Alto (precaución): %d\n", highCount)
	fmt.Fprintf(&b, "• Protegidos (no borrar): %d", blockedCount)

	if len(reviewPaths) == 0 {
		b.WriteString("\n\nTodas las rutas parecen seguras para enviar a cuarentena o a la Papelera.")
	}

	return Reply{
		Risk:         overall,
		SafeToDelete: safe,
		Summary:      fmt.Sprintf("Análisis por lote (%d rutas)", len(paths)),
		Answer:       b.String(),
		SafePaths:    safePaths,
		ReviewPaths:  reviewPaths,
	}
}

func isUserTempPath(lowerPath string) bool {
	if strings.Contains(lowerPath, `\appdata\local\temp`) ||
		strings.Contains(lowerPath, `\crashdumps`) ||
		strings.Contains(lowerPath, `\inetcache`) {
		return true
	}
	if tmp := os.TempDir(); tmp != "" {
		cleaned := strings.ToLower(filepath.Clean(tmp))
		return lowerPath == cleaned || strings.HasPrefix(lowerPath, cleaned+string(os.PathSeparator))
	}
	return false
}
