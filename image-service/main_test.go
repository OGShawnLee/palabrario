package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"palabrario/pkg/auth"
	"palabrario/pkg/models"
	"palabrario/pkg/response"
)

func generateTestJWT(t *testing.T, secret string) string {
	t.Helper()
	tokenService := auth.NewTokenService(secret, 24*time.Hour)
	user := &models.UserProfile{
		IDUser:        "test-user-uuid-1",
		Email:         "tester@palabrario.org",
		UserName:      "tester",
		Role:          models.RoleEditor,
		AnchorDialect: "MX",
	}
	token, err := tokenService.GenerateToken(user)
	if err != nil {
		t.Fatalf("error generando token de prueba: %v", err)
	}
	return token
}

func createMultipartBody(category, filename string, fileData []byte) (*bytes.Buffer, string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if category != "" {
		if err := writer.WriteField("category", category); err != nil {
			return nil, "", err
		}
	}

	if filename != "" || fileData != nil {
		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(fileData); err != nil {
			return nil, "", err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, "", err
	}

	return body, writer.FormDataContentType(), nil
}

func createSolidPNG(w, h int, c color.Color) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func createNSFWImage(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	// Variamos luminancia Y a través de múltiples bins asegurando tonos de piel en YCbCr y RGB
	luminances := []uint8{50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170, 180, 190, 200}
	for y := 0; y < h; y++ {
		lum := luminances[y%len(luminances)]
		r, g, b := color.YCbCrToRGB(lum, 105, 150)
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestImageService(t *testing.T) {
	jwtSecret := "super-test-secret-palabrario-2026"
	uploadDir := t.TempDir()

	var ts *httptest.Server
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv := NewServer(jwtSecret, uploadDir, ts.URL, 1) // 1 MB límite
		srv.ServeHTTP(w, r)
	})
	ts = httptest.NewServer(handler)
	defer ts.Close()

	validToken := generateTestJWT(t, jwtSecret)

	t.Run("1. 401 Unauthorized cuando falta token o es inválido", func(t *testing.T) {
		validImg := createSolidPNG(10, 10, color.RGBA{R: 50, G: 100, B: 150, A: 255})
		respNoAuth := postMultipartUpload(t, ts.URL, "", "avatar", "test.png", validImg)
		respNoAuth.Body.Close()
		if respNoAuth.StatusCode != http.StatusUnauthorized {
			t.Errorf("esperaba 401 Unauthorized sin token, obtuvo %d", respNoAuth.StatusCode)
		}

		respInvalid := postMultipartUpload(t, ts.URL, "token-completamente-invalido.123", "avatar", "test.png", validImg)
		respInvalid.Body.Close()
		if respInvalid.StatusCode != http.StatusUnauthorized {
			t.Errorf("esperaba 401 Unauthorized con token inválido, obtuvo %d", respInvalid.StatusCode)
		}
	})

	t.Run("2. 400 Bad Request cuando category no es una de las 4 permitidas", func(t *testing.T) {
		validImg := createSolidPNG(10, 10, color.RGBA{R: 50, G: 100, B: 150, A: 255})
		resp := postMultipartUpload(t, ts.URL, validToken, "unauthorized_category", "test.png", validImg)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("esperaba 400 Bad Request por categoría inválida, obtuvo %d", resp.StatusCode)
		}
	})

	t.Run("3. 415 Unsupported Media Type cuando se sube script disfrazado como png", func(t *testing.T) {
		fakePNG := []byte("#!/bin/bash\necho 'malicious script'\nexit 0\n")
		resp := postMultipartUpload(t, ts.URL, validToken, "word", "script.png", fakePNG)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Errorf("esperaba 415 Unsupported Media Type por fallo de magic bytes, obtuvo %d", resp.StatusCode)
		}
	})

	t.Run("4. 413 Payload Too Large cuando el archivo supera el límite de tamaño", func(t *testing.T) {
		largeData := make([]byte, 1500*1024)
		resp := postMultipartUpload(t, ts.URL, validToken, "sense", "large.png", largeData)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Errorf("esperaba 413 Payload Too Large por exceder tamaño, obtuvo %d", resp.StatusCode)
		}
	})

	t.Run("5. 422 Unprocessable Entity cuando se sube imagen sintética NSFW", func(t *testing.T) {
		nsfwData := createNSFWImage(64, 64)
		resp := postMultipartUpload(t, ts.URL, validToken, "avatar", "nsfw.png", nsfwData)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("esperaba 422 Unprocessable Entity por moderación NSFW, obtuvo %d", resp.StatusCode)
		}

		var errResp response.ErrorBody
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		if !strings.Contains(errResp.Error, "NSFW") {
			t.Errorf("esperaba mención a NSFW en el motivo de rechazo, obtuvo: %s", errResp.Error)
		}
	})

	t.Run("6. 201 Created con imagen válida, metadatos eliminados, escalada y servida con nosniff", func(t *testing.T) {
		cleanPNG := createSolidPNG(1000, 500, color.RGBA{R: 40, G: 160, B: 220, A: 255})
		dirtyPNG := append(cleanPNG, []byte("EXIF_GPS_LOCATION_LAT_40_LONG_3_METADATA_SECRET")...)

		resp := postMultipartUpload(t, ts.URL, validToken, "credentials", "valid_doc.png", dirtyPNG)
		defer resp.Body.Close()
		uploadResp := decodeUploadCreatedResponse(t, resp, ts.URL)
		assertServedSanitizedPNG(t, uploadResp.URL)
	})
}

func postMultipartUpload(t *testing.T, baseURL, token, category, filename string, data []byte) *http.Response {
	t.Helper()
	body, contentType, err := createMultipartBody(category, filename, data)
	if err != nil {
		t.Fatalf("error creando multipart: %v", err)
	}
	req, _ := http.NewRequest(http.MethodPost, baseURL+"/api/v1/images/upload", body)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("fallo petición HTTP: %v", err)
	}
	return resp
}

func decodeUploadCreatedResponse(t *testing.T, resp *http.Response, baseURL string) models.ImageUploadResponse {
	t.Helper()
	if resp.StatusCode != http.StatusCreated {
		tbodyBytes, _ := io.ReadAll(resp.Body)
		t.Fatalf("esperaba 201 Created, obtuvo %d: %s", resp.StatusCode, string(tbodyBytes))
	}
	var uploadResp models.ImageUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		t.Fatalf("error decodificando respuesta exitosa: %v", err)
	}
	if uploadResp.Bytes <= 0 || uploadResp.Size <= 0 {
		t.Errorf("esperaba bytes y size > 0, obtuvo bytes=%d size=%d", uploadResp.Bytes, uploadResp.Size)
	}
	if uploadResp.Category != "credentials" {
		t.Errorf("categoría esperada 'credentials', obtuvo '%s'", uploadResp.Category)
	}
	if uploadResp.MIMEType != "image/png" {
		t.Errorf("MIMEType esperado 'image/png', obtuvo '%s'", uploadResp.MIMEType)
	}
	if !strings.HasPrefix(uploadResp.URL, baseURL+"/uploads/credentials/") {
		t.Errorf("URL pública inesperada: %s", uploadResp.URL)
	}
	return uploadResp
}

func assertServedSanitizedPNG(t *testing.T, publicURL string) {
	t.Helper()
	getResp, err := http.Get(publicURL)
	if err != nil {
		t.Fatalf("error realizando GET a la URL de imagen: %v", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Errorf("esperaba 200 OK al servir la imagen, obtuvo %d", getResp.StatusCode)
	}
	if nosniff := getResp.Header.Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Errorf("esperaba encabezado X-Content-Type-Options: nosniff, obtuvo '%s'", nosniff)
	}

	servedBytes, err := io.ReadAll(getResp.Body)
	if err != nil {
		t.Fatalf("error leyendo imagen servida: %v", err)
	}
	if bytes.Contains(servedBytes, []byte("EXIF_GPS_LOCATION_LAT_40_LONG_3_METADATA_SECRET")) {
		t.Errorf("los metadatos simulados NO fueron eliminados durante el procesamiento")
	}

	servedImg, err := png.Decode(bytes.NewReader(servedBytes))
	if err != nil {
		t.Errorf("la imagen servida no es un PNG válido: %v", err)
		return
	}
	bounds := servedImg.Bounds()
	if bounds.Dx() > 800 || bounds.Dy() > 800 {
		t.Errorf("la imagen servida supera 800px: dimensiones %dx%d", bounds.Dx(), bounds.Dy())
	}
}
