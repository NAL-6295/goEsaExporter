package config

import (
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "empty token",
			cfg:     Config{Token: "", Team: "myteam"},
			wantErr: true,
		},
		{
			name:    "empty team",
			cfg:     Config{Token: "abc", Team: ""},
			wantErr: true,
		},
		{
			name:    "valid",
			cfg:     Config{Token: "abc", Team: "myteam"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnsureExportDir(t *testing.T) {
	cfg := &Config{
		ExportPath: t.TempDir() + "/test-export",
	}

	if err := cfg.EnsureExportDir(); err != nil {
		t.Fatalf("EnsureExportDir() error = %v", err)
	}

	// calling again should be idempotent
	if err := cfg.EnsureExportDir(); err != nil {
		t.Fatalf("EnsureExportDir() second call error = %v", err)
	}
}
