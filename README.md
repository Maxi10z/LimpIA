# SmartCleaner

Aplicación de escritorio para Windows diseñada para analizar el almacenamiento de forma segura, identificar archivos potencialmente innecesarios y detectar duplicados mediante **Go**, **Wails v3**, **SQLite**, **React**, **TypeScript** y **Tailwind CSS**.

> **Estado actual:** Base arquitectónica inicial (`v0.1.0`). La eliminación física de archivos está deshabilitada intencionalmente y las vistas muestran datos de demostración claramente identificados hasta enlazar el backend con un escaneo real.

## Stack Tecnológico

**Backend**
- Go (Golang)
- Wails v3 (`github.com/wailsapp/wails/v3`)
- SQLite (`modernc.org/sqlite`) con migraciones automáticas
- Goroutines y canales para operaciones concurrentes
- `crypto/sha256` para verificación de duplicados
- `gopsutil/v4` para información del sistema y unidades

**Frontend**
- React 19 + TypeScript + Vite
- Tailwind CSS v4
- Zustand (estado global)
- React Router v7 (navegación)
- Recharts (gráficos)
- TanStack Table v8 (tablas con búsqueda y ordenamiento)
- Lucide React (iconografía)

## Arquitectura

Inspirada en arquitectura hexagonal, separando dominio, aplicación, infraestructura e interfaces:

```text
SmartCleaner/
├── backend/
│   ├── domain/            # Modelos y contratos (file, scan, duplicate, cleanup)
│   ├── application/       # Casos de uso (scanner, analyzer, duplicate_detector, cleanup_manager, system_info)
│   ├── infrastructure/    # Implementaciones (filesystem, database, hashing, windows, logging)
│   ├── interfaces/        # Servicio Wails v3 (desktop)
│   └── shared/            # Errores estructurados compartidos
├── frontend/
│   └── src/               # Componentes, páginas, stores, tipos, utilidades y estilos
├── build/
├── docs/
├── tests/
└── main.go                # Punto de entrada Wails v3
```

## Requisitos Previos

- Go 1.23+ (probado con Go 1.27.5 en Windows)
- Node.js 20+ y npm
- WebView2 Runtime (incluido en Windows 11)
- Opcional: CLI de Wails v3 (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)

## Instalación y Desarrollo

1. Instalar dependencias de Go:
   ```powershell
   go mod tidy
   ```
2. Instalar dependencias del frontend:
   ```powershell
   cd frontend
   npm install
   ```
3. Compilar el frontend (requerido antes de `go build` porque `main.go` embebe `frontend/dist`):
   ```powershell
   npm run build
   ```
4. Ejecutar en desarrollo:
   - Frontend aislado: `cd frontend && npm run dev`
   - Aplicación de escritorio: `go run .` (o `wails3 dev`)

## Pruebas y Calidad

**Backend (Go):**
```powershell
gofmt -l .
go test ./...
go build .
```

**Frontend (React/TypeScript):**
```powershell
cd frontend
npm run lint
npm run format:check
npm run test
npm run build
```

## Seguridad

- Nunca se eliminan archivos durante un escaneo.
- Ninguna operación destructiva se ejecuta sin autorización explícita (`Authorized: true`).
- Exclusión por defecto de directorios críticos de Windows (`Windows`, `Program Files`, `ProgramData`, `System Volume Information`, `$Recycle.Bin`, `Recovery`, `Boot`).
- No se siguen enlaces simbólicos ni junctions fuera de las ubicaciones autorizadas.
- La base de datos SQLite almacena únicamente metadatos, nunca el contenido de los archivos.
