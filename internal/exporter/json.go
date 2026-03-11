package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"yt-translator/internal/translator"
)

type JSONExporter struct{}

func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

func (e *JSONExporter) Export(data translator.Response) (string, error) {
	baseDir, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(baseDir) == "" {
		baseDir = "."
	}

	downloadDir := filepath.Join(baseDir, "Downloads")
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return "", err
	}

	filename := filepath.Join(
		downloadDir,
		fmt.Sprintf("translation_%s.json", time.Now().Format("20060102_150405")),
	)

	f, err := os.Create(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return "", err
	}

	return filename, nil
}
