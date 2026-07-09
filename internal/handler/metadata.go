package handler

import (
	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"github.com/success-all/downloader-2607/internal/model"
	"github.com/success-all/downloader-2607/internal/service"
)

// HandleMetadata handles POST /api/v1/metadata
func HandleMetadata(c *fiber.Ctx) error {
	var req model.MetadataRequest
	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("invalid metadata request body")
		return c.Status(400).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request body. Provide a JSON with a 'url' field.",
			},
		})
	}

	if req.URL == "" {
		return c.Status(400).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "INVALID_REQUEST",
				Message: "URL is required.",
			},
		})
	}

	if !service.ValidateURL(req.URL) {
		log.Warn().Str("url", req.URL).Msg("unsupported URL domain")
		return c.Status(400).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "INVALID_URL",
				Message: "URL is not supported. Only YouTube and TikTok URLs are accepted.",
			},
		})
	}

	metadata, err := service.FetchMetadata(req.URL)
	if err != nil {
		log.Error().Err(err).Str("url", req.URL).Msg("failed to fetch metadata")
		return c.Status(500).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "EXTRACTION_FAILED",
				Message: "Failed to extract video information. The URL may be invalid or the video may be unavailable.",
			},
		})
	}

	log.Info().Str("title", metadata.Title).Str("url", req.URL).Msg("metadata fetched")
	return c.JSON(metadata)
}

// HandleDownload handles GET /api/v1/download
func HandleDownload(c *fiber.Ctx) error {
	url := c.Query("url")
	formatID := c.Query("format_id")

	if url == "" || formatID == "" {
		return c.Status(400).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "INVALID_REQUEST",
				Message: "Both 'url' and 'format_id' query parameters are required.",
			},
		})
	}

	if !service.ValidateURL(url) {
		return c.Status(400).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "INVALID_URL",
				Message: "URL is not supported.",
			},
		})
	}

	stream, err := service.DownloadStream(url, formatID)
	if err != nil {
		log.Error().Err(err).Str("url", url).Str("format", formatID).Msg("download failed")
		return c.Status(500).JSON(model.ErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{
				Code:    "DOWNLOAD_FAILED",
				Message: "Failed to start download.",
			},
		})
	}
	defer stream.Close()

	c.Set("Content-Type", "video/mp4")
	c.Set("Content-Disposition", "attachment; filename=\"video.mp4\"")

	if _, err := io.Copy(c.Response().BodyWriter(), stream); err != nil {
		log.Error().Err(err).Msg("stream write error")
	}
	return nil
}