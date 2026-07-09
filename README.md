# Link Downloader

YouTube, TikTok 등 주요 플랫폼의 영상 URL을 입력받아 다운로드하는 웹 서비스입니다.

## Architecture

```
[React Client] --> [Go API Server (Fiber)]
                        |
                        v
                  [yt-dlp] --> [ffmpeg] --> HTTP Stream
```

- **Frontend**: React + TypeScript + Vite
- **Backend**: Go + Fiber
- **Download Engine**: yt-dlp (subprocess)
- **Media Processing**: ffmpeg
- **Deploy**: Docker / Railway

## Features

- URL input → metadata fetch (title, thumbnail, duration, format list)
- Format/quality selection
- Direct stream download (no disk storage)
- Per-IP rate limiting (max 2 concurrent downloads)
- DASH format support via ffmpeg merge

## Prerequisites

- Go 1.22+
- Node.js 20+
- Python 3 + pip
- yt-dlp
- ffmpeg

## Quick Start

```bash
# Install yt-dlp
pip3 install yt-dlp

# Install ffmpeg
# Ubuntu: sudo apt install ffmpeg
# macOS: brew install ffmpeg

# Start backend
cd downloader-2607
go mod tidy
go run ./cmd/server &

# Start frontend (separate terminal)
cd client
npm install
npm run dev
```

Open http://localhost:5173

## API

### POST /api/v1/metadata
```json
{ "url": "https://www.youtube.com/watch?v=..." }
```

### GET /api/v1/download?url=...&format_id=...

## Docker

```bash
docker build -t downloader-2607 .
docker run -p 8080:8080 downloader-2607
```

## License

MIT