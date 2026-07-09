package service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/success-all/downloader-2607/internal/model"
)

const metadataTimeout = 30 * time.Second

var allowedDomains = []*regexp.Regexp{
	regexp.MustCompile(`(?:www\.)?youtube\.com`),
	regexp.MustCompile(`youtu\.be`),
	regexp.MustCompile(`(?:www\.|m\.)?tiktok\.com`),
}

// ValidateURL checks if the given URL belongs to an allowed video platform.
func ValidateURL(url string) bool {
	for _, re := range allowedDomains {
		if re.MatchString(url) {
			return true
		}
	}
	return false
}

// rawMetadata mirrors the relevant parts of yt-dlp JSON output.
type rawMetadata struct {
	Title     string       `json:"title"`
	Thumbnail string       `json:"thumbnail"`
	Duration  float64      `json:"duration"`
	Formats   []rawFormat  `json:"formats"`
}

type rawFormat struct {
	FormatID   string `json:"format_id"`
	Height     int    `json:"height"`
	Ext        string `json:"ext"`
	FormatNote string `json:"format_note"`
	VCodec     string `json:"vcodec"`
	ACodec     string `json:"acodec"`
	FPS        *int   `json:"fps"`
}

// FetchMetadata extracts video metadata using yt-dlp -j.
func FetchMetadata(url string) (*model.MetadataResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), metadataTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "yt-dlp", "-j", "--no-download", url)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start yt-dlp: %w", err)
	}

	// Log stderr in background
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			log.Debug().Str("source", "yt-dlp").Msg(scanner.Text())
		}
	}()

	var raw rawMetadata
	if err := json.NewDecoder(stdout).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to parse yt-dlp output: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("yt-dlp exited with error: %w", err)
	}

	resp := &model.MetadataResponse{
		Title:     raw.Title,
		Thumbnail: raw.Thumbnail,
		Duration:  raw.Duration,
		Formats:   make([]model.FormatInfo, 0, len(raw.Formats)),
	}

	seen := make(map[string]bool)
	for _, f := range raw.Formats {
		// Skip audio-only formats
		if f.VCodec == "none" || f.VCodec == "" {
			continue
		}

		res := fmt.Sprintf("%dp", f.Height)
		if f.Height == 0 {
			continue
		}

		key := res + "_" + f.Ext
		if seen[key] {
			continue
		}
		seen[key] = true

		info := model.FormatInfo{
			FormatID:   fmt.Sprintf("%d", f.FormatID),
			Resolution: res,
			Ext:        f.Ext,
		}
		if f.FormatNote != "" {
			info.Note = f.FormatNote
		}
		resp.Formats = append(resp.Formats, info)
	}

	return resp, nil
}

// DownloadStream runs yt-dlp and returns a ReadCloser of the video stream.
// For DASH formats (separate audio/video streams), it pipes through ffmpeg.
func DownloadStream(url, formatID string) (io.ReadCloser, error) {
	args := []string{"-f", formatID, "-o", "-", url}

	// If single format doesn't contain both audio and video, use best quality
	if !strings.Contains(formatID, "+") && !strings.HasSuffix(formatID, "(best)") {
		args = []string{"-f", formatID + "+bestaudio", "-o", "-", url}
	}

	cmd := exec.Command("yt-dlp", args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start yt-dlp: %w", err)
	}

	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			// Log progress lines
			if strings.Contains(line, "[download]") || strings.Contains(line, "[ExtractAudio]") {
				log.Info().Str("source", "yt-dlp").Msg(line)
			} else {
				log.Debug().Str("source", "yt-dlp").Msg(line)
			}
		}
	}()

	return &cmdReadCloser{cmd: cmd, closer: stdout}, nil
}

type cmdReadCloser struct {
	cmd    *exec.Cmd
	closer io.ReadCloser
}

func (c *cmdReadCloser) Read(p []byte) (int, error) {
	return c.closer.Read(p)
}

func (c *cmdReadCloser) Close() error {
	if err := c.closer.Close(); err != nil {
		return err
	}
	return c.cmd.Wait()
}