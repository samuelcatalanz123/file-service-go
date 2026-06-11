package web

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samuelcatalanz123/file-service-go/internal/storage"
)

// nuevoHandler crea un Handler con un almacenamiento en una carpeta temporal
// (así el test no ensucia el disco; t.TempDir() se borra solo al terminar).
func nuevoHandler(t *testing.T) *Handler {
	t.Helper()
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	h, err := New(store)
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	return h
}

// TestSubirYDescargar sube un archivo por POST /upload y luego lo descarga por
// GET /files/{name}, comprobando que el contenido se conserva.
func TestSubirYDescargar(t *testing.T) {
	h := nuevoHandler(t)

	// Construir una petición multipart con un archivo "hola.txt".
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "hola.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte("hola mundo")); err != nil {
		t.Fatal(err)
	}
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("upload: código %d, esperaba 303", rec.Code)
	}

	// Descargar y comprobar el contenido.
	req2 := httptest.NewRequest(http.MethodGet, "/files/hola.txt", nil)
	rec2 := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("download: código %d, esperaba 200", rec2.Code)
	}
	if got := rec2.Body.String(); !strings.Contains(got, "hola mundo") {
		t.Errorf("contenido descargado = %q, esperaba 'hola mundo'", got)
	}
}

// TestHome comprueba que la página principal responde 200.
func TestHome(t *testing.T) {
	h := nuevoHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("home: código %d, esperaba 200", rec.Code)
	}
}
