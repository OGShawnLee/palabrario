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

func TestLocalDiskStorageDelete(t *testing.T) {
	uploadDir := t.TempDir()
	s := NewLocalDiskStorage(uploadDir, "https://img.palabrario.test")
	ctx := context.Background()

	savedURL, err := s.Save(ctx, "sense", "webp", []byte("sense-bytes"))
	if err != nil {
		t.Fatalf("unexpected error saving file: %v", err)
	}

	filename := strings.TrimPrefix(savedURL, "https://img.palabrario.test/uploads/sense/")
	savedPath := filepath.Join(uploadDir, "sense", filename)

	// Deleting an existing file removes it from disk (works with absolute or relative URL).
	if err := s.Delete(ctx, savedURL); err != nil {
		t.Fatalf("unexpected error deleting existing file: %v", err)
	}
	if _, err := os.Stat(savedPath); !os.IsNotExist(err) {
		t.Fatalf("expected file %s to be deleted, stat err: %v", savedPath, err)
	}

	// Deleting a nonexistent file is idempotent and returns nil.
	if err := s.Delete(ctx, "/uploads/sense/nonexistent-file.webp"); err != nil {
		t.Fatalf("expected nil for nonexistent file, got: %v", err)
	}

	// Create a sensitive file outside uploadDir to verify traversal never touches disk.
	outsideFile := filepath.Join(filepath.Dir(uploadDir), "outside-secret.txt")
	if err := os.WriteFile(outsideFile, []byte("keep"), 0644); err != nil {
		t.Fatalf("failed creating outside test file: %v", err)
	}

	invalidURLs := []string{
		"",
		"/uploads/../outside-secret.txt",
		"/uploads/sense/../../outside-secret.txt",
		"https://img.palabrario.test/uploads/sense/sub/file.webp",
		"/uploads/unknown/file.webp",
		"/not-uploads/sense/file.webp",
		"/uploads/sense/..\\outside.txt",
	}
	for _, invalid := range invalidURLs {
		if err := s.Delete(ctx, invalid); err == nil {
			t.Errorf("expected error for invalid URL %q, got nil", invalid)
		}
	}

	if _, err := os.Stat(outsideFile); err != nil {
		t.Fatalf("expected outside file to remain untouched, got stat err: %v", err)
	}
}
