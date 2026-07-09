package model

// MetadataRequest is the request body for POST /api/v1/metadata.
type MetadataRequest struct {
	URL string `json:"url" validate:"required"`
}

// FormatInfo describes a single downloadable format.
type FormatInfo struct {
	FormatID   string `json:"format_id"`
	Resolution string `json:"resolution"`
	Ext        string `json:"ext"`
	Note       string `json:"note,omitempty"`
}

// MetadataResponse is the response for the metadata endpoint.
type MetadataResponse struct {
	Title     string       `json:"title"`
	Thumbnail string       `json:"thumbnail"`
	Duration  float64      `json:"duration"`
	Formats   []FormatInfo `json:"formats"`
}

// ErrorResponse is the common error response format.
type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// DownloadQuery are the query params for the download endpoint.
type DownloadQuery struct {
	URL      string `query:"url"`
	FormatID string `query:"format_id"`
}