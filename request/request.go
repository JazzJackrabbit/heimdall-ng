package request

import "github.com/JazzJackrabbit/heimdall-ng/models"

type MimeType string

const (
	MimeTypeJSON       MimeType = "application/json"
	MimeTypeXML        MimeType = "application/xml"
	MimeTypePDF        MimeType = "application/pdf"
	MimeTypeZip        MimeType = "application/zip"
	MimeTypeForm       MimeType = "application/x-www-form-urlencoded"
	MimeTypeOctetStr   MimeType = "application/octet-stream"
	MimeTypeJavaScript MimeType = "application/javascript"

	MimeTypePlainText MimeType = "text/plain"
	MimeTypeHTML      MimeType = "text/html"
	MimeTypeCSS       MimeType = "text/css"
	MimeTypeCSV       MimeType = "text/csv"
	MimeTypeMarkdown  MimeType = "text/markdown"

	MimeTypeJPEG MimeType = "image/jpeg"
	MimeTypePNG  MimeType = "image/png"
	MimeTypeGIF  MimeType = "image/gif"
	MimeTypeSVG  MimeType = "image/svg+xml"
	MimeTypeWebP MimeType = "image/webp"
)

type Completion struct {
	Model         models.Model
	SystemMessage string
	UserMessage   string
	History       []Message
	Fallback      []models.Model
	// Temperature and TopP are sent only to models that still accept sampling
	// parameters. Anthropic, Gemini and OpenAI reasoning models ignore them.
	Temperature float32
	TopP        float32
	// IncludeThoughts asks the provider for readable reasoning text, returned
	// in response.Completion.Thoughts. Providers that return reasoning text by
	// default (ai&, OpenRouter) do so regardless.
	IncludeThoughts bool
	// CachePrompt marks the request for prompt caching on providers where
	// caching is opt-in (Anthropic). Providers that cache automatically
	// ignore it.
	CachePrompt bool
	Tags        map[string]string `json:"tags"`
}

type Message struct {
	// Role should either be 'user' or 'assistant'
	Role    string
	Content string
}
