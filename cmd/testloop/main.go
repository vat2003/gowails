package main

import (
	"context"
	"fmt"

	"yt-translator/internal/loopvideo"
)

func main() {

	svc := loopvideo.NewService()

	req := loopvideo.Request{
		InputDir:    "D:\\_________\\gowails\\assets",
		OutputDir:   "D:\\_________\\gowails\\assets\\output",
		LoopTime:    "00:03:10",
		LoopCount:   5,
		Mode:        loopvideo.ModeDuration,
		Concurrency: 1,
		Render:      true,
	}

	res := svc.Process(context.Background(), req)

	if res.Error != "" {
		fmt.Println("Error:", res.Error)
		return
	}

	for _, r := range res.Items {
		fmt.Println(r.InputFile, "->", r.Success)
	}
}
