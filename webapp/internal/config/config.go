package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	ModeMock   = "mock"
	ModeFabric = "fabric"
)

// Config holds runtime settings loaded from environment variables and optional .env files.
type Config struct {
	AppHost                 string
	AppPort                 string
	AppMode                 string
	FabricPeerEndpoint      string
	FabricPeerHostAlias     string
	FabricMSPID             string
	FabricChannel           string
	FabricChaincode         string
	FabricTLSCertPath       string
	FabricCertPath          string
	FabricKeyPath           string
	FabricKeyDir            string
	FabricTimeout           time.Duration
	IPFSAPIURL              string
	IPFSTimeout             time.Duration
	MaxUploadBytes          int64
	AllowedUploadExtensions []string
	RateLimitMax            int
	RateLimitWindow         time.Duration
	CORSAllowOrigins        string
	WriteAPIKey             string
	EnforceOrgRBAC          bool
	TrustedProxyHeaders     bool
	MockDataFile            string
}

// Load reads .env if present (without overriding existing OS env vars) and validates Config.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		AppHost:                 getEnv("APP_HOST", "0.0.0.0"),
		AppPort:                 getEnv("APP_PORT", "3000"),
		AppMode:                 strings.ToLower(getEnv("APP_MODE", ModeMock)),
		FabricPeerEndpoint:      getEnv("FABRIC_PEER_ENDPOINT", "10.10.0.3:7051"),
		FabricPeerHostAlias:     getEnv("FABRIC_PEER_HOST_ALIAS", "peer0.org1.example.com"),
		FabricMSPID:             getEnv("FABRIC_MSP_ID", "Org1MSP"),
		FabricChannel:           getEnv("FABRIC_CHANNEL", "medicalchannel"),
		FabricChaincode:         getEnv("FABRIC_CHAINCODE", "supplychain"),
		FabricTLSCertPath:       getEnv("FABRIC_TLS_CERT_PATH", "/root/blockchain/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"),
		FabricCertPath:          getEnv("FABRIC_CERT_PATH", "/root/blockchain/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp/signcerts/cert.pem"),
		FabricKeyPath:           getEnv("FABRIC_KEY_PATH", ""),
		FabricKeyDir:            getEnv("FABRIC_KEY_DIR", "/root/blockchain/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp/keystore"),
		FabricTimeout:           time.Duration(getEnvInt("FABRIC_TIMEOUT_SEC", 15)) * time.Second,
		IPFSAPIURL:              strings.TrimRight(getEnv("IPFS_API_URL", "http://127.0.0.1:5001"), "/"),
		IPFSTimeout:             time.Duration(getEnvInt("IPFS_TIMEOUT_SEC", 15)) * time.Second,
		MaxUploadBytes:          getEnvInt64("MAX_UPLOAD_BYTES", 10*1024*1024),
		AllowedUploadExtensions: parseCSVLower(getEnv("ALLOWED_UPLOAD_EXTENSIONS", ".pdf,.png,.jpg,.jpeg,.txt,.csv,.json")),
		RateLimitMax:            getEnvInt("RATE_LIMIT_MAX", 120),
		RateLimitWindow:         time.Duration(getEnvInt("RATE_LIMIT_WINDOW_SEC", 60)) * time.Second,
		CORSAllowOrigins:        strings.TrimSpace(getEnv("CORS_ALLOW_ORIGINS", "")),
		WriteAPIKey:             strings.TrimSpace(os.Getenv("WRITE_API_KEY")),
		EnforceOrgRBAC:          getEnvBool("ENFORCE_ORG_RBAC", false),
		TrustedProxyHeaders:     getEnvBool("TRUSTED_PROXY_HEADERS", false),
		MockDataFile:            strings.TrimSpace(os.Getenv("MOCK_DATA_FILE")),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks critical configuration invariants before starting the HTTP server.
func (c Config) Validate() error {
	if c.AppMode != ModeMock && c.AppMode != ModeFabric {
		return fmt.Errorf("invalid APP_MODE %q: must be %q or %q", c.AppMode, ModeMock, ModeFabric)
	}
	if _, err := strconv.Atoi(c.AppPort); err != nil {
		return fmt.Errorf("invalid APP_PORT %q: must be numeric", c.AppPort)
	}
	if c.MaxUploadBytes <= 0 || c.MaxUploadBytes > 100*1024*1024 {
		return fmt.Errorf("MAX_UPLOAD_BYTES must be between 1 and 104857600")
	}
	if len(c.AllowedUploadExtensions) == 0 {
		return fmt.Errorf("ALLOWED_UPLOAD_EXTENSIONS must contain at least one extension")
	}
	if c.RateLimitMax <= 0 {
		return fmt.Errorf("RATE_LIMIT_MAX must be positive")
	}
	if c.AppMode == ModeFabric {
		if strings.TrimSpace(c.FabricPeerEndpoint) == "" || strings.TrimSpace(c.FabricMSPID) == "" {
			return fmt.Errorf("FABRIC_PEER_ENDPOINT and FABRIC_MSP_ID are required in fabric mode")
		}
		if strings.TrimSpace(c.FabricKeyPath) == "" && strings.TrimSpace(c.FabricKeyDir) == "" {
			return fmt.Errorf("either FABRIC_KEY_PATH or FABRIC_KEY_DIR is required in fabric mode")
		}
	}
	return nil
}

// ListenAddr returns the host:port address for Fiber's Listen call.
func (c Config) ListenAddr() string {
	return c.AppHost + ":" + c.AppPort
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	val, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return val
}

func getEnvInt64(key string, fallback int64) int64 {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	val, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return fallback
	}
	return val
}

func getEnvBool(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	val, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return val
}

func parseCSVLower(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.ToLower(strings.TrimSpace(p))
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, ".") {
			trimmed = "." + trimmed
		}
		out = append(out, trimmed)
	}
	return out
}
