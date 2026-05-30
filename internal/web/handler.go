// Package web sirve la página para subir y descargar archivos.
package web

import (
	"embed"
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/samuelcatalanz123/file-service-go/internal/storage"
)

//go:embed templates/*.html static/*
var files embed.FS

// Handler sirve la web.
type Handler struct {
	tmpl  *template.Template
	store *storage.Store
}

// New crea el Handler con el almacén de archivos dado.
func New(store *storage.Store) (*Handler, error) {
	tmpl, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{tmpl: tmpl, store: store}, nil
}

// Routes monta las rutas.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("POST /upload", h.upload)
	mux.HandleFunc("GET /files/{name}", h.download)
	return mux
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.List()
	if err != nil {
		http.Error(w, "error del servidor", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "index.html", list); err != nil {
		http.Error(w, "error del servidor", http.StatusInternalServerError)
	}
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	// Hasta 20 MB en memoria; lo demás va a archivos temporales.
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		http.Error(w, "archivo demasiado grande o inválido", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	defer file.Close()

	if err := h.store.Save(header.Filename, file); err != nil {
		http.Error(w, "no se pudo guardar el archivo", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	// Content-Disposition: attachment hace que el navegador lo DESCARGUE.
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(name)+"\"")
	http.ServeFile(w, r, h.store.Path(name))
}
