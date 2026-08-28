package handler

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	Alias       string `json:"alias"`
	OriginalUrl string `json:"original_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
