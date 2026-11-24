package providers

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

var anthropicBaseUrl = "https://api.anthropic.com/v1"

// anthropicVersion is the Messages API version heimdall speaks. From this
// version on, temperature, top_p and top_k are rejected on every model.
const anthropicVersion = "2026-10-21"

// anthropicDefaultMaxTokens is max_tokens when the model sets no
// MaxOutputTokens.
const anthropicDefaultMaxTokens = 4096

type Anthropic struct {
	apiKeys []string
}

// NewAnthropic creates a new Anthropic LLM provider with the given API keys.
func NewAnthropic(apiKeys []string) Anthropic {
	return Anthropic{
		apiKeys: apiKeys,
	}
}

type (
	mediaSource struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
	}
	anthropicMediaPayload struct {
		Type   string      `json:"type"`
		Source mediaSource `json:"source"`
	}
	anthropicTextPayload struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
)

type anthropicMsg struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type anthropicThinkingConfig struct {
	Type    string `json:"type"`
	Display string `json:"display,omitempty"`
}

type anthropicOutputConfig struct {
	Effort string         `json:"effort,omitempty"`
	Format map[string]any `json:"format,omitempty"`
}

type anthropicCacheControl struct {
	Type string `json:"type"`
}

type anthropicRequest struct {
	Model        string                   `json:"model"`
	System       string                   `json:"system,omitempty"`
	Messages     []anthropicMsg           `json:"messages"`
	MaxTokens    int                      `json:"max_tokens"`
	Stream       bool                     `json:"stream"`
	Thinking     *anthropicThinkingConfig `json:"thinking,omitempty"`
	OutputConfig *anthropicOutputConfig   `json:"output_config,omitempty"`
	CacheControl *anthropicCacheControl   `json:"cache_control,omitempty"`
}

// buildAnthropicRequest turns a completion request into a Messages API body.
// The returned notes describe options that were dropped because the model
// does not accept them.
func buildAnthropicRequest(req request.Completion) (anthropicRequest, []string, error) {
	model, ok := req.Model.(models.AnthropicModel)
	if !ok {
		return anthropicRequest{}, nil, fmt.Errorf(
			"model %s is not an anthropic model", req.Model.GetName(),
		)
	}
	params := model.GetAnthropicParams()

	var notes []string

	messages := make([]anthropicMsg, 0, len(req.History)+1)
	for _, his := range req.History {
		messages = append(messages, anthropicMsg{Role: his.Role, Content: his.Content})
	}
	messages = append(messages, anthropicUserMessage(req.UserMessage, params))

	apiReq := anthropicRequest{
		Model:     model.GetName(),
		System:    req.SystemMessage,
		Messages:  messages,
		MaxTokens: anthropicDefaultMaxTokens,
		Stream:    true,
	}
	if params.MaxOutputTokens > 0 {
		apiReq.MaxTokens = params.MaxOutputTokens
	}

	effort := params.Effort
	if effort != "" {
		rm, ok := model.(models.ReasoningModel)
		if !ok || !models.AcceptsReasoningEffort(rm, effort) {
			notes = append(notes, fmt.Sprintf(
				"effort %q dropped: %s does not accept it", effort, model.GetName(),
			))
			effort = ""
		}
	}

	if tm, ok := model.(models.AnthropicThinkingModel); ok {
		thinking := params.Thinking
		if thinking == models.AnthropicThinkingDisabled && !tm.CanDisableThinking(effort) {
			notes = append(notes, fmt.Sprintf(
				"thinking disabled dropped: %s cannot turn thinking off at this effort",
				model.GetName(),
			))
			thinking = ""
		}
		if thinking == "" && req.IncludeThoughts {
			thinking = models.AnthropicThinkingAdaptive
		}
		if thinking != "" {
			apiReq.Thinking = &anthropicThinkingConfig{Type: string(thinking)}
			if thinking != models.AnthropicThinkingDisabled && req.IncludeThoughts {
				apiReq.Thinking.Display = "summarized"
			}
		}
	}

	if effort != "" || len(params.StructuredOutput) > 0 {
		apiReq.OutputConfig = &anthropicOutputConfig{Effort: string(effort)}
		if len(params.StructuredOutput) > 0 {
			apiReq.OutputConfig.Format = map[string]any{
				"type":   "json_schema",
				"schema": params.StructuredOutput,
			}
		}
	}

	if req.CachePrompt {
		apiReq.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
	}

	return apiReq, notes, nil
}

// anthropicUserMessage builds the final user turn: images first, then PDFs,
// then the text.
func anthropicUserMessage(userMsg string, params models.AnthropicParams) anthropicMsg {
	if len(params.Images) == 0 && len(params.ImageFile) == 0 && len(params.PdfFiles) == 0 {
		return anthropicMsg{Role: "user", Content: userMsg}
	}

	content := []any{}
	addImage := func(mediaType, data string) {
		if idx := strings.Index(mediaType, "#"); idx > 0 {
			mediaType = mediaType[:idx]
		}
		content = append(content, anthropicMediaPayload{
			Type: "image",
			Source: mediaSource{
				Type:      "base64",
				MediaType: mediaType,
				Data:      data,
			},
		})
	}

	for _, img := range params.Images {
		addImage(string(img.MediaType), img.Data)
	}
	keys := make([]models.AnthropicImageType, 0, len(params.ImageFile))
	for k := range params.ImageFile {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		addImage(string(k), params.ImageFile[k])
	}

	for _, pdf := range params.PdfFiles {
		content = append(content, anthropicMediaPayload{
			Type: "document",
			Source: mediaSource{
				Type:      "base64",
				MediaType: "application/pdf",
				Data:      string(pdf),
			},
		})
	}

	content = append(content, anthropicTextPayload{Type: "text", Text: userMsg})

	return anthropicMsg{Role: "user", Content: content}
}

// logAnthropicNotes builds the request once up front so that dropped options
// are recorded on the request log and invalid models fail before any call.
func logAnthropicNotes(req request.Completion, reqLog *response.Logging) error {
	_, notes, err := buildAnthropicRequest(req)
	if err != nil {
		return err
	}
	for _, note := range notes {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: note,
		})
	}
	return nil
}

// CompleteResponse implements LLMProvider.
func (a Anthropic) CompleteResponse(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	requestLog *response.Logging,
) (response.Completion, error) {
	reqLog := &response.Logging{}
	if requestLog == nil {
		if req.Tags == nil {
			req.Tags = make(map[string]string)
		}
		req.Tags["request_type"] = "completion"

		reqLog = &response.Logging{
			Events: []response.Event{
				{
					Timestamp:   time.Now(),
					Description: "start of call to CompleteResponse",
				},
			},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	}
	if requestLog != nil {
		reqLog = requestLog
	}

	if err := logAnthropicNotes(req, reqLog); err != nil {
		return response.Completion{}, err
	}

	for i, key := range a.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})

		res, _, err := a.doRequest(ctx, req, client, nil, key)
		if err == nil {
			return res, nil
		}

		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"request could not be completed, err: %v",
				err,
			),
		})
	}

	return a.tryWithBackup(ctx, req, client, nil, reqLog)
}

type anthropicUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	OutputTokensDetails      struct {
		ThinkingTokens int `json:"thinking_tokens"`
	} `json:"output_tokens_details"`
}

// merge takes every non-zero count from u. message_start and message_delta
// each carry part of the usage, and message_delta counts are cumulative.
func (a *anthropicUsage) merge(u anthropicUsage) {
	if u.InputTokens > 0 {
		a.InputTokens = u.InputTokens
	}
	if u.OutputTokens > 0 {
		a.OutputTokens = u.OutputTokens
	}
	if u.CacheCreationInputTokens > 0 {
		a.CacheCreationInputTokens = u.CacheCreationInputTokens
	}
	if u.CacheReadInputTokens > 0 {
		a.CacheReadInputTokens = u.CacheReadInputTokens
	}
	if u.OutputTokensDetails.ThinkingTokens > 0 {
		a.OutputTokensDetails.ThinkingTokens = u.OutputTokensDetails.ThinkingTokens
	}
}

func (a *anthropicUsage) toUsage() response.Usage {
	prompt := a.InputTokens + a.CacheCreationInputTokens + a.CacheReadInputTokens
	return response.Usage{
		PromptTokens:      prompt,
		CompletionTokens:  a.OutputTokens,
		TotalTokens:       prompt + a.OutputTokens,
		CachedInputTokens: a.CacheReadInputTokens,
		CacheWriteTokens:  a.CacheCreationInputTokens,
		ReasoningTokens:   a.OutputTokensDetails.ThinkingTokens,
	}
}

type anthropicStreamEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index"`
	Delta struct {
		Type       string `json:"type"`
		Text       string `json:"text"`
		Thinking   string `json:"thinking"`
		StopReason string `json:"stop_reason"`
	} `json:"delta"`
	Message struct {
		Usage anthropicUsage `json:"usage"`
	} `json:"message"`
	Usage anthropicUsage `json:"usage"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func anthropicStopReason(reason string) response.StopReason {
	switch reason {
	case "":
		return ""
	case "max_tokens", "model_context_window_exceeded":
		return response.StopReasonMaxTokens
	case "refusal":
		return response.StopReasonRefusal
	default:
		return response.StopReasonStop
	}
}

// doRequest implements LLMProvider.
func (a Anthropic) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	apiReq, _, err := buildAnthropicRequest(req)
	if err != nil {
		return response.Completion{}, 0, err
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return response.Completion{}, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/messages", anthropicBaseUrl),
		bytes.NewReader(body))
	if err != nil {
		return response.Completion{}, 0, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Key", key)
	httpReq.Header.Set("Anthropic-Version", anthropicVersion)

	resp, err := client.Do(httpReq) //nolint:gosec // URL is a known API endpoint
	if err != nil {
		return response.Completion{}, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return response.Completion{}, resp.StatusCode, fmt.Errorf(
			"anthropic returned status %d: %s",
			resp.StatusCode,
			strings.TrimSpace(string(msg)),
		)
	}

	var (
		content    strings.Builder
		thoughts   strings.Builder
		rawEvents  []json.RawMessage
		usage      anthropicUsage
		stopReason response.StopReason
		// thinkingBlock is the index of the last thinking block written, so
		// separate blocks are joined with a blank line.
		thinkingBlock = -1
	)

	err = readSSE(resp.Body, func(e sseEvent) error {
		var event anthropicStreamEvent
		if err := json.Unmarshal(e.Data, &event); err != nil {
			return fmt.Errorf("decode anthropic event: %w", err)
		}
		rawEvents = append(rawEvents, json.RawMessage(e.Data))

		switch event.Type {
		case "message_start":
			usage.merge(event.Message.Usage)
		case "content_block_delta":
			switch event.Delta.Type {
			case "text_delta":
				content.WriteString(event.Delta.Text)
				if chunkHandler != nil {
					if err := chunkHandler(event.Delta.Text); err != nil {
						return err
					}
				}
			case "thinking_delta":
				if thinkingBlock >= 0 && thinkingBlock != event.Index {
					thoughts.WriteString("\n\n")
				}
				thinkingBlock = event.Index
				thoughts.WriteString(event.Delta.Thinking)
			}
		case "message_delta":
			usage.merge(event.Usage)
			if r := anthropicStopReason(event.Delta.StopReason); r != "" {
				stopReason = r
			}
		case "error":
			return fmt.Errorf(
				"anthropic stream error %s: %s",
				event.Error.Type,
				event.Error.Message,
			)
		}
		return nil
	})
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("read stream: %w", err)
	}

	rawResp, err := json.Marshal(rawEvents)
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal raw response events: %w", err)
	}

	return response.Completion{
		Content:     content.String(),
		Thoughts:    thoughts.String(),
		Model:       req.Model.GetName(),
		Usage:       usage.toUsage(),
		StopReason:  stopReason,
		RawRequest:  body,
		RawResponse: rawResp,
	}, 0, nil
}

func (a Anthropic) Name() string {
	return models.AnthropicProvider
}

// StreamResponse implements LLMProvider.
func (a Anthropic) StreamResponse(
	ctx context.Context,
	client http.Client,
	req request.Completion,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	reqLog := &response.Logging{}
	if requestLog == nil {
		if req.Tags == nil {
			req.Tags = make(map[string]string)
		}
		req.Tags["request_type"] = "streaming"

		reqLog = &response.Logging{
			Events: []response.Event{
				{
					Timestamp:   time.Now(),
					Description: "start of call to StreamResponse",
				},
			},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	}
	if requestLog != nil {
		reqLog = requestLog
	}

	if err := logAnthropicNotes(req, reqLog); err != nil {
		return response.Completion{}, err
	}

	for i, key := range a.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})
		res, _, err := a.doRequest(ctx, req, client, chunkHandler, key)
		if err == nil {
			return res, nil
		}

		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"request could not be completed, err: %v",
				err,
			),
		})
	}

	return a.tryWithBackup(ctx, req, client, chunkHandler, reqLog)
}

// tryWithBackup implements LLMProvider.
func (a Anthropic) tryWithBackup(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	key := a.apiKeys[0]

	maxRetries := 5
	initialBackoff := 100 * time.Millisecond
	maxBackoff := 10 * time.Second

	var lastErr error
	for attempt := range maxRetries {
		requestLog.Events = append(requestLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with expoential backoff. attempt: %v",
				attempt,
			),
		})

		select {
		case <-ctx.Done():
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"context was called with error: %v",
					ctx.Err(),
				),
			})
			return response.Completion{}, ctx.Err()
		default:
			res, resCode, err := a.doRequest(
				ctx,
				req,
				client,
				chunkHandler,
				key,
			)
			if err == nil {
				return res, nil
			}
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"request could not be completed, err: %v",
					err,
				),
			})

			if !isRetryableError(resCode) {
				requestLog.Events = append(requestLog.Events, response.Event{
					Timestamp: time.Now(),
					Description: fmt.Sprintf(
						"request was not retryable due to err: %v",
						err,
					),
				})
				return response.Completion{}, err
			}

			lastErr = err

			backoff := min(initialBackoff*time.Duration(
				1<<attempt,
			), maxBackoff)

			var randomBytes [8]byte
			var jitter time.Duration
			if _, err := rand.Read(randomBytes[:]); err != nil {
				jitter = backoff
			} else {
				randFloat := float64(binary.LittleEndian.Uint64(randomBytes[:])) / (1 << 64)
				jitter = time.Duration(float64(backoff) * (0.8 + 0.4*randFloat))
			}

			timer := time.NewTimer(jitter)
			select {
			case <-ctx.Done():
				timer.Stop()
				return response.Completion{}, ctx.Err()
			case <-timer.C:
				continue
			}
		}
	}

	return response.Completion{}, fmt.Errorf(
		"max retries exceeded: %w",
		lastErr,
	)
}

var _ LLMProvider = new(Anthropic)
