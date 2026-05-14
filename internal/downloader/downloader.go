package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

type Downloader struct {
	client    *http.Client
	outputDir string
}

func New(cfg Config) *Downloader {
	return &Downloader{
		client: &http.Client{
			Timeout: cfg.timeout,
		},
		outputDir: cfg.output,
	}
}

func (d *Downloader) Download(rawURL string) error {
	fileName := path.Base(rawURL)
	if fileName == "." || fileName == "/" || fileName == "" {
		fileName = "download"
	}

	outputPath := filepath.Join(d.outputDir, fileName)

	resp, err := d.client.Get(rawURL)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer func(out *os.File) {
		err := out.Close()
		if err != nil {

		}
	}(out)

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("write file failed: %w", err)
	}

	return nil
}
