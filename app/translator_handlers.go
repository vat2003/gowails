package app

import (
	"yt-translator/internal/config"
	"yt-translator/internal/translator"
)

func (a *App) GetConfig() config.AppConfig {
	return a.ConfigService.Get()
}

func (a *App) SaveConfig(cfg config.AppConfig) error {
	return a.ConfigService.Save(cfg)
}

func (a *App) Translate(req translator.Request) translator.Result {
	return a.TranslatorService.Translate(a.ctx, req)
}

func (a *App) ExportToFile(data translator.Response) (string, error) {
	return a.ExporterService.Export(data)
}
