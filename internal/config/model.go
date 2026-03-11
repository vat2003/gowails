package config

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

func DefaultConfig() AppConfig {
	return AppConfig{
		Model:   "gemini-3.0-flash-preview",
		APIKeys: []APIKeyEntry{},
	}
}
