package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/config"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/database"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/handler"
	"github.com/chuiziqiu/ARena-GSB-eval/server/internal/router"
)

//go:embed web/templates/*.html
var templatesEmbed embed.FS

//go:embed web/static
var staticEmbed embed.FS

func main() {
	// Create sub-filesystems
	templatesFS, err := fs.Sub(templatesEmbed, "web/templates")
	if err != nil {
		log.Fatalf("Failed to create templates FS: %v", err)
	}
	staticFS, err := fs.Sub(staticEmbed, "web/static")
	if err != nil {
		log.Fatalf("Failed to create static FS: %v", err)
	}

	handler.SetEmbedFS(templatesFS, staticFS)

	// Initialize database
	log.Println("Initializing database...")
	if err := database.Init(config.DBPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Println("Database initialized successfully")

	// Create router
	r := router.New()

	// Start server
	addr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	log.Printf("ARena-GSB-eval server starting on http://%s", addr)
	log.Printf("  Student page: http://localhost:%d/student", config.Port)
	log.Printf("  Teacher page: http://localhost:%d/teacher", config.Port)
	log.Printf("  Admin page:   http://localhost:%d/admin", config.Port)
	log.Println()

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
