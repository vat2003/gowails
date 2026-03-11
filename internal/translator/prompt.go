package translator

import "strings"

func BuildPrompt(template, targetList, outputFormat, title, description string) string {
	prompt := template
	prompt = strings.ReplaceAll(prompt, "{{TARGET_LIST}}", targetList)
	prompt = strings.ReplaceAll(prompt, "{{OUTPUT_FORMAT}}", outputFormat)
	prompt = strings.ReplaceAll(prompt, "{{TITLE}}", title)
	prompt = strings.ReplaceAll(prompt, "{{DESC}}", description)
	return prompt
}
