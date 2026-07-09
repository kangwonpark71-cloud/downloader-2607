package main

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/success-all/downloader-2607/internal/handler"
	"github.com/success-all/downloader-2607/internal/middleware"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

	app := fiber.New(fiber.Config{
		StreamRequestBody: true,
	})

	app.Use(middleware.Logger(log.Logger))

	api := app.Group("/api/v1")
	api.Post("/metadata", handler.HandleMetadata)

	limiter := middleware.NewDownloadLimiter(2)
	api.Get("/download", limiter.Limit(handler.HandleDownload))

	app.Static("/", "./public")
	app.Get("/*", func(c *fiber.Ctx) error {
		return c.SendFile("./public/index.html")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Info().Str("port", port).Msg("server starting")
	if err := app.Listen(fmt.Sprintf("0.0.0.0:%s", port)); err != nil {
		log.Fatal().Err(err).Msg("server failed to start")
	}
}
