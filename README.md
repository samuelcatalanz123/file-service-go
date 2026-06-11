# Servicio de archivos (Go)

[![CI](https://github.com/samuelcatalanz123/file-service-go/actions/workflows/ci.yml/badge.svg)](https://github.com/samuelcatalanz123/file-service-go/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

App web para **subir archivos** desde una página y **descargarlos** después.
Hecha en **Go**. Aprende a manejar subidas de archivos (`multipart/form-data`),
guardarlos en disco y servirlos.

## Uso

```bash
go run .
```

Abre **http://localhost:8080**, elige un archivo, súbelo y descárgalo desde la
lista. Los archivos se guardan en la carpeta `uploads/` (configurable con la
variable `UPLOAD_DIR`).

## Cómo funciona

- `internal/storage`: guarda los archivos en una carpeta (`Save`), los lista
  (`List`) y da su ruta (`Path`). Limpia el nombre con `filepath.Base` por
  seguridad (que nadie use `../` para escapar a otras carpetas).
- `internal/web`: la página (`GET /`), subir (`POST /upload`, lee `r.FormFile`) y
  descargar (`GET /files/{name}`, con `Content-Disposition: attachment`).

## Estructura

```
main.go                 arranque del servidor
internal/storage/       guardar/listar/localizar archivos + pruebas
internal/web/           subir, listar y descargar (handlers + plantilla)
```

## Pruebas

```bash
go test ./...
```

Las pruebas (con `t.TempDir()`) comprueban que un archivo guardado aparece en la
lista con su tamaño correcto, y que un nombre con `../` no escapa de la carpeta.

## Seguridad

- Nombres de archivo limpiados con `filepath.Base` (evita *path traversal*).
- Límite de tamaño con `ParseMultipartForm`.

## Stack

Go (net/http, os, io, path/filepath, html/template, go:embed).
