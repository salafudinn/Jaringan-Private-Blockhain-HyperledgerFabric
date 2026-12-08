package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestItemID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid standard", input: "ITEM-001", want: "ITEM-001"},
		{name: "trimmed", input: "  BATCH_2026.1  ", want: "BATCH_2026.1"},
		{name: "empty", input: "   ", wantErr: true},
		{name: "path traversal", input: "../etc/passwd", wantErr: true},
		{name: "selector injection", input: `ITEM","a":"b`, wantErr: true},
		{name: "too short", input: "A", wantErr: true},
		{name: "too long", input: strings.Repeat("A", 65), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ItemID(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q; want %q", got, tt.want)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		allowCreated bool
		wantErr      bool
	}{
		{name: "created allowed on query", input: "CREATED", allowCreated: true},
		{name: "created rejected on update", input: "CREATED", allowCreated: false, wantErr: true},
		{name: "valid in_transit", input: "IN_TRANSIT", allowCreated: false},
		{name: "valid quarantined", input: "QUARANTINED", allowCreated: true},
		{name: "couchdb selector injection", input: `IN_TRANSIT"},"$gt":{"`, allowCreated: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Status(tt.input, tt.allowCreated)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error for status %q", tt.input)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error for status %q: %v", tt.input, err)
			}
		})
	}
}

func TestIPFSCID(t *testing.T) {
	validV0 := "QmYwAPJzv5CZsnAzt8auVZRn5W1m4f9k8h6nM4L3u7Q2rS"
	validV1 := "bafybeibkirkltohusogcco46jcw7khtgjf5nwphuvufjssr5pvhsuol5uy"

	if _, err := IPFSCID(validV0); err != nil {
		t.Fatalf("expected valid CIDv0, got error: %v", err)
	}
	if _, err := IPFSCID(validV1); err != nil {
		t.Fatalf("expected valid CIDv1, got error: %v", err)
	}
	if _, err := IPFSCID("Qm123&arg=bad"); err == nil {
		t.Fatal("expected query smuggling CID to fail")
	}
}

func TestDocumentUploadValidation(t *testing.T) {
	allowed := []string{".pdf", ".png", ".jpg", ".jpeg", ".txt", ".csv", ".json"}
	const maxBytes = 1024 * 1024

	// Valid PNG magic header + minimal bytes
	pngPayload := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	validPDF := []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n")
	validTxt := []byte("Batch report: clean UTF-8 content\n")
	validJSON := []byte(`{"batch":"AMOX-01","ok":true}`)

	tests := []struct {
		name     string
		filename string
		data     []byte
		wantMIME string
		wantErr  bool
	}{
		{name: "valid txt", filename: `C:\tmp\report.txt`, data: validTxt, wantMIME: "text/plain; charset=utf-8"},
		{name: "valid pdf", filename: "coa.pdf", data: validPDF, wantMIME: "application/pdf"},
		{name: "valid png", filename: "seal.png", data: pngPayload, wantMIME: "image/png"},
		{name: "valid json", filename: "meta.json", data: validJSON, wantMIME: "application/json"},
		{name: "empty file rejected", filename: "empty.txt", data: []byte{}, wantErr: true},
		{name: "oversized file rejected", filename: "big.txt", data: []byte(strings.Repeat("a", maxBytes+1)), wantErr: true},
		{name: "html extension rejected", filename: "xss.html", data: []byte("<html></html>"), wantErr: true},
		{name: "svg extension rejected", filename: "xss.svg", data: []byte("<svg></svg>"), wantErr: true},
		{name: "script disguised as txt rejected", filename: "fake.txt", data: []byte("<script>alert(1)</script>"), wantErr: true},
		{name: "pe executable disguised as pdf rejected", filename: "malware.pdf", data: []byte("MZ\x90\x00not-a-pdf"), wantErr: true},
		{name: "plain text disguised as png rejected", filename: "fake.png", data: []byte("hello world"), wantErr: true},
		{name: "invalid json rejected", filename: "broken.json", data: []byte("{not json"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Document(tt.filename, tt.data, maxBytes, allowed)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s", tt.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tt.name, err)
			}
			if doc.ContentType != tt.wantMIME {
				t.Fatalf("got MIME %q; want %q", doc.ContentType, tt.wantMIME)
			}
			sum := sha256.Sum256(tt.data)
			if doc.SHA256Hex != hex.EncodeToString(sum[:]) {
				t.Fatalf("unexpected sha256 digest: %s", doc.SHA256Hex)
			}
			if strings.Contains(doc.Filename, `\`) || strings.Contains(doc.Filename, `/`) {
				t.Fatalf("filename was not sanitized: %q", doc.Filename)
			}
		})
	}
}
