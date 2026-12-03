package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalDiskStorage(t *testing.T) {
	uploadDir := t.TempDir()
	baseURL := "http://localhost:8002"
	s := NewLocalDiskStorage(uploadDir, baseURL)

	ctx := context.Background()
	data := []byte("fake-image-bytes-content")

	url, err := s.Save(ctx, "avatar", "png", data)
	if err != nil {
		t.Fatalf("error guardando archivo: %v", err)
	}

	expectedPrefix := "http://localhost:8002/uploads/avatar/"
	if !strings.HasPrefix(url, expectedPrefix) {
		t.Errorf("URL esperada con prefijo %s, obtuvo: %s", expectedPrefix, url)
	}
	if !strings.HasSuffix(url, ".png") {
		t.Errorf("URL esperada con extensión .png, obtuvo: %s", url)
	}

	// Verificar que el archivo realmente existe en el disco
	filename := strings.TrimPrefix(url, expectedPrefix)
	savedPath := filepath.Join(uploadDir, "avatar", filename)

	readData, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("error leyendo archivo guardado en disco: %v", err)
	}
	if string(readData) != string(data) {
		t.Errorf("contenido leído no coincide con los datos guardados")
	}
}

func TestLocalDiskStorageRelativeBaseURL(t *testing.T) {
	uploadDir := t.TempDir()
	s := NewLocalDiskStorage(uploadDir, "/")

	url, err := s.Save(context.Background(), "dictionary", "webp", []byte("webp-bytes"))
	if err != nil {
		t.Fatalf("unexpected error saving file: %v", err)
	}

	expectedPrefix := "/uploads/dictionary/"
	if !strings.HasPrefix(url, expectedPrefix) {
		t.Errorf("expected relative URL prefix %q, got %q", expectedPrefix, url)
	}
	if !strings.HasSuffix(url, ".webp") {
		t.Errorf("expected .webp suffix, got %q", url)
	}
}
