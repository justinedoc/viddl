package pkg

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/lrstanley/go-ytdlp"
)

type DownloadOptions struct {
	Res       string
	StartTime string
	EndTime   string
}

func DownloadYtVideo(ctx context.Context, url string, options DownloadOptions, outputPath string) error {
	_, err := ytdlp.InstallAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to setup yt-dlp: %w", err)
	}

	if options.Res == "" {
		options.Res = "1080"
	}

	formatSelection := fmt.Sprintf("bestvideo[height<=%s]+bestaudio/best[height<=%s]/best", options.Res, options.Res)

	dl := ytdlp.New().
		Format(formatSelection).
		FormatSort("res,ext:mp4:m4a").
		RecodeVideo("mp4").
		Output(outputPath)

	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err == nil {
		dl.FFmpegLocation(ffmpegPath)
	}

	dl.JsRuntimes("nodejs,bun")

	if options.StartTime != "" || options.EndTime != "" {
		secStart := options.StartTime
		if secStart == "" {
			secStart = "0"
		}

		secEnd := options.EndTime
		if secEnd == "" {
			secEnd = "inf"
		}

		sectionArg := fmt.Sprintf("*%s-%s", secStart, secEnd)
		dl.DownloadSections(sectionArg)
	}

	_, err = dl.Run(ctx, url)
	return err
}
