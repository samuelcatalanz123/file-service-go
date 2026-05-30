// Package storage guarda y lista archivos en una carpeta del disco.
package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FileInfo describe un archivo subido.
type FileInfo struct {
	Name string
	Size int64
}

// SizeHuman muestra el tamaño en B, KB, MB... (fácil de leer).
func (f FileInfo) SizeHuman() string {
	const unidad = 1024
	if f.Size < unidad {
		return fmt.Sprintf("%d B", f.Size)
	}
	div, exp := int64(unidad), 0
	for n := f.Size / unidad; n >= unidad; n /= unidad {
		div *= unidad
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(f.Size)/float64(div), "KMGT"[exp])
}

// Store maneja una carpeta donde se guardan los archivos.
type Store struct {
	dir string
}

// New crea el Store y la carpeta si no existe.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// safeName quita cualquier ruta del nombre (evita escapar a otras carpetas).
func safeName(name string) string {
	return filepath.Base(name)
}

// Save guarda el contenido de r en un archivo con ese nombre.
func (s *Store) Save(name string, r io.Reader) error {
	dst, err := os.Create(filepath.Join(s.dir, safeName(name)))
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, r)
	return err
}

// List devuelve los archivos guardados (nombre y tamaño).
func (s *Store) List() ([]FileInfo, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var files []FileInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, FileInfo{Name: e.Name(), Size: info.Size()})
	}
	return files, nil
}

// Path devuelve la ruta en disco de un archivo (con el nombre ya limpio).
func (s *Store) Path(name string) string {
	return filepath.Join(s.dir, safeName(name))
}
