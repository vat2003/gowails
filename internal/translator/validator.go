package translator

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func ValidateInput(req Request) error {
	if strings.TrimSpace(req.Title) == "" {
		return fmt.Errorf("title không được để trống")
	}
	if strings.TrimSpace(req.Description) == "" {
		return fmt.Errorf("description không được để trống")
	}
	if strings.TrimSpace(req.LanguagesRaw) == "" {
		return fmt.Errorf("vui lòng nhập target languages")
	}
	if strings.TrimSpace(req.SystemPrompt) == "" {
		return fmt.Errorf("system prompt không được để trống")
	}
	return nil
}

func ValidateResult(result Response, languages []string) error {
	for _, lang := range languages {
		item, ok := result[lang]
		if !ok {
			return fmt.Errorf("thiếu ngôn ngữ trong kết quả: %s", lang)
		}
		if strings.TrimSpace(item.Title) == "" {
			return fmt.Errorf("%s: title trống", lang)
		}
		if strings.TrimSpace(item.Description) == "" {
			return fmt.Errorf("%s: description trống", lang)
		}
		if utf8.RuneCountInString(item.Title) > 100 {
			return fmt.Errorf("%s: title vượt quá 100 ký tự", lang)
		}
		if utf8.RuneCountInString(item.Description) > 5000 {
			return fmt.Errorf("%s: description vượt quá 5000 ký tự", lang)
		}
	}
	return nil
}
