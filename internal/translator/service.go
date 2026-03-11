package translator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"yt-translator/internal/config"

	"google.golang.org/genai"
)

type ConfigProvider interface {
	Get() config.AppConfig
}

type Service struct {
	config ConfigProvider
}

func NewService(cfg ConfigProvider) *Service {
	return &Service{config: cfg}
}

func (s *Service) Translate(ctx context.Context, req Request) Result {
	if err := ValidateInput(req); err != nil {
		return Result{Error: err.Error()}
	}

	cfg := s.config.Get()
	activeKey := findActiveKey(cfg)
	if activeKey == "" {
		return Result{Error: "API key chưa được cấu hình. Vui lòng vào Settings."}
	}

	_, languages, err := ParseLanguages(req.LanguagesRaw)
	if err != nil {
		return Result{Error: err.Error()}
	}
	if len(languages) == 0 {
		return Result{Error: "Không có ngôn ngữ hợp lệ trong Target Languages."}
	}

	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = config.DefaultConfig().Model
	}

	if ctx == nil {
		ctx = context.Background()
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  activeKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return Result{Error: fmt.Sprintf("Không thể kết nối Gemini: %v", err)}
	}

	reqCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	resp, err := s.translateMetadata(reqCtx, client, model, req.Title, req.Description, languages, req.SystemPrompt)
	if err != nil {
		return Result{Error: err.Error()}
	}

	return Result{Data: resp}
}

func (s *Service) translateMetadata(
	ctx context.Context,
	client *genai.Client,
	model string,
	title string,
	description string,
	languages []string,
	promptTemplate string,
) (*Response, error) {
	if client == nil {
		return nil, errors.New("client is nil")
	}

	targetListStr := strings.Join(languages, ", ")

	var outputFormat strings.Builder
	for i, lang := range languages {
		outputFormat.WriteString(fmt.Sprintf(`  %q: { "title": "...", "description": "..." }`, lang))
		if i < len(languages)-1 {
			outputFormat.WriteString(",\n")
		}
	}

	finalPrompt := BuildPrompt(
		promptTemplate,
		targetListStr,
		outputFormat.String(),
		title,
		description,
	)

	contents := []*genai.Content{
		genai.NewContentFromText(finalPrompt, genai.RoleUser),
	}

	genResp, err := client.Models.GenerateContent(ctx, model, contents, nil)
	if err != nil {
		return nil, fmt.Errorf("generate content failed: %w", err)
	}
	if len(genResp.Candidates) == 0 {
		return nil, errors.New("no candidates returned")
	}

	outputText := extractTextFromCandidate(genResp.Candidates[0])
	if strings.TrimSpace(outputText) == "" {
		return nil, errors.New("empty text response from model")
	}

	outputText = cleanModelJSON(outputText)

	var result Response
	if err := json.Unmarshal([]byte(outputText), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	if err := ValidateResult(result, languages); err != nil {
		return nil, err
	}

	return &result, nil
}

func findActiveKey(cfg config.AppConfig) string {
	for _, k := range cfg.APIKeys {
		if k.ID == cfg.ActiveKeyID && strings.TrimSpace(k.Value) != "" {
			return strings.TrimSpace(k.Value)
		}
	}
	for _, k := range cfg.APIKeys {
		if strings.TrimSpace(k.Value) != "" {
			return strings.TrimSpace(k.Value)
		}
	}
	return ""
}

func extractTextFromCandidate(candidate *genai.Candidate) string {
	if candidate == nil || candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return ""
	}

	var sb strings.Builder
	for _, part := range candidate.Content.Parts {
		if strings.TrimSpace(part.Text) == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(part.Text)
	}

	return strings.TrimSpace(sb.String())
}

func cleanModelJSON(s string) string {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(strings.ToLower(s), "```json") {
		s = s[len("```json"):]
		s = strings.TrimSpace(s)
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSpace(s)
	}

	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}

	return s
}
