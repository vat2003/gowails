package app

import (
	"context"

	"yt-translator/internal/config"
	"yt-translator/internal/exporter"
	"yt-translator/internal/loopvideo"
	"yt-translator/internal/translator"
)

type App struct {
	ctx               context.Context
	ConfigService     *config.Service
	LoopVideoService  *loopvideo.Service
	TranslatorService *translator.Service
	ExporterService   *exporter.JSONExporter
}

func NewApp() *App {
	cfgSvc := config.NewService()

	return &App{
		ConfigService:     cfgSvc,
		TranslatorService: translator.NewService(cfgSvc),
		ExporterService:   exporter.NewJSONExporter(),
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.ConfigService.Init()
}
