package translator

type Item struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Response map[string]Item

type Request struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	LanguagesRaw string `json:"languagesRaw"`
	SystemPrompt string `json:"systemPrompt"`
}

type Result struct {
	Data  *Response `json:"data,omitempty"`
	Error string    `json:"error,omitempty"`
}
