import { useState } from 'react'
import { fetchMetadata, getDownloadUrl } from './api'
import type { MetadataResponse } from './api'
import './App.css'

function formatDuration(seconds: number): string {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  if (h > 0) return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
  return `${m}:${s.toString().padStart(2, '0')}`
}

function App() {
  const [url, setUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [metadata, setMetadata] = useState<MetadataResponse | null>(null)
  const [selectedFormat, setSelectedFormat] = useState('')
  const [error, setError] = useState('')
  const [downloading, setDownloading] = useState(false)
  const [downloadUrl, setDownloadUrl] = useState('')
  const [progress, setProgress] = useState(0)

  const handleGetInfo = async () => {
    if (!url.trim()) return
    setError('')
    setLoading(true)
    setMetadata(null)
    try {
      const data = await fetchMetadata(url.trim())
      setMetadata(data)
      if (data.formats.length > 0) {
        setSelectedFormat(data.formats[0].format_id)
      }
    } catch {
      setError('Failed to fetch video info. Check the URL and try again.')
    } finally {
      setLoading(false)
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleGetInfo()
  }

  const handleDownload = () => {
    if (!metadata || !selectedFormat) return
    setDownloading(true)
    setProgress(0)

    const interval = setInterval(() => {
      setProgress(prev => {
        if (prev >= 95) {
          clearInterval(interval)
          return 95
        }
        return prev + Math.random() * 15
      })
    }, 500)

    const dlUrl = getDownloadUrl(url.trim(), selectedFormat)
    setDownloadUrl(dlUrl)
    window.location.href = dlUrl

    setTimeout(() => {
      clearInterval(interval)
      setProgress(100)
      setTimeout(() => {
        setDownloading(false)
        setProgress(0)
        setDownloadUrl('')
      }, 1000)
    }, 3000)
  }

  return (
    <div className="app">
      <header className="header">
        <h1>Link Downloader</h1>
        <p className="subtitle">YouTube & TikTok video downloader</p>
      </header>

      <main className="main">
        {!metadata && !loading && (
          <div className="input-section">
            <div className="input-group">
              <input
                type="url"
                className="url-input"
                placeholder="Paste YouTube or TikTok URL here..."
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                onKeyDown={handleKeyDown}
              />
              <button className="btn btn-primary" onClick={handleGetInfo}>
                Get Info
              </button>
            </div>
            {error && <p className="error">{error}</p>}
          </div>
        )}

        {loading && (
          <div className="loading-section">
            <div className="spinner" />
            <p>Fetching video information...</p>
          </div>
        )}

        {metadata && !loading && (
          <div className="result-section">
            <div className="video-info">
              <img
                src={metadata.thumbnail}
                alt={metadata.title}
                className="thumbnail"
              />
              <div className="video-details">
                <h2 className="video-title">{metadata.title}</h2>
                <p className="duration">Duration: {formatDuration(metadata.duration)}</p>
              </div>
            </div>

            <h3 className="formats-title">Available Formats</h3>
            <div className="formats-list">
              {metadata.formats.map((fmt) => (
                <label
                  key={fmt.format_id}
                  className={`format-card ${selectedFormat === fmt.format_id ? 'selected' : ''}`}
                >
                  <input
                    type="radio"
                    name="format"
                    value={fmt.format_id}
                    checked={selectedFormat === fmt.format_id}
                    onChange={() => setSelectedFormat(fmt.format_id)}
                  />
                  <div className="format-info">
                    <span className="format-resolution">{fmt.resolution}</span>
                    <span className="format-ext">{fmt.ext}</span>
                    {fmt.note && <span className="format-note">{fmt.note}</span>}
                  </div>
                </label>
              ))}
            </div>

            <button
              className="btn btn-download"
              onClick={handleDownload}
              disabled={downloading}
            >
              {downloading ? 'Downloading...' : 'Download'}
            </button>

            {downloading && (
              <div className="progress-bar-container">
                <div className="progress-bar" style={{ width: `${progress}%` }} />
                <span className="progress-text">{Math.round(progress)}%</span>
              </div>
            )}

            {downloadUrl && !downloading && (
              <p className="download-complete">
                Download started.{' '}
                <a href={downloadUrl} className="retry-link">Click here if it doesn't start.</a>
              </p>
            )}

            <button className="btn btn-back" onClick={() => { setMetadata(null); setError('') }}>
              &larr; Download another video
            </button>
          </div>
        )}
      </main>
    </div>
  )
}

export default App