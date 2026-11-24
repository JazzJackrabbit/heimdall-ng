package response

import (
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
)

type Event struct {
	Timestamp   time.Time
	Description string
}

type Logging struct {
	Completed bool
	Start     time.Time
	End       time.Time
	Events    []Event
	Model     models.Model
	SystemMsg string
	UserMsg   string
	Response  string
}

// Usage is the token count of one request. CompletionTokens always includes
// ReasoningTokens, and PromptTokens always includes CachedInputTokens and
// CacheWriteTokens.
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	// CachedInputTokens is the part of PromptTokens read from the prompt cache.
	CachedInputTokens int
	// CacheWriteTokens is the part of PromptTokens written to the prompt cache.
	CacheWriteTokens int
	// ReasoningTokens is the part of CompletionTokens spent on reasoning.
	ReasoningTokens int
	// CostUSD is the cost the provider reported for the request, or 0 when the
	// provider does not report one.
	CostUSD float64
}

// StopReason is why the model stopped, normalized across providers.
type StopReason string

const (
	// StopReasonStop is a normal end of the answer.
	StopReasonStop StopReason = "stop"
	// StopReasonMaxTokens means the output token limit cut the answer short.
	StopReasonMaxTokens StopReason = "max_tokens"
	// StopReasonRefusal means the model declined to answer.
	StopReasonRefusal StopReason = "refusal"
	// StopReasonContentFilter means a provider safety filter ended the answer.
	StopReasonContentFilter StopReason = "content_filter"
)

// Citation is a source the provider cited in the answer.
type Citation struct {
	URL   string
	Title string
}

type Completion struct {
	Content    string
	Thoughts   string
	Model      string
	Usage      Usage
	StopReason StopReason
	Citations  []Citation
	RequestLog Logging
	// MimeType is the media type of Content when the model returns an image.
	// It is empty for text.
	MimeType    string
	RawRequest  []byte
	RawResponse []byte
}
