package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/ipfs"
	"supplychain-webapp/internal/ledger"
	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/service"
)

func newTestApp(t *testing.T, mutator func(*config.Config)) (*fiber.App, *ipfs.MockClient) {
	t.Helper()
	cfg := config.Config{
		AppHost:                 "127.0.0.1",
		AppPort:                 "3000",
		AppMode:                 config.ModeMock,
		FabricMSPID:             "Org1MSP",
		FabricChannel:           "medicalchannel",
		FabricChaincode:         "supplychain",
		MaxUploadBytes:          1024 * 1024,
		AllowedUploadExtensions: []string{".pdf", ".png", ".jpg", ".jpeg", ".txt", ".csv", ".json"},
		RateLimitMax:            100,
		RateLimitWindow:         time.Minute,
	}
	if mutator != nil {
		mutator(&cfg)
	}
	mockIPFS := ipfs.NewMockClient("")
	mockLedger, err := ledger.NewMockClient("", nil)
	if err != nil {
		t.Fatalf("NewMockClient: %v", err)
	}
	svc := service.NewSupplyChainService(cfg, mockLedger, mockIPFS)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, svc, logger), mockIPFS
}

func makeMultipartReq(t *testing.T, target string, fields map[string]string, fileField, filename string, fileContent []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("WriteField %s: %v", k, err)
		}
	}
	if fileField != "" {
		part, err := mw.CreateFormFile(fileField, filename)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		if _, err := part.Write(fileContent); err != nil {
			t.Fatalf("part.Write: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("mw.Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, target, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestEndToEndSupplyChainFlowAndHeaders(t *testing.T) {
	app, _ := newTestApp(t, nil)

	// 1. Embedded SPA serves index.html with security headers
	spaResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	if spaResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d; want 200", spaResp.StatusCode)
	}
	if spaResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff header")
	}
	if spaResp.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options DENY")
	}
	if !strings.Contains(spaResp.Header.Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatalf("unexpected CSP: %s", spaResp.Header.Get("Content-Security-Policy"))
	}

	// 2. Unknown /api route returns JSON 404 (not SPA HTML)
	apiNotFound, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/unknown-route", nil))
	if err != nil {
		t.Fatalf("GET /api/unknown-route: %v", err)
	}
	if apiNotFound.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", apiNotFound.StatusCode)
	}
	if !strings.Contains(apiNotFound.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON 404 for /api/*, got %s", apiNotFound.Header.Get("Content-Type"))
	}

	// 3. Create item with valid TXT document
	docBytes := []byte("COA Document - Batch 9001\nValid UTF-8 text.\n")
	createReq := makeMultipartReq(t, "/api/items", map[string]string{
		"itemId":   "ITEM-900",
		"name":     "Paracetamol 500mg",
		"sku":      "SKU-PARA-500",
		"quantity": "250",
		"unit":     "box",
		"origin":   "Jakarta",
	}, "file", "coa.txt", docBytes)
	createResp, err := app.Test(createReq)
	if err != nil {
		t.Fatalf("POST /api/items: %v", err)
	}
	if createResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(createResp.Body)
		t.Fatalf("POST /api/items status = %d body = %s", createResp.StatusCode, string(body))
	}
	var created model.MutationResponse
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.IPFSCID == "" || len(created.DocHash) != 64 {
		t.Fatalf("expected ipfsCid and 64-char docHash, got %+v", created)
	}

	// 4. Verify with exact original document -> VALID
	verifyReq := makeMultipartReq(t, "/api/items/ITEM-900/verify", nil, "file", "coa.txt", docBytes)
	verifyResp, err := app.Test(verifyReq)
	if err != nil {
		t.Fatalf("POST verify: %v", err)
	}
	var vRes model.VerifyResult
	if err := json.NewDecoder(verifyResp.Body).Decode(&vRes); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	if !vRes.Valid || vRes.Verdict != "VALID" {
		t.Fatalf("expected VALID, got %+v", vRes)
	}

	// 5. Verify with 1-byte altered document -> TAMPERED_FILE
	altered := append([]byte(nil), docBytes...)
	altered[len(altered)-2] = '!'
	tamperReq := makeMultipartReq(t, "/api/items/ITEM-900/verify", nil, "file", "coa.txt", altered)
	tamperResp, err := app.Test(tamperReq)
	if err != nil {
		t.Fatalf("POST verify tampered: %v", err)
	}
	var tRes model.VerifyResult
	if err := json.NewDecoder(tamperResp.Body).Decode(&tRes); err != nil {
		t.Fatalf("decode tampered verify response: %v", err)
	}
	if tRes.Valid || tRes.Verdict != "TAMPERED_FILE" {
		t.Fatalf("expected TAMPERED_FILE, got %+v", tRes)
	}

	// 6. Download from IPFS endpoint enforces attachment & sandbox headers
	ipfsResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/ipfs/"+created.IPFSCID, nil))
	if err != nil {
		t.Fatalf("GET /api/ipfs: %v", err)
	}
	if ipfsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/ipfs status = %d", ipfsResp.StatusCode)
	}
	if ipfsResp.Header.Get("Content-Security-Policy") != "sandbox" {
		t.Fatalf("missing sandbox CSP on IPFS download")
	}
	if ipfsResp.Header.Get("X-Content-SHA256") != created.DocHash {
		t.Fatalf("IPFS X-Content-SHA256 mismatch")
	}

	// 7. Transfer and status update + history check
	transferReq := makeMultipartReq(t, "/api/items/ITEM-900/transfer", map[string]string{
		"newOwnerOrg": "Org2MSP",
		"newLocation": "Gudang Bandung",
	}, "", "", nil)
	trResp, err := app.Test(transferReq)
	if err != nil || trResp.StatusCode != http.StatusOK {
		t.Fatalf("transfer failed: err=%v status=%d", err, trResp.StatusCode)
	}

	histResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/items/ITEM-900/history", nil))
	if err != nil || histResp.StatusCode != http.StatusOK {
		t.Fatalf("history failed: err=%v status=%d", err, histResp.StatusCode)
	}
	var hist []model.HistoryRecord
	if err := json.NewDecoder(histResp.Body).Decode(&hist); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 history records, got %d", len(hist))
	}
}

func TestSecurityHardeningControls(t *testing.T) {
	// 1. Optional Write API Key enforcement
	app, _ := newTestApp(t, func(c *config.Config) {
		c.WriteAPIKey = "super-secret-key"
	})

	unauthReq := makeMultipartReq(t, "/api/items", map[string]string{
		"itemId":   "ITEM-SEC",
		"name":     "Mask",
		"sku":      "SKU-MASK",
		"quantity": "10",
		"unit":     "box",
		"origin":   "Jakarta",
	}, "", "", nil)
	unauthResp, err := app.Test(unauthReq)
	if err != nil {
		t.Fatalf("unauth POST: %v", err)
	}
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 when WRITE_API_KEY is missing, got %d", unauthResp.StatusCode)
	}

	// 2. Malicious HTML/XSS upload disguised as .txt rejected with 400
	xssReq := makeMultipartReq(t, "/api/items", map[string]string{
		"itemId":   "ITEM-XSS",
		"name":     "Mask",
		"sku":      "SKU-MASK",
		"quantity": "10",
		"unit":     "box",
		"origin":   "Jakarta",
	}, "file", "payload.txt", []byte("<script>alert('xss')</script>"))
	xssReq.Header.Set("X-API-Key", "super-secret-key")
	xssResp, err := app.Test(xssReq)
	if err != nil {
		t.Fatalf("xss POST: %v", err)
	}
	if xssResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for disguised script upload, got %d", xssResp.StatusCode)
	}

	// 3. Rate limiter returns 429 once limit exceeded
	rlApp, _ := newTestApp(t, func(c *config.Config) {
		c.RateLimitMax = 2
		c.RateLimitWindow = time.Minute
	})
	for i := 0; i < 2; i++ {
		r, _ := rlApp.Test(httptest.NewRequest(http.MethodGet, "/api/meta", nil))
		if r.StatusCode != http.StatusOK {
			t.Fatalf("request %d status = %d; want 200", i+1, r.StatusCode)
		}
	}
	blocked, _ := rlApp.Test(httptest.NewRequest(http.MethodGet, "/api/meta", nil))
	if blocked.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after rate limit exceeded, got %d", blocked.StatusCode)
	}
}
