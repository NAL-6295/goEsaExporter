package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const (
	Endpoint = "https://api.esa.io/v1"
	BasePath = ".esa.io"

	ModeMarkdown = "md"
	ModeJSON     = "json"

	ExtMarkdown = ".md"
	ExtJSON     = ".json"

	DirPerm  = 0755
	FilePerm = 0666
)

// Config holds all application configuration.
type Config struct {
	Token      string
	Team       string
	RootPath   string
	Mode       string
	Extension  string
	EsaTeam    string
	ExportPath string
}

// Parse reads command-line flags and returns a validated Config.
func Parse() (*Config, error) {
	token := flag.String("token", "", "api token")
	team := flag.String("team", "", "teamname ***.esa.io")
	rootPath := flag.String("root", "", "rootpath")
	mode := flag.String("mode", ModeMarkdown, "json = jsonfile, md = markdown file")

	flag.Parse()

	cfg := &Config{
		Token:    *token,
		Team:     *team,
		RootPath: *rootPath,
		Mode:     *mode,
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	switch cfg.Mode {
	case ModeMarkdown:
		cfg.Extension = ExtMarkdown
	case ModeJSON:
		cfg.Extension = ExtJSON
	default:
		return nil, fmt.Errorf("invalid mode %q: must be %q or %q", cfg.Mode, ModeMarkdown, ModeJSON)
	}

	cfg.EsaTeam = cfg.Team + BasePath
	cfg.ExportPath = filepath.Join(cfg.RootPath, cfg.EsaTeam)

	return cfg, nil
}

func (c *Config) validate() error {
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	if c.Team == "" {
		return fmt.Errorf("team is required")
	}
	return nil
}

// EnsureExportDir creates the export directory if it does not exist.
func (c *Config) EnsureExportDir() error {
	if err := os.MkdirAll(c.ExportPath, DirPerm); err != nil {
		return fmt.Errorf("failed to create export directory %s: %w", c.ExportPath, err)
	}
	return nil
}
