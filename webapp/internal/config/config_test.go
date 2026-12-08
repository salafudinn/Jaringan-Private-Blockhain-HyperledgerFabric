package config

import "testing"

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{name: "valid mock defaults", mutate: func(c *Config) {}},
		{name: "invalid mode", mutate: func(c *Config) { c.AppMode = "invalid" }, wantErr: true},
		{name: "non-numeric port", mutate: func(c *Config) { c.AppPort = "abc" }, wantErr: true},
		{name: "zero upload limit", mutate: func(c *Config) { c.MaxUploadBytes = 0 }, wantErr: true},
		{name: "empty extensions", mutate: func(c *Config) { c.AllowedUploadExtensions = nil }, wantErr: true},
		{
			name: "fabric mode missing key path and dir",
			mutate: func(c *Config) {
				c.AppMode = ModeFabric
				c.FabricKeyPath = ""
				c.FabricKeyDir = ""
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				AppHost:                 "0.0.0.0",
				AppPort:                 "3000",
				AppMode:                 ModeMock,
				FabricPeerEndpoint:      "10.10.0.3:7051",
				FabricMSPID:             "Org1MSP",
				FabricKeyDir:            "/tmp/keystore",
				MaxUploadBytes:          1024,
				AllowedUploadExtensions: []string{".pdf"},
				RateLimitMax:            60,
			}
			tt.mutate(&cfg)
			err := cfg.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
