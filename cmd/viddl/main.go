package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/justinedoc/viddl/internals/progress"
	"github.com/justinedoc/viddl/internals/video"
	"github.com/justinedoc/viddl/internals/worker"
)

func main() {
	inPtr := flag.String("in", "", "Input file, folder path, direct URL, or .txt file with URLs (required)")

	outPtr := flag.String("out", "output.mp4", "Output file or folder path")
	startPtr := flag.String("start", "", "Optional start time (00:00:10)")
	endPtr := flag.String("end", "", "Optional end time (00:00:20)")
	resPtr := flag.String("res", "", "Optional resolution (1280x720)")
	ratioPtr := flag.String("ratio", "", "Optional aspect ratio (16:9, 9:16)")

	flag.Parse()

	if *inPtr == "" {
		fmt.Println("Error: The -in flag is required.")
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	t0 := time.Now()
	tracker := &progress.Progress{}

	cfg := video.PrepConfig{
		InPath:      *inPtr,
		OutPath:     *outPtr,
		StartTime:   *startPtr,
		EndTime:     *endPtr,
		Resolution:  *resPtr,
		Orientation: *ratioPtr,
		Tracker:     tracker,
		Ctx:         ctx,
	}

	videos, err := video.BuildTasks(cfg)
	if err != nil {
		fmt.Printf("Error preparing tasks: %v\n", err)
		os.Exit(1)
	}

	if len(videos) == 0 {
		fmt.Println("No valid video files found to process.")
		os.Exit(1)
	}

	tracker.Total = len(videos)
	fmt.Printf("Starting batch processing of %d files...\n", tracker.Total)
	fmt.Printf("\rProgress: [%s] 0%% (0/%d)", strings.Repeat("-", 40), tracker.Total)

	tracker.Start()

	var tasks []worker.Task
	for _, v := range videos {
		tasks = append(tasks, v)
	}

	wp := worker.WorkerPool{
		Concurrency: 5,
		Tasks:       tasks,
	}

	wp.Run()

	tracker.Stop()

	if ctx.Err() != nil {
		fmt.Println("\n\nProcess halted by user.")
	} else {
		fmt.Printf("\n\nAll tasks completed in ~%v\n", time.Since(t0))
	}
}
