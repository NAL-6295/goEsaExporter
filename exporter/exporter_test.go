package exporter

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NAL-6295/goEsaExporter/config"
	"github.com/NAL-6295/goEsaExporter/model"
)

func TestSavePostMarkdown(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.Config{
		Mode:       config.ModeMarkdown,
		Extension:  config.ExtMarkdown,
		ExportPath: tmpDir,
		EsaTeam:    "myteam.esa.io",
	}

	exp := New(cfg)

	post := model.Post{
		Number:   42,
		Name:     "Test Post",
		FullName: "category/Test Post",
		BodyMd:   "# Hello World\nThis is a test.",
		BodyHTML: "<h1>Hello World</h1><p>This is a test.</p>",
	}

	if err := exp.SavePost(post); err != nil {
		t.Fatalf("SavePost() error = %v", err)
	}

	outputPath := filepath.Join(tmpDir, "42.md")
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "# Hello World") {
		t.Errorf("expected markdown content, got %q", content)
	}
}

func TestSavePostJSON(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.Config{
		Mode:       config.ModeJSON,
		Extension:  config.ExtJSON,
		ExportPath: tmpDir,
		EsaTeam:    "myteam.esa.io",
	}

	exp := New(cfg)

	post := model.Post{
		Number:   10,
		Name:     "JSON Post",
		FullName: "category/JSON Post",
		BodyMd:   "# JSON",
		BodyHTML: "<h1>JSON</h1>",
	}

	if err := exp.SavePost(post); err != nil {
		t.Fatalf("SavePost() error = %v", err)
	}

	outputPath := filepath.Join(tmpDir, "10.json")
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, `"number":10`) {
		t.Errorf("expected JSON with post number, got %q", content)
	}
}

func TestSavePostWithImages(t *testing.T) {
	imgServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("fake-png-data"))
	}))
	defer imgServer.Close()

	tmpDir := t.TempDir()

	cfg := &config.Config{
		Mode:       config.ModeMarkdown,
		Extension:  config.ExtMarkdown,
		ExportPath: tmpDir,
		EsaTeam:    "myteam.esa.io",
	}

	exp := New(cfg)

	imgURL := imgServer.URL + "/test-image.png"
	post := model.Post{
		Number:   99,
		Name:     "Image Post",
		FullName: "category/Image Post",
		BodyMd:   "![img](" + imgURL + ")",
		BodyHTML: `<p><img src="` + imgURL + `" alt="img"></p>`,
	}

	if err := exp.SavePost(post); err != nil {
		t.Fatalf("SavePost() error = %v", err)
	}

	// Check the markdown file was created with replaced image path
	outputPath := filepath.Join(tmpDir, "99.md")
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content := string(data)
	if strings.Contains(content, imgServer.URL) {
		t.Error("expected image URL to be replaced with local path")
	}
	if !strings.Contains(content, "99/test-image.png") {
		t.Errorf("expected local image path in content, got %q", content)
	}

	// Check image file was downloaded
	imgPath := filepath.Join(tmpDir, "99", "test-image.png")
	imgData, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("failed to read downloaded image: %v", err)
	}
	if string(imgData) != "fake-png-data" {
		t.Errorf("unexpected image content: %q", string(imgData))
	}
}

func TestSavePostWithEsaLinks(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &config.Config{
		Mode:       config.ModeMarkdown,
		Extension:  config.ExtMarkdown,
		ExportPath: tmpDir,
		EsaTeam:    "myteam.esa.io",
	}

	exp := New(cfg)

	post := model.Post{
		Number:   5,
		Name:     "Link Post",
		FullName: "category/Link Post",
		BodyMd:   "See [other post](https://myteam.esa.io/posts/123)",
		BodyHTML: `<p>See <a href="https://myteam.esa.io/posts/123">other post</a></p>`,
	}

	if err := exp.SavePost(post); err != nil {
		t.Fatalf("SavePost() error = %v", err)
	}

	outputPath := filepath.Join(tmpDir, "5.md")
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "123.md") {
		t.Errorf("expected esa link to be replaced with local path, got %q", content)
	}
	if strings.Contains(content, "https://myteam.esa.io/posts/123") {
		t.Error("expected esa URL to be replaced")
	}
}
