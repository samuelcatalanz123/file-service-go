# Diseño: Servicio de archivos (Go)

**Fecha:** 2026-05-30 · **Estado:** Aprobado · **Autor:** Samuel (12º proyecto)

## Objetivo

Una app web para **subir archivos** desde una página y **descargarlos** después.
Objetivo de aprendizaje: manejar **subidas de archivos (multipart/form-data)** en
Go, guardarlos en disco y servirlos.

## Pantalla y rutas

- **Inicio** — `GET /`: formulario para subir un archivo + lista de los ya subidos
  (nombre, tamaño, enlace de descarga).
- **Subir** — `POST /upload`: recibe el archivo (`r.FormFile`) y lo guarda en disco.
- **Descargar** — `GET /files/{name}`: sirve el archivo para descargarlo.

## Arquitectura

```
file-service-go/
  main.go                 arranca el servidor; carpeta de subidas (UPLOAD_DIR)
  internal/storage/
    storage.go            Store sobre una carpeta: Save, List, Path; FileInfo + SizeHuman
    storage_test.go       prueba: guardar un archivo → aparece en List con su tamaño;
                          nombre con ruta se limpia (no escapa)
  internal/web/
    handler.go            GET / (lista+form), POST /upload, GET /files/{name}
    templates/index.html
    static/style.css
  README.md
```

- **storage.go:** `Store{dir}`, `New(dir)` (crea la carpeta); `safeName` =
  `filepath.Base` (evita rutas maliciosas); `Save(name, io.Reader)`;
  `List() []FileInfo`; `Path(name)`. `FileInfo{Name, Size}` con `SizeHuman()`
  (formatea bytes a B/KB/MB).
- **handler.go:** `upload` hace `ParseMultipartForm` + `FormFile("file")` + `Save`;
  `download` pone `Content-Disposition: attachment` y usa `http.ServeFile(Path)`.

## Seguridad (mentalidad DevSecOps)

- El nombre del archivo se limpia con `filepath.Base` tanto al guardar como al
  descargar → nadie puede usar `../../` para escapar a otras carpetas.
- Límite de tamaño en memoria (`ParseMultipartForm(20MB)`).

## Pruebas

- **storage_test.go:** `Save` + `List` devuelve el archivo con su tamaño correcto;
  un nombre tipo `../../x.txt` se guarda como `x.txt` (no escapa). Usa `t.TempDir()`.
- `go build/vet/test` limpios.

## Fuera de alcance (YAGNI)

Cuentas de usuario, borrar archivos, vista previa, almacenamiento en la nube.

## Criterios de éxito

1. `go run .` sirve en http://localhost:8080.
2. Subir un archivo lo guarda y aparece en la lista con su tamaño.
3. El enlace de descarga baja el archivo.
4. Un nombre con `../` no escapa de la carpeta de subidas.
5. La prueba de `storage` pasa.
