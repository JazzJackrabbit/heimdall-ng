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
	"strings"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

// perplexityBaseUrl is the Perplexity API root. Requests go to the Agent API
// at {base}/v1/agent, which replaced Sonar Chat Completions.
var perplexityBaseUrl = "https://api.perplexity.ai"

type Perplexity struct {
	apiKeys []string
}

func NewPerplexity(apiKeys []string) Perplexity {
	return Perplexity{
		apiKeys,
	}
}

// CompleteResponse implements LLMProvider.
func (p Perplexity) CompleteResponse(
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

	for i, key := range p.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})
		res, _, err := p.doRequest(ctx, req, client, nil, key)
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

	return p.tryWithBackup(ctx, req, client, nil, reqLog)
}

type perplexityTool struct {
	Type string `json:"type"`
}

type perplexityInputMessage struct {
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content string `json:"content"`
}

// perplexityAgentRequest is the body of POST /v1/agent. A request names
// either a model or an effort preset.
type perplexityAgentRequest struct {
	Model           string           `json:"model,omitempty"`
	Effort          string           `json:"effort,omitempty"`
	Input           any              `json:"input"`
	Instructions    string           `json:"instructions,omitempty"`
	Tools           []perplexityTool `json:"tools,omitempty"`
	MaxOutputTokens int              `json:"max_output_tokens,omitempty"`
	ResponseFormat  map[string]any   `json:"response_format,omitempty"`
	Stream          bool             `json:"stream"`
}

// perplexityTarget is how a Sonar model type is addressed on the Agent API.
// Perplexity's Sonar migration guide maps sonar to the perplexity/sonar model
// with the web_search tool, sonar-pro to the "fast" preset and
// sonar-reasoning-pro to the "low" preset. Presets search the web by default.
type perplexityTarget struct {
	model  string
	effort string
	tools  []perplexityTool
}

func perplexityParams(m models.Model) (perplexityTarget, map[string]any, int, error) {
	switch m := m.(type) {
	case models.Sonar:
		return perplexityTarget{
			model: "perplexity/sonar",
			tools: []perplexityTool{{Type: "web_search"}},
		}, m.StructuredOutput, m.MaxOutputTokens, nil
	case models.SonarPro:
		return perplexityTarget{effort: "fast"}, m.StructuredOutput, m.MaxOutputTokens, nil
	case models.SonarReasoningPro:
		return perplexityTarget{effort: "low"}, m.StructuredOutput, m.MaxOutputTokens, nil
	case models.SonarReasoning: //nolint:staticcheck // backward compatibility
		return perplexityTarget{effort: "low"}, m.StructuredOutput, m.MaxOutputTokens, nil
	}
	return perplexityTarget{}, nil, 0, fmt.Errorf(
		"model %s is not a perplexity model",
		m.GetName(),
	)
}

// perplexityResponseFormat builds response_format from StructuredOutput. It
// takes either the schema itself or a {"name", "schema"} wrapper.
func perplexityResponseFormat(structured map[string]any) map[string]any {
	if len(structured) == 0 {
		return nil
	}
	name := "output"
	schema := structured
	if inner, ok := structured["schema"].(map[string]any); ok {
		schema = inner
		if n, ok := structured["name"].(string); ok && n != "" {
			name = n
		}
	}
	return map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   name,
			"schema": schema,
			"strict": true,
		},
	}
}

func preparePerplexityRequest(req request.Completion) (perplexityAgentRequest, error) {
	target, structured, maxTokens, err := perplexityParams(req.Model)
	if err != nil {
		return perplexityAgentRequest{}, err
	}

	var input any = req.UserMessage
	if len(req.History) > 0 {
		messages := make([]perplexityInputMessage, 0, len(req.History)+1)
		for _, his := range req.History {
			messages = append(messages, perplexityInputMessage{
				Type:    "message",
				Role:    his.Role,
				Content: his.Content,
			})
		}
		messages = append(messages, perplexityInputMessage{
			Type:    "message",
			Role:    "user",
			Content: req.UserMessage,
		})
		input = messages
	}

	return perplexityAgentRequest{
		Model:           target.model,
		Effort:          target.effort,
		Input:           input,
		Instructions:    req.SystemMessage,
		Tools:           target.tools,
		MaxOutputTokens: maxTokens,
		ResponseFormat:  perplexityResponseFormat(structured),
		Stream:          true,
	}, nil
}

type perplexityAnnotation struct {
	Type  string `json:"type"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

type perplexitySearchResult struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type perplexityOutputItem struct {
	Type    string `json:"type"`
	Content []struct {
		Type        string                 `json:"type"`
		Annotations []perplexityAnnotation `json:"annotations"`
	} `json:"content"`
	Results []perplexitySearchResult `json:"results"`
}

type perplexityUsage struct {
	InputTokens        int `json:"input_tokens"`
	OutputTokens       int `json:"output_tokens"`
	TotalTokens        int `json:"total_tokens"`
	InputTokensDetails struct {
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"input_tokens_details"`
	OutputTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"output_tokens_details"`
	Cost struct {
		TotalCost float64 `json:"total_cost"`
	} `json:"cost"`
}

type perplexityError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

// perplexityEvent is one Agent API stream event, discriminated by type.
type perplexityEvent struct {
	Type     string               `json:"type"`
	Delta    string               `json:"delta"`
	Item     perplexityOutputItem `json:"item"`
	Message  string               `json:"message"`
	Error    *perplexityError     `json:"error"`
	Response *struct {
		Status string                 `json:"status"`
		Output []perplexityOutputItem `json:"output"`
		Usage  *perplexityUsage       `json:"usage"`
		Error  *perplexityError       `json:"error"`
	} `json:"response"`
}

// citationSet collects citations in arrival order, once per URL.
type citationSet struct {
	seen  map[string]bool
	items []response.Citation
}

func (c *citationSet) add(url, title string) {
	if url == "" || c.seen[url] {
		return
	}
	if c.seen == nil {
		c.seen = map[string]bool{}
	}
	c.seen[url] = true
	c.items = append(c.items, response.Citation{URL: url, Title: title})
}

func (c *citationSet) addItem(item perplexityOutputItem) {
	switch item.Type {
	case "message":
		for _, part := range item.Content {
			for _, a := range part.Annotations {
				if a.Type == "url_citation" {
					c.add(a.URL, a.Title)
				}
			}
		}
	case "search_results":
		for _, r := range item.Results {
			c.add(r.URL, r.Title)
		}
	}
}

func perplexityErrorText(e *perplexityError, fallback string) string {
	if e == nil || e.Message == "" {
		if fallback != "" {
			return fallback
		}
		return "unknown error"
	}
	if e.Code != "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Code)
	}
	return e.Message
}

// doRequest implements LLMProvider.
func (p Perplexity) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	apiReq, err := preparePerplexityRequest(req)
	if err != nil {
		return response.Completion{}, http.StatusBadRequest, err
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return response.Completion{}, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		perplexityBaseUrl+"/v1/agent",
		bytes.NewReader(body))
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf(
			"create request: %w",
			err,
		)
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
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr == nil {
			return response.Completion{}, resp.StatusCode, fmt.Errorf(
				"perplexity returned status %d: %s",
				resp.StatusCode,
				string(bodyBytes),
			)
		}
		return response.Completion{}, resp.StatusCode, fmt.Errorf(
			"perplexity returned status %d",
			resp.StatusCode,
		)
	}

	var fullContent strings.Builder
	var usage response.Usage
	var citations citationSet
	var rawEvents []json.RawMessage
	stopReason := response.StopReason("")

	err = readSSE(resp.Body, func(e sseEvent) error {
		var event perplexityEvent
		if err := json.Unmarshal(e.Data, &event); err != nil {
			return fmt.Errorf("unmarshal event: %w", err)
		}
		rawEvents = append(rawEvents, json.RawMessage(e.Data))

		switch event.Type {
		case "response.output_text.delta":
			if event.Delta == "" {
				return nil
			}
			fullContent.WriteString(event.Delta)
			if chunkHandler != nil {
				return chunkHandler(event.Delta)
			}
		case "response.output_item.done":
			citations.addItem(event.Item)
		case "response.failed", "error":
			text := perplexityErrorText(event.Error, event.Message)
			if event.Error == nil && event.Response != nil {
				text = perplexityErrorText(event.Response.Error, event.Message)
			}
			return errPerplexityStream{text}
		}

		if event.Response == nil {
			return nil
		}
		for _, item := range event.Response.Output {
			citations.addItem(item)
		}
		switch event.Response.Status {
		case "completed":
			stopReason = response.StopReasonStop
		case "incomplete":
			stopReason = response.StopReasonMaxTokens
		case "failed", "cancelled":
			return errPerplexityStream{perplexityErrorText(event.Response.Error, event.Response.Status)}
		}
		if u := event.Response.Usage; u != nil && u.TotalTokens > 0 {
			usage = response.Usage{
				PromptTokens:      u.InputTokens,
				CompletionTokens:  u.OutputTokens,
				TotalTokens:       u.TotalTokens,
				CachedInputTokens: u.InputTokensDetails.CacheReadInputTokens,
				CacheWriteTokens:  u.InputTokensDetails.CacheCreationInputTokens,
				ReasoningTokens:   u.OutputTokensDetails.ReasoningTokens,
				CostUSD:           u.Cost.TotalCost,
			}
		}
		return nil
	})
	if err != nil {
		var streamErr errPerplexityStream
		if errors.As(err, &streamErr) {
			// Failures reported after the 200 are treated as server errors
			// and retried.
			return response.Completion{}, http.StatusBadGateway, err
		}
		return response.Completion{}, 0, err
	}

	rawResp, err := json.Marshal(rawEvents)
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal raw response events: %w", err)
	}

	return response.Completion{
		Content:     fullContent.String(),
		Model:       req.Model.GetName(),
		Usage:       usage,
		StopReason:  stopReason,
		Citations:   citations.items,
		RawRequest:  body,
		RawResponse: rawResp,
	}, 0, nil
}

// errPerplexityStream is a failure Perplexity reported inside the stream.
type errPerplexityStream struct {
	message string
}

func (e errPerplexityStream) Error() string {
	return "perplexity stream error: " + e.message
}

func (p Perplexity) Name() string {
	return models.PerplexityProvider
}

// StreamResponse implements LLMProvider.
func (p Perplexity) StreamResponse(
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

	for i, key := range p.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})
		res, _, err := p.doRequest(ctx, req, client, chunkHandler, key)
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

	return p.tryWithBackup(ctx, req, client, chunkHandler, reqLog)
}

// tryWithBackup implements LLMProvider.
func (p Perplexity) tryWithBackup(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	key := p.apiKeys[0]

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
			res, resCode, err := p.doRequest(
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

var _ LLMProvider = new(Perplexity)
