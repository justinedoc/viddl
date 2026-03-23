package video

import (
    "context"
    "fmt"
    "os"
    "os/exec"
    "strings"
    "time"

    "github.com/justinedoc/viddl/internals/progress"
    "github.com/justinedoc/viddl/pkg"
)

type Video struct {
    InputPath   string
    OutputPath  string
    StartTime   string
    EndTime     string
    Resolution  string
    Orientation string
    IsURL       bool
    Tracker     *progress.Progress
    Ctx         context.Context
}

func (v *Video) Process() {
    var err error

    if v.IsURL {
        tempFile, downloadErr := downloadURL(v)
        if downloadErr != nil {
            if v.Ctx.Err() != nil {
                fmt.Printf("\r\033[KCancelled download: %s\n", v.InputPath)
            } else {
                fmt.Printf("\r\033[KFailed download %s: %v\n", v.InputPath, downloadErr)
            }
            return
        }
        
        v.InputPath = tempFile
        defer os.Remove(tempFile)
    }

    err = processVideo(v)
    if err != nil {
        if v.Ctx.Err() != nil {
            fmt.Printf("\r\033[KCancelled processing: %s\n", v.InputPath)
        } else {
            fmt.Printf("\r\033[KFailed processing %s: %v\n", v.InputPath, err)
        }
        return
    }

    v.Tracker.Increment()
}

func downloadURL(v *Video) (string, error) {
    tempOut := fmt.Sprintf("temp_%d.mp4", time.Now().UnixNano())

    res := "1080"
    if v.Resolution != "" {
        parts := strings.Split(v.Resolution, "x")
        if len(parts) == 2 {
            res = parts[1]
        }
    }

    opts := pkg.DownloadOptions{
        Res:       res,
        StartTime: v.StartTime,
        EndTime:   v.EndTime,
    }

    err := pkg.DownloadYtVideo(v.Ctx, v.InputPath, opts, tempOut)
    if err != nil {
        return "", err
    }

    v.StartTime = ""
    v.EndTime = ""

    return tempOut, nil
}

func processVideo(v *Video) error {
    args := []string{"-y", "-hide_banner", "-log_level", "info"}

    if v.StartTime != "" {
        args = append(args, "-ss", v.StartTime)
    }
    if v.EndTime != "" {
        args = append(args, "-to", v.EndTime)
    }

    args = append(args, "-i", v.InputPath)

    var filters []string
    if v.Resolution != "" {
        filters = append(filters, fmt.Sprintf("scale=%s", strings.ReplaceAll(v.Resolution, "x", ":")))
    }

    if v.Orientation != "" && v.Orientation != "original" {
        ratioMath := strings.ReplaceAll(v.Orientation, ":", "/")
        filters = append(filters, fmt.Sprintf("crop=ih*(%s):ih", ratioMath))
    }

    if len(filters) > 0 {
        args = append(args, "-vf", strings.Join(filters, ","))
    }

    args = append(args,
        "-vcodec", "libx264",
        "-crf", "28",
        "-preset", "faster",
        "-acodec", "aac",
        "-b:a", "165k",
        v.OutputPath,
    )

    cmd := exec.CommandContext(v.Ctx, "ffmpeg", args...)

    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    err := cmd.Run()

    if v.Ctx.Err() != nil {
        os.Remove(v.OutputPath)
        return v.Ctx.Err()
    }

    if err != nil {
        return err
    }

    return nil
}