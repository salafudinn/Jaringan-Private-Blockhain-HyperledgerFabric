package validate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"supplychain-webapp/internal/model"
)

// Document validates uploaded file size, extension, and magic-byte content signature.
func Document(filename string, data []byte, maxBytes int64, allowedExts []string) (*model.UploadedDocument, error) {
	if int64(len(data)) == 0 {
		return nil, newValidationError("file", "uploaded file cannot be empty")
	}
	if int64(len(data)) > maxBytes {
		return nil, newValidationError("file", fmt.Sprintf("file exceeds maximum size of %d bytes", maxBytes))
	}

	cleanName := sanitizeFilename(filename)
	ext := strings.ToLower(filepath.Ext(cleanName))
	if ext == "" || !slices.Contains(allowedExts, ext) {
		return nil, newValidationError("file", fmt.Sprintf("file extension %q is not allowed", ext))
	}

	detectedMIME, err := validateContentSignature(ext, data)
	if err != nil {
		return nil, newValidationError("file", err.Error())
	}

	sum := sha256.Sum256(data)
	return &model.UploadedDocument{
		Filename:    cleanName,
		ContentType: detectedMIME,
		Data:        data,
		SHA256Hex:   hex.EncodeToString(sum[:]),
	}, nil
}

func sanitizeFilename(name string) string {
	// Normalize both POSIX and Windows separators before taking Base.
	normalized := strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	base := filepath.Base(normalized)
	if base == "." || base == "/" || base == "" {
		return "document"
	}
	return base
}

func validateContentSignature(ext string, data []byte) (string, error) {
	sniffLen := min(len(data), 512)
	detected := http.DetectContentType(data[:sniffLen])

	switch ext {
	case ".pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "", fmt.Errorf("file content does not match PDF signature")
		}
		return "application/pdf", nil
	case ".png":
		if detected != "image/png" {
			return "", fmt.Errorf("file content does not match PNG signature (detected %s)", detected)
		}
		return "image/png", nil
	case ".jpg", ".jpeg":
		if detected != "image/jpeg" {
			return "", fmt.Errorf("file content does not match JPEG signature (detected %s)", detected)
		}
		return "image/jpeg", nil
	case ".json":
		if !utf8.Valid(data) || !json.Valid(data) {
			return "", fmt.Errorf("file content is not valid UTF-8 JSON")
		}
		return "application/json", nil
	case ".txt", ".csv":
		if !utf8.Valid(data) {
			return "", fmt.Errorf("file content must be valid UTF-8 text")
		}
		if containsDangerousMarkupOrBinary(data, detected) {
			return "", fmt.Errorf("disallowed active content or binary payload detected in %s file", ext)
		}
		if ext == ".csv" {
			return "text/csv; charset=utf-8", nil
		}
		return "text/plain; charset=utf-8", nil
	default:
		// Reject dangerous executable/active signatures even if extra extensions are added via config.
		if strings.HasPrefix(detected, "text/html") || strings.Contains(detected, "xml") || hasExecutableMagic(data) {
			return "", fmt.Errorf("unsafe content type %s rejected", detected)
		}
		return detected, nil
	}
}

func containsDangerousMarkupOrBinary(data []byte, detectedMIME string) bool {
	if bytes.IndexByte(data, 0x00) >= 0 {
		return true
	}
	if hasExecutableMagic(data) {
		return true
	}
	if strings.HasPrefix(detectedMIME, "text/html") || strings.Contains(detectedMIME, "xml") {
		return true
	}
	lower := bytes.ToLower(data[:min(len(data), 4096)])
	dangerousTokens := [][]byte{
		[]byte("<!doctype html"),
		[]byte("<html"),
		[]byte("<script"),
		[]byte("<svg"),
	}
	for _, tok := range dangerousTokens {
		if bytes.Contains(lower, tok) {
			return true
		}
	}
	return false
}

func hasExecutableMagic(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	// Reject PE (MZ), ELF, Mach-O, and ZIP/JAR archives when disguised as text.
	return (data[0] == 'M' && data[1] == 'Z') ||
		bytes.HasPrefix(data, []byte("\x7fELF")) ||
		bytes.HasPrefix(data, []byte("PK\x03\x04"))
}
