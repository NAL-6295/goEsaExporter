package exporter

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/NAL-6295/goEsaExporter/config"
	"github.com/NAL-6295/goEsaExporter/model"
)

// Exporter saves esa.io posts to local storage.
type Exporter struct {
	cfg *config.Config
}

// New creates a new Exporter.
func New(cfg *config.Config) *Exporter {
	return &Exporter{cfg: cfg}
}

// SavePost saves a single post to local storage as Markdown or JSON.
func (e *Exporter) SavePost(post model.Post) error {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(post.BodyHTML))
	if err != nil {
		return fmt.Errorf("failed to parse HTML for post %d: %w", post.Number, err)
	}

	postFileName := strconv.Itoa(post.Number)
	postImagePath := filepath.Join(e.cfg.ExportPath, postFileName)
	replaceImagePath := filepath.Join(".", postFileName)

	if err := os.MkdirAll(postImagePath, config.DirPerm); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", postImagePath, err)
	}

	md := post.BodyMd

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		url, exists := s.Attr("src")
		if !exists {
			return
		}
		savedFileName, err := e.downloadImage(url, postImagePath, replaceImagePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to download image %s: %v\n", url, err)
			return
		}
		md = strings.Replace(md, url, savedFileName, 1)
	})

	target := "https://" + e.cfg.EsaTeam + "/posts/"
	doc.Find("a").Each(func(_ int, s *goquery.Selection) {
		url, exists := s.Attr("href")
		if !exists {
			return
		}
		if !strings.Contains(url, target) {
			return
		}
		_, esaFileName := path.Split(url)
		md = strings.Replace(md, url, esaFileName+".md", 1)
	})

	outputPath := filepath.Join(e.cfg.ExportPath, postFileName+e.cfg.Extension)
	file, err := os.OpenFile(outputPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, config.FilePerm)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", outputPath, err)
	}
	defer file.Close()

	switch e.cfg.Mode {
	case config.ModeJSON:
		if err := json.NewEncoder(file).Encode(&post); err != nil {
			return fmt.Errorf("failed to encode post %d to JSON: %w", post.Number, err)
		}
	case config.ModeMarkdown:
		if _, err := fmt.Fprintln(file, md); err != nil {
			return fmt.Errorf("failed to write post %d to markdown: %w", post.Number, err)
		}
	}

	return nil
}

// downloadImage downloads an image from a URL and saves it locally.
func (e *Exporter) downloadImage(url, exportPath, replacePath string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %d for %s", resp.StatusCode, url)
	}

	_, fileName := path.Split(url)
	fileName = strings.ReplaceAll(fileName, ",", "_")
	fullName := filepath.Join(exportPath, fileName)

	file, err := os.OpenFile(fullName, os.O_RDWR|os.O_CREATE|os.O_TRUNC, config.FilePerm)
	if err != nil {
		return "", fmt.Errorf("failed to create file %s: %w", fullName, err)
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return "", fmt.Errorf("failed to write image %s: %w", fullName, err)
	}

	return filepath.Join(replacePath, fileName), nil
}
