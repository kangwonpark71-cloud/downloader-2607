package handler

import (
	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/success-all/downloader-2607/internal/model"
	"github.com/success-all/downloader-2607/internal/service"
)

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
		return err
	}
	return nil
}