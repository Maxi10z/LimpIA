package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"smartcleaner/backend/application/analyzer"
	"smartcleaner/backend/application/assistant"
	"smartcleaner/backend/application/cleanup_manager"
	"smartcleaner/backend/application/duplicate_detector"
	"smartcleaner/backend/application/scanner"
	"smartcleaner/backend/application/system_info"
	"smartcleaner/backend/infrastructure/database"
	"smartcleaner/backend/infrastructure/filesystem"
	"smartcleaner/backend/infrastructure/hashing"
	"smartcleaner/backend/infrastructure/logging"
	"smartcleaner/backend/infrastructure/windows"
	"smartcleaner/backend/interfaces/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	logger := logging.NewLogger(false)

	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	dbPath := filepath.Join(configDir, "SmartCleaner", "smartcleaner.db")

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open sqlite database: %v", err)
	}
	defer func() {
		if cerr := db.Close(); cerr != nil {
			logger.Error("failed to close database", "error", cerr)
		}
	}()

	scanRepo := database.NewScanRepository(db)
	fileRepo := database.NewFileRepository(db)
	dupRepo := database.NewDuplicateRepository(db)
	cleanupRepo := database.NewCleanupRepository(db)

	walker := filesystem.NewWalker()
	hasher := hashing.NewSHA256Hasher()
	safety := windows.NewProtectionAdapter()
	recycleBin := windows.NewRecycleBinAdapter()

	dupSvc := duplicate_detector.NewService(hasher, dupRepo, safety)
	scannerSvc := scanner.NewService(walker, walker, walker, safety, scanRepo, fileRepo, dupSvc, logger)
	analyzerSvc := analyzer.NewService(fileRepo, safety)
	cleanupSvc := cleanup_manager.NewService(cleanupRepo, safety, recycleBin)
	sysInfoSvc := system_info.NewService()
	assistantSvc := assistant.NewService(safety)

	desktopSvc := desktop.NewSmartCleanerService(
		logger,
		scannerSvc,
		analyzerSvc,
		dupSvc,
		cleanupSvc,
		sysInfoSvc,
		assistantSvc,
	)

	app := application.New(application.Options{
		Name:        "LimpIA",
		Description: "Análisis seguro de almacenamiento y recuperación de espacio para Windows",
		Services: []application.Service{
			application.NewService(desktopSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	desktopSvc.AttachApp(app)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "LimpIA",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(10, 12, 16),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		logger.Error("application exited with error", "error", err)
		log.Fatal(err)
	}
}
