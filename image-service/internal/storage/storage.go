package storage

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// StorageProvider abstrae el almacenamiento de artefactos de imagen.
type StorageProvider interface {
	Save(ctx context.Context, category string, ext string, data []byte) (publicURL string, err error)
	Delete(ctx context.Context, publicURL string) error
}

// LocalDiskStorage implementa StorageProvider guardando archivos en el disco local y exponiéndolos vía URL estática.
type LocalDiskStorage struct {
	uploadDir     string
	publicBaseURL string
}

// NewLocalDiskStorage construye un proveedor de almacenamiento en disco.
func NewLocalDiskStorage(uploadDir, publicBaseURL string) *LocalDiskStorage {
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	if publicBaseURL == "" {
		publicBaseURL = "http://localhost:8002"
	}
	return &LocalDiskStorage{
		uploadDir:     uploadDir,
		publicBaseURL: publicBaseURL,
	}
}

func (s *LocalDiskStorage) Save(ctx context.Context, category string, ext string, data []byte) (string, error) {
	categoryDir := filepath.Join(s.uploadDir, category)
	if err := os.MkdirAll(categoryDir, 0755); err != nil {
		return "", fmt.Errorf("error creando directorio de almacenamiento para categoría %s: %w", category, err)
	}

	id := uuid.NewString()
	cleanExt := strings.TrimPrefix(ext, ".")
	fileName := fmt.Sprintf("%s.%s", id, cleanExt)
	targetPath := filepath.Join(categoryDir, fileName)

	if err := os.WriteFile(targetPath, data, 0644); err != nil {
		return "", fmt.Errorf("error escribiendo imagen en disco: %w", err)
	}

	publicURL := fmt.Sprintf("%s/uploads/%s/%s.%s", strings.TrimRight(s.publicBaseURL, "/"), category, id, cleanExt)
	return publicURL, nil
}

var allowedCategories = map[string]bool{
	"avatar":      true,
	"credentials": true,
	"word":        true,
	"sense":       true,
}

func (s *LocalDiskStorage) Delete(ctx context.Context, publicURL string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	raw := strings.TrimSpace(publicURL)
	if raw == "" || strings.Contains(raw, "\\") {
		return fmt.Errorf("invalid image URL")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid image URL: %w", err)
	}

	if strings.Contains(parsed.Path, "..") {
		return fmt.Errorf("invalid image path: path traversal not allowed")
	}

	const uploadsPrefix = "/uploads/"
	idx := strings.Index(parsed.Path, uploadsPrefix)
	if idx == -1 {
		return fmt.Errorf("invalid image URL: missing /uploads/ prefix")
	}

	rel := parsed.Path[idx+len(uploadsPrefix):]
	parts := strings.Split(rel, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid image path: expected <category>/<filename>")
	}

	category, filename := parts[0], parts[1]
	if !allowedCategories[category] {
		return fmt.Errorf("invalid image category: %q", category)
	}
	if filename == "" || filename == "." || filename == ".." || strings.ContainsAny(filename, "/\\") || filepath.Base(filename) != filename {
		return fmt.Errorf("invalid image filename")
	}

	absUploadDir, err := filepath.Abs(s.uploadDir)
	if err != nil {
		return fmt.Errorf("failed to resolve upload directory: %w", err)
	}
	absTarget, err := filepath.Abs(filepath.Join(absUploadDir, category, filename))
	if err != nil {
		return fmt.Errorf("failed to resolve target path: %w", err)
	}

	relCheck, err := filepath.Rel(absUploadDir, absTarget)
	if err != nil || relCheck == "." || strings.HasPrefix(relCheck, "..") || filepath.IsAbs(relCheck) {
		return fmt.Errorf("invalid image path: outside upload directory")
	}

	if err := os.Remove(absTarget); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("error deleting image from disk: %w", err)
	}
	return nil
}
