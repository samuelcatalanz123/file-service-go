package storage

import (
	"strings"
	"testing"
)

func TestSaveAndList(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := s.Save("hola.txt", strings.NewReader("contenido")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	files, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("esperaba 1 archivo, obtuve %d", len(files))
	}
	if files[0].Name != "hola.txt" {
		t.Errorf("Name = %q, esperaba hola.txt", files[0].Name)
	}
	if files[0].Size != int64(len("contenido")) {
		t.Errorf("Size = %d, esperaba %d", files[0].Size, len("contenido"))
	}
}

// TestSafeName comprueba que un nombre con ruta no "escapa" de la carpeta.
func TestSafeName(t *testing.T) {
	s, _ := New(t.TempDir())
	if err := s.Save("../../malicioso.txt", strings.NewReader("x")); err != nil {
		t.Fatalf("Save: %v", err)
	}
	files, _ := s.List()
	if len(files) != 1 || files[0].Name != "malicioso.txt" {
		t.Errorf("el nombre no se limpió bien: %+v", files)
	}
}
