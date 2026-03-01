package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/NAL-6295/goEsaExporter/client"
	"github.com/NAL-6295/goEsaExporter/config"
	"github.com/NAL-6295/goEsaExporter/exporter"
)

const rateLimitInterval = 12 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Parse()
	if err != nil {
		return err
	}

	if err := cfg.EnsureExportDir(); err != nil {
		return err
	}

	indexFile, err := os.OpenFile(
		filepath.Join(cfg.ExportPath, "index.md"),
		os.O_RDWR|os.O_CREATE|os.O_TRUNC,
		config.FilePerm,
	)
	if err != nil {
		return fmt.Errorf("failed to open index file: %w", err)
	}
	defer indexFile.Close()

	fmt.Fprintln(indexFile, "## 索引")

	apiClient := client.New(cfg)
	exp := exporter.New(cfg)
	ctx := context.Background()

	for page := 1; ; page++ {
		posts, err := apiClient.FetchPosts(ctx, page)
		if err != nil {
			return err
		}

		for _, post := range posts.Posts {
			if err := exp.SavePost(post); err != nil {
				return err
			}
			fmt.Fprintln(indexFile, "- ["+post.FullName+"]("+strconv.Itoa(post.Number)+".md)")
		}

		fmt.Printf("page: %d\n", page)

		if posts.NextPage == 0 {
			return nil
		}

		time.Sleep(rateLimitInterval)
	}
}
