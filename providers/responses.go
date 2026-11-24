package providers

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

// responsesCall describes one call to a Responses API (OpenAI or xAI). The
// provider fills it from the request and the model's params. Temperature and
// TopP are already filtered: zero means "do not send".
type responsesCall struct {
	Model   string
	System  string
	History []request.Message
	User    string
	Images  []responsesImage
	// Files maps a filename to its content, as a data URL or raw base64 PDF.
	Files           map[string]string
	MaxOutputTokens int
	Effort          models.ReasoningEffort
	Summary         bool
	Schema          map[string]any
	Verbosity       string
	Temperature     float32
	TopP            float32
}

type responsesImage struct {
	URL    string
	Detail string
}

type responsesRequest struct {
	Model           string               `json:"model"`
	Instructions    string               `json:"instructions,omitempty"`
	Input           []responsesInputItem `json:"input"`
	Stream          bool                 `json:"stream"`
	Store           bool                 `json:"store"`
	MaxOutputTokens int                  `json:"max_output_tokens,omitempty"`
	Reasoning       *responsesReasoning  `json:"reasoning,omitempty"`
	Text            *responsesText       `json:"text,omitempty"`
	Temperature     *float32             `json:"temperature,omitempty"`
	TopP            *float32             `json:"top_p,omitempty"`
}

type responsesInputItem struct {
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type responsesPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Filename string `json:"filename,omitempty"`
	FileData string `json:"file_data,omitempty"`
}

type responsesReasoning struct {
	Effort  models.ReasoningEffort `json:"effort,omitempty"`
	Summary string                 `json:"summary,omitempty"`
}

type responsesText struct {
	Format    map[string]any `json:"format,omitempty"`
	Verbosity string         `json:"verbosity,omitempty"`
}

// buildResponsesRequest turns a call into the JSON body for POST /responses.
// The system message goes in instructions, history becomes message items and
// the final user message carries images, files and text together.
func buildResponsesRequest(c responsesCall) responsesRequest {
	input := make([]responsesInputItem, 0, len(c.History)+1)
	for _, msg := range c.History {
		if msg.Role == "assistant" {
			input = append(input, responsesInputItem{Type: "message", Role: "assistant", Content: msg.Content})
			continue
		}
		input = append(input, responsesInputItem{
			Type:    "message",
			Role:    msg.Role,
			Content: []responsesPart{{Type: "input_text", Text: msg.Content}},
		})
	}

	parts := make([]responsesPart, 0, len(c.Images)+len(c.Files)+1)
	for _, img := range c.Images {
		detail := img.Detail
		if detail == "" {
			detail = "auto"
		}
		parts = append(parts, responsesPart{Type: "input_image", ImageURL: img.URL, Detail: detail})
	}
	names := make([]string, 0, len(c.Files))
	for name := range c.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		parts = append(parts, responsesPart{
			Type:     "input_file",
			Filename: name,
			FileData: pdfDataURL(c.Files[name]),
		})
	}
	parts = append(parts, responsesPart{Type: "input_text", Text: c.User})
	input = append(input, responsesInputItem{Type: "message", Role: "user", Content: parts})

	req := responsesRequest{
		Model:           c.Model,
		Instructions:    c.System,
		Input:           input,
		Stream:          true,
		Store:           false,
		MaxOutputTokens: c.MaxOutputTokens,
	}

	if c.Effort != "" || c.Summary {
		req.Reasoning = &responsesReasoning{Effort: c.Effort}
		if c.Summary {
			req.Reasoning.Summary = "auto"
		}
	}

	if format := responsesFormat(c.Schema); format != nil || c.Verbosity != "" {
		req.Text = &responsesText{Format: format, Verbosity: c.Verbosity}
	}

	if c.Temperature != 0 {
		t := c.Temperature
		req.Temperature = &t
	}
	if c.TopP != 0 {
		p := c.TopP
		req.TopP = &p
	}

	return req
}

// pdfDataURL accepts a PDF as a data URL or as raw base64 and returns the
// data URL form the input_file part takes.
func pdfDataURL(data string) string {
	if strings.HasPrefix(data, "data:") {
		return data
	}
	return "data:application/pdf;base64," + data
}

var invalidSchemaName = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// responsesFormat maps a StructuredOutput value onto text.format. It takes the
// Chat Completions json_schema shape ({"name", "schema", "strict",
// "description"}) or a bare JSON schema, which is sent under the name
// "output". strict is sent only when the caller sets it, because strict mode
// rejects schemas that leave additionalProperties open or fields optional.
func responsesFormat(schema map[string]any) map[string]any {
	if len(schema) == 0 {
		return nil
	}

	format := map[string]any{"type": "json_schema"}
	inner, wrapped := schema["schema"].(map[string]any)
	if !wrapped {
		format["name"] = "output"
		format["schema"] = schema
		return format
	}

	name, _ := schema["name"].(string)
	name = invalidSchemaName.ReplaceAllString(name, "_")
	if len(name) > 64 {
		name = name[:64]
	}
	if name == "" {
		name = "output"
	}
	format["name"] = name
	format["schema"] = inner
	if strict, ok := schema["strict"].(bool); ok {
		format["strict"] = strict
	}
	if description, ok := schema["description"].(string); ok && description != "" {
		format["description"] = description
	}

	return format
}

// statusError is a non-200 reply from a provider. RetryAfter is the delay the
// provider asked for in Retry-After or retry-after-ms, or zero.
type statusError struct {
	Provider   string
	StatusCode int
	RetryAfter time.Duration
	Body       string
}

func (e *statusError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("%s returned status %d", e.Provider, e.StatusCode)
	}
	return fmt.Sprintf("%s returned status %d: %s", e.Provider, e.StatusCode, e.Body)
}

func newStatusError(provider string, resp *http.Response) *statusError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return &statusError{
		Provider:   provider,
		StatusCode: resp.StatusCode,
		RetryAfter: parseRetryAfter(resp.Header),
		Body:       strings.TrimSpace(string(body)),
	}
}

// parseRetryAfter reads retry-after-ms, then Retry-After as seconds or as an
// HTTP date.
func parseRetryAfter(h http.Header) time.Duration {
	if ms, err := strconv.ParseFloat(h.Get("retry-after-ms"), 64); err == nil && ms > 0 {
		return time.Duration(ms * float64(time.Millisecond))
	}
	value := h.Get("Retry-After")
	if value == "" {
		return 0
	}
	if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 {
		return time.Duration(secs * float64(time.Second))
	}
	if at, err := http.ParseTime(value); err == nil {
		if d := time.Until(at); d > 0 {
			return d
		}
	}
	return 0
}

// retryDelay is the wait before retry number attempt: the provider's
// Retry-After when the last error carried one, otherwise exponential backoff
// with jitter. Both are capped at maxBackoff.
func retryDelay(err error, attempt int, initialBackoff, maxBackoff time.Duration) time.Duration {
	var se *statusError
	if errors.As(err, &se) && se.RetryAfter > 0 {
		return min(se.RetryAfter, maxBackoff)
	}

	backoff := min(initialBackoff*time.Duration(1<<attempt), maxBackoff)

	var randomBytes [8]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		return backoff
	}
	randFloat := float64(binary.LittleEndian.Uint64(randomBytes[:])) / (1 << 64)
	return time.Duration(float64(backoff) * (0.8 + 0.4*randFloat))
}

// responsesEvent is the subset of Responses API stream events heimdall reads.
// Events are told apart by their type field, so streams with and without
// "event:" lines parse the same way.
type responsesEvent struct {
	Type         string             `json:"type"`
	Delta        string             `json:"delta"`
	ItemID       string             `json:"item_id"`
	SummaryIndex *int               `json:"summary_index"`
	ContentIndex *int               `json:"content_index"`
	Code         string             `json:"code"`
	Message      string             `json:"message"`
	Error        *responsesError    `json:"error"`
	Response     *responsesResponse `json:"response"`
}

type responsesError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type responsesResponse struct {
	Status            string `json:"status"`
	IncompleteDetails *struct {
		Reason string `json:"reason"`
	} `json:"incomplete_details"`
	Error  *responsesError `json:"error"`
	Output []struct {
		Type    string `json:"type"`
		Content []struct {
			Type    string `json:"type"`
			Text    string `json:"text"`
			Refusal string `json:"refusal"`
		} `json:"content"`
	} `json:"output"`
	Usage *struct {
		InputTokens        int `json:"input_tokens"`
		InputTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"input_tokens_details"`
		OutputTokens        int `json:"output_tokens"`
		OutputTokensDetails struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"output_tokens_details"`
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// doResponsesRequest sends a call to {baseURL}/responses and reads the stream.
// Answer text goes to chunkHandler (when set) and Content, reasoning text goes
// to Thoughts. The int result is the HTTP status of a non-200 reply.
func doResponsesRequest(
	ctx context.Context,
	client http.Client,
	provider string,
	baseURL string,
	key string,
	call responsesCall,
	modelName string,
	chunkHandler func(chunk string) error,
) (response.Completion, int, error) {
	body, err := json.Marshal(buildResponsesRequest(call))
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		baseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+key)

	resp, err := client.Do(httpReq) //nolint:gosec // URL is a known API endpoint
	if err != nil {
		return response.Completion{}, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return response.Completion{}, resp.StatusCode, newStatusError(provider, resp)
	}

	res, err := readResponsesStream(resp.Body, provider, chunkHandler)
	if err != nil {
		return response.Completion{}, 0, err
	}
	res.Model = modelName
	res.RawRequest = body
	return res, 0, nil
}

// readResponsesStream parses a Responses API event stream into a completion.
func readResponsesStream(
	r io.Reader,
	provider string,
	chunkHandler func(chunk string) error,
) (response.Completion, error) {
	var (
		content   strings.Builder
		thoughts  strings.Builder
		rawEvents []json.RawMessage
		lastPart  string
		final     *responsesResponse
		refused   bool
	)

	writeThought := func(part, delta string) {
		if part != lastPart && thoughts.Len() > 0 {
			thoughts.WriteString("\n\n")
		}
		lastPart = part
		thoughts.WriteString(delta)
	}

	emit := func(text string) error {
		content.WriteString(text)
		if chunkHandler != nil && text != "" {
			return chunkHandler(text)
		}
		return nil
	}

	err := readSSE(r, func(e sseEvent) error {
		var ev responsesEvent
		if err := json.Unmarshal(e.Data, &ev); err != nil {
			return fmt.Errorf("unmarshal %s event: %w", provider, err)
		}
		rawEvents = append(rawEvents, json.RawMessage(e.Data))

		switch ev.Type {
		case "response.output_text.delta":
			return emit(ev.Delta)
		case "response.refusal.delta":
			refused = true
			return emit(ev.Delta)
		case "response.reasoning_summary_text.delta":
			writeThought(fmt.Sprintf("summary:%s:%d", ev.ItemID, derefInt(ev.SummaryIndex)), ev.Delta)
		case "response.reasoning_text.delta":
			writeThought(fmt.Sprintf("text:%s:%d", ev.ItemID, derefInt(ev.ContentIndex)), ev.Delta)
		case "response.completed", "response.incomplete":
			final = ev.Response
			return errStopSSE
		case "response.failed":
			msg := "response failed"
			if ev.Response != nil && ev.Response.Error != nil {
				msg = describeResponsesError(ev.Response.Error.Code, ev.Response.Error.Message)
			}
			return fmt.Errorf("%s: %s", provider, msg)
		case "error":
			code, msg := ev.Code, ev.Message
			if ev.Error != nil {
				code, msg = ev.Error.Code, ev.Error.Message
			}
			return fmt.Errorf("%s stream error: %s", provider, describeResponsesError(code, msg))
		}
		return nil
	})
	if err != nil {
		return response.Completion{}, err
	}
	if final == nil {
		return response.Completion{}, fmt.Errorf("%s stream ended before the response completed", provider)
	}

	// A stream that carried no text deltas still has the answer in output.
	if content.Len() == 0 {
		for _, item := range final.Output {
			if item.Type != "message" {
				continue
			}
			for _, part := range item.Content {
				switch part.Type {
				case "output_text":
					if err := emit(part.Text); err != nil {
						return response.Completion{}, err
					}
				case "refusal":
					refused = true
					if err := emit(part.Refusal); err != nil {
						return response.Completion{}, err
					}
				}
			}
		}
	}

	rawResp, err := json.Marshal(rawEvents)
	if err != nil {
		return response.Completion{}, fmt.Errorf("marshal raw response events: %w", err)
	}

	return response.Completion{
		Content:     content.String(),
		Thoughts:    thoughts.String(),
		Usage:       responsesUsage(final),
		StopReason:  responsesStopReason(final, refused),
		RawResponse: rawResp,
	}, nil
}

func responsesUsage(r *responsesResponse) response.Usage {
	if r.Usage == nil {
		return response.Usage{}
	}
	u := response.Usage{
		PromptTokens:      r.Usage.InputTokens,
		CompletionTokens:  r.Usage.OutputTokens,
		TotalTokens:       r.Usage.TotalTokens,
		CachedInputTokens: r.Usage.InputTokensDetails.CachedTokens,
		ReasoningTokens:   r.Usage.OutputTokensDetails.ReasoningTokens,
	}
	if u.TotalTokens == 0 {
		u.TotalTokens = u.PromptTokens + u.CompletionTokens
	}
	return u
}

func responsesStopReason(r *responsesResponse, refused bool) response.StopReason {
	if refused {
		return response.StopReasonRefusal
	}
	if r.Status == "incomplete" && r.IncompleteDetails != nil {
		switch r.IncompleteDetails.Reason {
		case "max_output_tokens":
			return response.StopReasonMaxTokens
		case "content_filter":
			return response.StopReasonContentFilter
		}
	}
	return response.StopReasonStop
}

func describeResponsesError(code, message string) string {
	switch {
	case code != "" && message != "":
		return code + ": " + message
	case message != "":
		return message
	case code != "":
		return code
	default:
		return "unknown error"
	}
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
