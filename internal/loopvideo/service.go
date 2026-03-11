package loopvideo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Process(ctx context.Context, req Request) Result {
	if err := validateRequest(req); err != nil {
		return Result{Error: err.Error()}
	}

	files, err := collectVideoFiles(req.InputDir)
	if err != nil {
		return Result{Error: err.Error()}
	}
	if len(files) == 0 {
		return Result{Error: "không tìm thấy file video trong thư mục input"}
	}

	if err := os.MkdirAll(req.OutputDir, 0755); err != nil {
		return Result{Error: fmt.Sprintf("không thể tạo output dir: %v", err)}
	}

	workers := req.Concurrency
	if workers <= 0 {
		workers = 1
	}

	type job struct {
		path string
	}
	type out struct {
		item FileResult
	}

	jobs := make(chan job)
	results := make(chan out, len(files))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				item := s.processOne(ctx, req, j.path)
				results <- out{item: item}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, f := range files {
			select {
			case <-ctx.Done():
				return
			case jobs <- job{path: f}:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	items := make([]FileResult, 0, len(files))
	for r := range results {
		items = append(items, r.item)
	}

	return Result{Items: items}
}

func (s *Service) processOne(ctx context.Context, req Request, inputFile string) FileResult {
	base := filepath.Base(inputFile)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	outputFile := filepath.Join(req.OutputDir, name+".mp4")

	args, err := buildFFmpegArgs(req, inputFile, outputFile)
	if err != nil {
		return FileResult{
			InputFile:  inputFile,
			OutputFile: outputFile,
			Success:    false,
			Message:    err.Error(),
		}
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return FileResult{
			InputFile:  inputFile,
			OutputFile: outputFile,
			Success:    false,
			Message:    strings.TrimSpace(string(output)),
		}
	}

	return FileResult{
		InputFile:  inputFile,
		OutputFile: outputFile,
		Success:    true,
		Message:    "ok",
	}
}

func validateRequest(req Request) error {
	if strings.TrimSpace(req.InputDir) == "" {
		return errors.New("input folder không được để trống")
	}
	if strings.TrimSpace(req.OutputDir) == "" {
		return errors.New("output folder không được để trống")
	}

	switch req.Mode {
	case ModeDuration:
		if strings.TrimSpace(req.LoopTime) == "" {
			return errors.New("loop time không được để trống khi mode=duration")
		}
	case ModeCount:
		if req.LoopCount < 1 {
			return errors.New("loop count phải >= 1 khi mode=count")
		}
	default:
		return errors.New("mode không hợp lệ")
	}

	if req.Concurrency < 1 {
		return errors.New("số file xử lý đồng thời phải >= 1")
	}

	return nil
}

func collectVideoFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".mp4", ".mov", ".mkv", ".avi", ".webm", ".m4v":
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}

	return files, nil
}

func buildFFmpegArgs(req Request, inputFile, outputFile string) ([]string, error) {
	// render mode: tuyệt đối không dùng -c copy
	videoArgs := []string{
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "20",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
	}

	switch req.Mode {
	case ModeDuration:
		// loop vô hạn input rồi cắt đúng thời lượng yêu cầu
		args := []string{
			"-y",
			"-stream_loop", "-1",
			"-i", inputFile,
			"-t", req.LoopTime,
			"-map", "0:v:0",
			"-map", "0:a?",
		}
		args = append(args, videoArgs...)
		args = append(args, outputFile)
		return args, nil

	case ModeCount:
		// total count = LoopCount
		// ffmpeg stream_loop là số lần lặp thêm, nên cần count-1
		loopTimes := req.LoopCount - 1
		args := []string{
			"-y",
			"-stream_loop", strconv.Itoa(loopTimes),
			"-i", inputFile,
			"-map", "0:v:0",
			"-map", "0:a?",
		}
		args = append(args, videoArgs...)
		args = append(args, outputFile)
		return args, nil
	}

	return nil, errors.New("mode không hợp lệ")
}

func FFmpegExists() bool {
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name = "ffmpeg.exe"
	}
	_, err := exec.LookPath(name)
	return err == nil
}
