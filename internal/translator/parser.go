package translator

import (
	"fmt"
	"strings"
)

func ParseLanguages(raw string) (map[string]string, []string, error) {
	lines := strings.Split(raw, "\n")
	langMap := make(map[string]string)
	codes := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return nil, nil, fmt.Errorf("dòng ngôn ngữ không hợp lệ: %q", line)
		}

		code := strings.TrimSpace(parts[0])
		name := strings.TrimSpace(parts[1])

		if code == "" || name == "" {
			return nil, nil, fmt.Errorf("dòng ngôn ngữ không hợp lệ: %q", line)
		}

		if _, exists := langMap[code]; exists {
			continue
		}

		langMap[code] = name
		codes = append(codes, code)
	}

	return langMap, codes, nil
}
