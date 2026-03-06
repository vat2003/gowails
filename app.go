package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/genai"
)

// ─── Data Types ──────────────────────────────────────────────────────────────

type TranslationItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TranslationResponse map[string]TranslationItem

type APIKeyEntry struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value string `json:"value"`
}

type AppConfig struct {
	APIKeys     []APIKeyEntry `json:"api_keys"`
	ActiveKeyID string        `json:"active_key_id"`
	Model       string        `json:"model"`
}

type TranslateRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Languages   []string `json:"languages"`
}

type TranslateResult struct {
	Data  *TranslationResponse `json:"data,omitempty"`
	Error string               `json:"error,omitempty"`
}

// ─── App ─────────────────────────────────────────────────────────────────────

type App struct {
	ctx        context.Context
	configPath string
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Store config next to binary (or in user config dir)
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	appDir := filepath.Join(configDir, "YTTranslator")
	_ = os.MkdirAll(appDir, 0755)
	a.configPath = filepath.Join(appDir, "config.json")
}

// ─── Config Methods (bound to frontend) ──────────────────────────────────────

func (a *App) GetConfig() AppConfig {
	empty := AppConfig{Model: "gemini-3.0-flash-preview", APIKeys: []APIKeyEntry{}}
	data, err := os.ReadFile(a.configPath)
	if err != nil {
		return empty
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return empty
	}
	if cfg.APIKeys == nil {
		cfg.APIKeys = []APIKeyEntry{}
	}
	return cfg
}

func (a *App) SaveConfig(cfg AppConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.configPath, data, 0600)
}

// ─── Translation (bound to frontend) ─────────────────────────────────────────

func (a *App) Translate(req TranslateRequest) TranslateResult {
	cfg := a.GetConfig()

	// Tìm active key
	var activeKey string
	for _, k := range cfg.APIKeys {
		if k.ID == cfg.ActiveKeyID {
			activeKey = k.Value
			break
		}
	}
	// Fallback: dùng key đầu tiên nếu không tìm được active
	if activeKey == "" && len(cfg.APIKeys) > 0 {
		activeKey = cfg.APIKeys[0].Value
	}
	if activeKey == "" {
		return TranslateResult{Error: "API key chưa được cấu hình. Vui lòng vào Settings."}
	}
	if len(req.Languages) == 0 {
		return TranslateResult{Error: "Vui lòng chọn ít nhất một ngôn ngữ."}
	}

	client, err := genai.NewClient(a.ctx, &genai.ClientConfig{
		APIKey:  activeKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return TranslateResult{Error: fmt.Sprintf("Không thể kết nối Gemini: %v", err)}
	}

	result, err := translateMetadata(a.ctx, client, cfg.Model, req.Title, req.Description, req.Languages)
	if err != nil {
		return TranslateResult{Error: err.Error()}
	}
	return TranslateResult{Data: result}
}

func (a *App) ExportToFile(data TranslationResponse) (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		dir = "."
	}
	filename := filepath.Join(dir, "Downloads", fmt.Sprintf("translation_%d.json", time.Now().Unix()))
	_ = os.MkdirAll(filepath.Dir(filename), 0755)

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

// ─── Core Translation Logic ───────────────────────────────────────────────────

func translateMetadata(
	ctx context.Context,
	client *genai.Client,
	model string,
	title string,
	description string,
	languages []string,
) (*TranslationResponse, error) {

	var targetList strings.Builder
	var outputFormat strings.Builder

	for i, lang := range languages {
		if i > 0 {
			targetList.WriteString(", ")
		}
		targetList.WriteString(lang)
		outputFormat.WriteString(fmt.Sprintf(`  "%s": { "title": "...", "description": "..." }`, lang))
		if i < len(languages)-1 {
			outputFormat.WriteString(",\n")
		}
	}

	prompt := fmt.Sprintf(`You are a professional YouTube metadata translator.
Translate the following TITLE and DESCRIPTION into the specified languages.

REQUIREMENTS:
- Preserve original meaning.
- Keep natural YouTube style.
- DO NOT add explanations.
- Title MUST be <= 100 characters.
- Description MUST be <= 5000 characters.
- Return ONLY valid JSON. Do not wrap JSON in markdown.
- Include ALL target languages.

TARGET LANGUAGES: %s

OUTPUT FORMAT (STRICT):
{
%s
}

INPUT:
TITLE: %s
DESCRIPTION: %s
`, targetList.String(), outputFormat.String(), title, description)

	contents := []*genai.Content{
		genai.NewContentFromText(prompt, genai.RoleUser),
	}

	resp, err := client.Models.GenerateContent(ctx, model, contents, nil)
	if err != nil {
		return nil, err
	}
	if len(resp.Candidates) == 0 {
		return nil, errors.New("no candidates returned")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return nil, errors.New("invalid model response structure")
	}

	outputText := strings.TrimSpace(candidate.Content.Parts[0].Text)

	// Strip markdown code fences if present
	if strings.HasPrefix(outputText, "```") {
		lines := strings.Split(outputText, "\n")
		if len(lines) > 1 {
			outputText = strings.Join(lines[1:], "\n")
		}
		outputText = strings.TrimSuffix(strings.TrimSpace(outputText), "```")
	}

	var result TranslationResponse
	if err := json.Unmarshal([]byte(strings.TrimSpace(outputText)), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	for lang, item := range result {
		if utf8.RuneCountInString(item.Title) > 100 {
			return nil, fmt.Errorf("%s: title vượt quá 100 ký tự", lang)
		}
		if utf8.RuneCountInString(item.Description) > 5000 {
			return nil, fmt.Errorf("%s: description vượt quá 5000 ký tự", lang)
		}
	}

	return &result, nil
}
