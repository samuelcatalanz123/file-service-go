# Servicio de archivos — Plan

**Goal:** App web en Go para subir y descargar archivos (multipart).
**Tech:** Go (net/http, os, io, path/filepath, html/template, go:embed). Sin deps externas.
Módulo: `github.com/samuelcatalanz123/file-service-go`. Commits autoría Samuel.

## Tareas
1. **storage (con prueba):** `internal/storage/storage.go` (Store, New, Save, List, Path, FileInfo+SizeHuman, safeName) + `storage_test.go` (guardar+listar; nombre con ruta se limpia).
2. **web:** `internal/web/handler.go` (GET /, POST /upload, GET /files/{name}) + `templates/index.html` (form multipart + lista) + `static/style.css`.
3. **main.go:** crea el Store (UPLOAD_DIR) y arranca el servidor (:8080/PORT).
4. **README + .gitignore (ignora /uploads).**
5. Verificar build/vet/test; subir/descargar un archivo de prueba; commits.

Self-review: cobertura del spec ✔ · sin placeholders ✔ · tipos consistentes
(Store, New, Save, List, Path, FileInfo, SizeHuman) ✔.
