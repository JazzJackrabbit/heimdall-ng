package providers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

// googleBaseURL is the Gemini API root. Completions are sent to
// {googleBaseURL}/interactions.
var googleBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// geminiAPIRevision pins the Interactions API schema (the "steps" schema).
const geminiAPIRevision = "2026-05-20"

type geminiInteractionRequest struct {
	Model             string                  `json:"model"`
	SystemInstruction string                  `json:"system_instruction,omitempty"`
	Input             []geminiStep            `json:"input"`
	Tools             []map[string]any        `json:"tools,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generation_config,omitempty"`
	ResponseFormat    map[string]any          `json:"response_format,omitempty"`
	Stream            bool                    `json:"stream"`
	Store             bool                    `json:"store"`
}

type geminiGenerationConfig struct {
	ThinkingLevel     string `json:"thinking_level,omitempty"`
	ThinkingSummaries string `json:"thinking_summaries,omitempty"`
}

// geminiStep is a turn in the input: user_input or model_output.
type geminiStep struct {
	Type    string          `json:"type"`
	Content []geminiContent `json:"content"`
}

// geminiContent is one input part: text, image, document, audio or video.
// Media carries either inline base64 Data or a URI.
type geminiContent struct {
	Type       string `json:"type"`
	Text       string `json:"text,omitempty"`
	Data       string `json:"data,omitempty"`
	URI        string `json:"uri,omitempty"`
	MimeType   string `json:"mime_type,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

// buildGeminiInteraction turns a completion request into an Interactions
// request body. Temperature and top_p are never sent: Gemini deprecated them
// and ignores them.
func buildGeminiInteraction(req request.Completion) (geminiInteractionRequest, error) {
	gm, ok := req.Model.(models.GeminiModel)
	if !ok {
		return geminiInteractionRequest{}, fmt.Errorf(
			"unsupported Gemini model: %s",
			req.Model.GetName(),
		)
	}
	params := gm.GetGeminiParams()

	out := geminiInteractionRequest{
		Model:  req.Model.GetName(),
		Stream: true,
		Store:  false,
	}

	for _, his := range req.History {
		stepType := "user_input"
		if his.Role == "assistant" || his.Role == "model" {
			stepType = "model_output"
		}
		out.Input = append(out.Input, geminiStep{
			Type:    stepType,
			Content: []geminiContent{{Type: "text", Text: his.Content}},
		})
	}

	// Image models take a single prompt and do not apply system
	// instructions, so the system message is folded into the prompt text.
	userText := req.UserMessage
	if params.ImageOutput {
		userText = imagePromptText(req)
	} else {
		out.SystemInstruction = req.SystemMessage
	}

	var parts []geminiContent
	if userText != "" {
		parts = append(parts, geminiContent{Type: "text", Text: userText})
	}
	resolution := string(params.MediaResolution)
	for _, img := range params.ImageFile {
		parts = append(parts, geminiMediaPart("image", img.MimeType, img.Data, resolution))
	}
	for _, pdf := range params.PdfFiles {
		parts = append(parts, geminiMediaPart("document", "application/pdf", string(pdf), resolution))
	}
	for _, file := range params.Files {
		parts = append(parts, geminiMediaPart(geminiContentType(file.MimeType), file.MimeType, file.Data, resolution))
	}
	if len(parts) == 0 {
		return geminiInteractionRequest{}, errors.New("gemini request has no user message or files")
	}
	out.Input = append(out.Input, geminiStep{Type: "user_input", Content: parts})

	config := geminiGenerationConfig{ThinkingLevel: string(params.ThinkingLevel)}
	if req.IncludeThoughts {
		config.ThinkingSummaries = "auto"
	}
	if config != (geminiGenerationConfig{}) {
		out.GenerationConfig = &config
	}

	switch {
	case params.ImageOutput:
		format := map[string]any{"type": "image"}
		if params.AspectRatio != "" {
			format["aspect_ratio"] = string(params.AspectRatio)
		}
		out.ResponseFormat = format
	case len(params.StructuredOutput) > 0:
		out.ResponseFormat = map[string]any{
			"type":      "text",
			"mime_type": "application/json",
			"schema":    params.StructuredOutput,
		}
	}

	for _, tool := range params.Tools {
		for name, conf := range tool {
			entry := map[string]any{"type": name}
			for k, v := range conf {
				entry[k] = v
			}
			out.Tools = append(out.Tools, entry)
		}
	}

	return out, nil
}

// geminiMediaPart builds an image, document, audio or video part. https and
// gs URLs are sent as a URI; anything else is base64, with any data URL
// prefix removed.
func geminiMediaPart(kind, mimeType, data, resolution string) geminiContent {
	c := geminiContent{Type: kind, MimeType: mimeType}
	if kind == "image" || kind == "document" {
		c.Resolution = resolution
	}
	if strings.HasPrefix(data, "https://") || strings.HasPrefix(data, "gs://") {
		c.URI = data
		return c
	}
	if strings.HasPrefix(data, "data:") {
		if _, b64, ok := strings.Cut(data, ";base64,"); ok {
			data = b64
		}
	}
	c.Data = data
	return c
}

// geminiContentType picks the Interactions part type for a file's MIME type.
func geminiContentType(mimeType string) string {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return "image"
	case strings.HasPrefix(mimeType, "audio/"):
		return "audio"
	case strings.HasPrefix(mimeType, "video/"):
		return "video"
	default:
		return "document"
	}
}

// geminiEvent is one streamed Interactions event. Fields are filled per
// event_type.
type geminiEvent struct {
	EventType string `json:"event_type"`
	Index     int    `json:"index"`
	Step      struct {
		Type string `json:"type"`
	} `json:"step"`
	Delta struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		Data     string `json:"data"`
		MimeType string `json:"mime_type"`
		Content  struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"delta"`
	Interaction struct {
		Status string      `json:"status"`
		Usage  geminiUsage `json:"usage"`
	} `json:"interaction"`
	Status string `json:"status"`
	Error  struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error"`
}

type geminiUsage struct {
	TotalInputTokens   int `json:"total_input_tokens"`
	TotalOutputTokens  int `json:"total_output_tokens"`
	TotalThoughtTokens int `json:"total_thought_tokens"`
	TotalCachedTokens  int `json:"total_cached_tokens"`
	TotalToolUseTokens int `json:"total_tool_use_tokens"`
	TotalTokens        int `json:"total_tokens"`
}

// toUsage maps Interactions usage onto response.Usage. The docs do not say
// whether total_output_tokens already counts thought tokens. When
// total_tokens equals input + output (+ tool use) with thoughts present,
// output already holds them; otherwise thoughts are added to output, so
// CompletionTokens always includes reasoning.
func (u geminiUsage) toUsage() response.Usage {
	completion := u.TotalOutputTokens
	outputHoldsThoughts := u.TotalTokens > 0 &&
		u.TotalTokens == u.TotalInputTokens+u.TotalOutputTokens+u.TotalToolUseTokens
	if !outputHoldsThoughts {
		completion += u.TotalThoughtTokens
	}
	total := u.TotalTokens
	if total == 0 {
		total = u.TotalInputTokens + completion + u.TotalToolUseTokens
	}
	return response.Usage{
		PromptTokens:      u.TotalInputTokens,
		CompletionTokens:  completion,
		TotalTokens:       total,
		CachedInputTokens: u.TotalCachedTokens,
		ReasoningTokens:   u.TotalThoughtTokens,
	}
}

// geminiStreamResult collects a streamed interaction.
type geminiStreamResult struct {
	// imageOutput stops text from an image model reaching the chunk handler.
	imageOutput     bool
	content         strings.Builder
	thoughts        strings.Builder
	image           strings.Builder
	imageMime       string
	usage           response.Usage
	status          string
	stepTypes       map[int]string
	lastThoughtStep int
	rawEvents       []json.RawMessage
}

// handle applies one event. Text from model_output steps is passed to
// chunkHandler; thought summaries and images are not streamed.
func (r *geminiStreamResult) handle(data []byte, chunkHandler func(string) error) (int, error) {
	var ev geminiEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return 0, fmt.Errorf("decode gemini event: %w", err)
	}
	r.rawEvents = append(r.rawEvents, json.RawMessage(data))

	switch ev.EventType {
	case "step.start":
		if r.stepTypes == nil {
			r.stepTypes = map[int]string{}
		}
		r.stepTypes[ev.Index] = ev.Step.Type
		if ev.Step.Type == "thought" {
			r.lastThoughtStep = -1
		}
	case "step.delta":
		stepType := r.stepTypes[ev.Index]
		switch ev.Delta.Type {
		case "thought_summary":
			r.addThought(ev.Index, ev.Delta.Content.Text)
		case "text":
			if stepType == "thought" {
				r.addThought(ev.Index, ev.Delta.Text)
				break
			}
			if ev.Delta.Text == "" {
				break
			}
			r.content.WriteString(ev.Delta.Text)
			if chunkHandler != nil && !r.imageOutput {
				if err := chunkHandler(ev.Delta.Text); err != nil {
					return 0, err
				}
			}
		case "image":
			r.image.WriteString(ev.Delta.Data)
			if ev.Delta.MimeType != "" {
				r.imageMime = ev.Delta.MimeType
			}
		}
	case "interaction.status_update":
		if ev.Status != "" {
			r.status = ev.Status
		}
	case "interaction.completed":
		if ev.Interaction.Status != "" {
			r.status = ev.Interaction.Status
		}
		r.usage = ev.Interaction.Usage.toUsage()
	case "error":
		msg := ev.Error.Message
		if ev.Error.Code != "" {
			msg = ev.Error.Code + ": " + msg
		}
		return http.StatusBadGateway, fmt.Errorf("gemini stream error: %s", msg)
	}
	return 0, nil
}

// addThought appends thought text, separating summaries from different
// thought steps with a blank line.
func (r *geminiStreamResult) addThought(index int, text string) {
	if text == "" {
		return
	}
	if r.lastThoughtStep != index && r.thoughts.Len() > 0 {
		r.thoughts.WriteString("\n\n")
	}
	r.lastThoughtStep = index
	r.thoughts.WriteString(text)
}

// finish turns the collected stream into a completion, or an error when the
// interaction failed or an image model returned no image.
func (r *geminiStreamResult) finish() (response.Completion, int, error) {
	res := response.Completion{
		Content:    r.content.String(),
		Thoughts:   r.thoughts.String(),
		Usage:      r.usage,
		StopReason: response.StopReasonStop,
	}

	switch r.status {
	case "failed", "cancelled":
		return response.Completion{}, http.StatusBadGateway, fmt.Errorf("gemini interaction %s", r.status)
	case "incomplete":
		res.StopReason = response.StopReasonMaxTokens
	}

	if r.imageOutput {
		if r.image.Len() == 0 {
			return response.Completion{}, 0, errors.New("no image data in gemini response")
		}
		res.Content = r.image.String()
		res.MimeType = r.imageMime
		if res.MimeType == "" {
			res.MimeType = sniffBase64MimeType(res.Content)
		}
	}

	return res, 0, nil
}

// sniffBase64MimeType detects an image type from the first bytes of base64
// data, for responses that do not state a MIME type.
func sniffBase64MimeType(b64 string) string {
	head := b64[:min(len(b64), 64)]
	head = head[:len(head)/4*4]
	raw, err := base64.StdEncoding.DecodeString(head)
	if err != nil {
		return ""
	}
	return http.DetectContentType(raw)
}

func (g Google) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	interaction, err := buildGeminiInteraction(req)
	if err != nil {
		return response.Completion{}, 0, err
	}
	body, err := json.Marshal(interaction)
	if err != nil {
		return response.Completion{}, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		googleBaseURL+"/interactions",
		bytes.NewReader(body))
	if err != nil {
		return response.Completion{}, 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("x-goog-api-key", key)
	httpReq.Header.Set("Api-Revision", geminiAPIRevision)

	resp, err := client.Do(httpReq) //nolint:gosec // URL is a known API endpoint
	if err != nil {
		return response.Completion{}, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return response.Completion{}, resp.StatusCode, fmt.Errorf(
			"received non-200 status code (%d): %s",
			resp.StatusCode, string(errBody),
		)
	}

	result := geminiStreamResult{imageOutput: interaction.ResponseFormat["type"] == "image"}
	var failCode int
	err = readSSE(resp.Body, func(e sseEvent) error {
		code, herr := result.handle(e.Data, chunkHandler)
		failCode = code
		return herr
	})
	if err != nil {
		return response.Completion{}, failCode, err
	}

	res, code, err := result.finish()
	if err != nil {
		return response.Completion{}, code, err
	}

	rawResp, err := json.Marshal(result.rawEvents)
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal raw response events: %w", err)
	}

	res.Model = req.Model.GetName()
	res.RawRequest = body
	res.RawResponse = rawResp
	return res, 0, nil
}
