package app

import "yt-translator/internal/loopvideo"

func (a *App) LoopVideo(req loopvideo.Request) loopvideo.Result {
	return a.LoopVideoService.Process(a.ctx, req)
}
