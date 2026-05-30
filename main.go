// file-service-go: una app web para subir y descargar archivos.
package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/samuelcatalanz123/file-service-go/internal/storage"
	"github.com/samuelcatalanz123/file-service-go/internal/web"
)

func main() {
	dir := envOr("UPLOAD_DIR", "uploads")
	store, err := storage.New(dir)
	if err != nil {
		log.Fatalf("no se pudo preparar la carpeta de subidas: %v", err)
	}

	h, err := web.New(store)
	if err != nil {
		log.Fatalf("no se pudo crear el handler: %v", err)
	}

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	slog.Info("servidor iniciado", "abre", "http://localhost"+addr, "carpeta", dir)
	if err := http.ListenAndServe(addr, h.Routes()); err != nil {
		log.Fatal(err)
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
