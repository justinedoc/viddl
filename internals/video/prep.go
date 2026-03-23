package video

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/justinedoc/viddl/internals/progress"
)

type PrepConfig struct {
	InPath      string
	OutPath     string
	StartTime   string
	EndTime     string
	Resolution  string
	Orientation string
	Tracker     *progress.Progress
	Ctx         context.Context
}

func BuildTasks(cfg PrepConfig) ([]*Video, error) {
	var videos []*Video

	if strings.HasPrefix(cfg.InPath, "https://") {
		videos = append(videos, createVideoTask(cfg.InPath, cfg.OutPath, cfg, true))
		return videos, nil
	}

	fileInfo, err := os.Stat(cfg.InPath)
	if err != nil {
		return nil, fmt.Errorf("reading input path: %v", err)
	}

	if !fileInfo.IsDir() && strings.HasSuffix(cfg.InPath, ".txt") {
		return parseTextFile(cfg)
	}

	if fileInfo.IsDir() {
		outDir := cfg.OutPath
		if outDir == "output.mp4" {
			outDir = "processed_videos"
		}
		os.MkdirAll(outDir, os.ModePerm)

		entries, _ := os.ReadDir(cfg.InPath)
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".mp4") {
				continue
			}
			inPath := filepath.Join(cfg.InPath, entry.Name())
			outPath := filepath.Join(outDir, entry.Name())
			videos = append(videos, createVideoTask(inPath, outPath, cfg, false))
		}
		return videos, nil
	}

	videos = append(videos, createVideoTask(cfg.InPath, cfg.OutPath, cfg, false))
	return videos, nil
}

func parseTextFile(cfg PrepConfig) ([]*Video, error) {
	var videos []*Video

	file, err := os.Open(cfg.InPath)
	if err != nil {
		return nil, fmt.Errorf("opening text file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "https://") {
			videos = append(videos, createVideoTask(line, cfg.OutPath, cfg, true))
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading text file: %v", err)
	}

	return videos, nil
}

func createVideoTask(inPath string, outPath string, cfg PrepConfig, isURL bool) *Video {
	return &Video{
		InputPath:   inPath,
		OutputPath:  outPath,
		StartTime:   cfg.StartTime,
		EndTime:     cfg.EndTime,
		Resolution:  cfg.Resolution,
		Orientation: cfg.Orientation,
		IsURL:       isURL,
		Tracker:     cfg.Tracker,
		Ctx:         cfg.Ctx,
	}
}
