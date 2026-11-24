package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type capturedAnthropicRequest struct {
	body   []byte
	header http.Header
}

// captureAnthropicRequest points the Anthropic provider at a test server that
// records the request and replies with a minimal streamed message.
func captureAnthropicRequest(t *testing.T) *capturedAnthropicRequest {
	t.Helper()

	captured := &capturedAnthropicRequest{}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			captured.body, _ = io.ReadAll(r.Body)
			captured.header = r.Header.Clone()

			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("event: message_start\n" +
				`data: {"type":"message_start","message":{"id":"msg_1","usage":{"input_tokens":1,"output_tokens":1}}}` + "\n\n" +
				"event: content_block_delta\n" +
				`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}` + "\n\n" +
				"event: message_delta\n" +
				`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}` + "\n\n" +
				"event: message_stop\n" +
				`data: {"type":"message_stop"}` + "\n\n"))
		},
	))
	t.Cleanup(server.Close)

	original := anthropicBaseUrl
	anthropicBaseUrl = server.URL
	t.Cleanup(func() { anthropicBaseUrl = original })

	return captured
}

func streamAnthropic(t *testing.T, req request.Completion, log *response.Logging) response.Completion {
	t.Helper()

	res, err := NewAnthropic([]string{"test-key"}).StreamResponse(
		context.Background(),
		http.Client{},
		req,
		func(string) error { return nil },
		log,
	)
	require.NoError(t, err, "StreamResponse returned an unexpected error")
	return res
}

func eventDescriptions(log *response.Logging) []string {
	out := make([]string, 0, len(log.Events))
	for _, e := range log.Events {
		out = append(out, e.Description)
	}
	return out
}

// Models before 4.6 get neither thinking nor sampling parameters, and every
// request uses the 2026-10-21 API version with no beta headers.
func TestAnthropicRequestLegacyModel(t *testing.T) {
	captured := captureAnthropicRequest(t)

	streamAnthropic(t, request.Completion{
		Model:           models.Claude45Haiku{},
		SystemMessage:   "you are a helpful assistant.",
		UserMessage:     "Say hello.",
		Temperature:     0.7,
		TopP:            0.9,
		IncludeThoughts: true,
	}, nil)

	assert.JSONEq(t, `{
		"model": "claude-haiku-4-5",
		"system": "you are a helpful assistant.",
		"messages": [{"role": "user", "content": "Say hello."}],
		"max_tokens": 4096,
		"stream": true
	}`, string(captured.body))
	assert.Equal(t, "2026-10-21", captured.header.Get("Anthropic-Version"))
	assert.Equal(t, "test-key", captured.header.Get("X-Api-Key"))
	assert.Empty(t, captured.header.Get("Anthropic-Beta"))
}

func TestAnthropicRequestEffortThinkingSchemaAndCache(t *testing.T) {
	captured := captureAnthropicRequest(t)

	streamAnthropic(t, request.Completion{
		Model: models.Claude47Opus{
			Effort:          models.ReasoningXHigh,
			MaxOutputTokens: 16000,
			StructuredOutput: map[string]any{
				"type":                 "object",
				"properties":           map[string]any{"name": map[string]any{"type": "string"}},
				"required":             []string{"name"},
				"additionalProperties": false,
			},
		},
		SystemMessage: "you are a helpful assistant.",
		History: []request.Message{
			{Role: "user", Content: "Hi."},
			{Role: "assistant", Content: "Hello."},
		},
		UserMessage:     "Name a city.",
		Temperature:     0.7,
		IncludeThoughts: true,
		CachePrompt:     true,
	}, nil)

	assert.JSONEq(t, `{
		"model": "claude-opus-4-7",
		"system": "you are a helpful assistant.",
		"messages": [
			{"role": "user", "content": "Hi."},
			{"role": "assistant", "content": "Hello."},
			{"role": "user", "content": "Name a city."}
		],
		"max_tokens": 16000,
		"stream": true,
		"thinking": {"type": "adaptive", "display": "summarized"},
		"output_config": {
			"effort": "xhigh",
			"format": {
				"type": "json_schema",
				"schema": {
					"type": "object",
					"properties": {"name": {"type": "string"}},
					"required": ["name"],
					"additionalProperties": false
				}
			}
		},
		"cache_control": {"type": "ephemeral"}
	}`, string(captured.body))
	assert.Empty(t, captured.header.Get("Anthropic-Beta"))
}

func TestAnthropicRequestDropsOptionsTheModelRejects(t *testing.T) {
	cases := []struct {
		name         string
		model        models.Model
		wantThinking any
		wantOutput   any
		wantNotes    int
	}{
		{
			name:       "opus 5.5 cannot disable thinking",
			model:      models.Claude55Opus{Effort: models.ReasoningLow, Thinking: models.AnthropicThinkingDisabled},
			wantOutput: map[string]any{"effort": "low"},
			wantNotes:  1,
		},
		{
			name:       "opus 5 cannot disable thinking at max",
			model:      models.Claude5Opus{Effort: models.ReasoningMax, Thinking: models.AnthropicThinkingDisabled},
			wantOutput: map[string]any{"effort": "max"},
			wantNotes:  1,
		},
		{
			name:         "opus 5 can disable thinking at high",
			model:        models.Claude5Opus{Effort: models.ReasoningHigh, Thinking: models.AnthropicThinkingDisabled},
			wantThinking: map[string]any{"type": "disabled"},
			wantOutput:   map[string]any{"effort": "high"},
		},
		{
			name:      "opus 4.6 has no xhigh and ignores extended context",
			model:     models.Claude46Opus{Effort: models.ReasoningXHigh, ExtendedContext: true}, //nolint:staticcheck // checks the deprecated field is a no-op
			wantNotes: 1,
		},
		{
			name:       "opus 4.5 takes effort without thinking",
			model:      models.Claude45Opus{Effort: models.ReasoningMedium},
			wantOutput: map[string]any{"effort": "medium"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			captured := captureAnthropicRequest(t)
			log := &response.Logging{}

			streamAnthropic(t, request.Completion{Model: tc.model, UserMessage: "Say hello."}, log)

			var body map[string]any
			require.NoError(t, json.Unmarshal(captured.body, &body))
			assert.Equal(t, tc.wantThinking, body["thinking"])
			assert.Equal(t, tc.wantOutput, body["output_config"])
			assert.Empty(t, captured.header.Get("Anthropic-Beta"))

			var notes int
			for _, d := range eventDescriptions(log) {
				if strings.Contains(d, "dropped") {
					notes++
				}
			}
			assert.Equal(t, tc.wantNotes, notes)
		})
	}
}

func TestAnthropicRequestMedia(t *testing.T) {
	captured := captureAnthropicRequest(t)

	streamAnthropic(t, request.Completion{
		Model: models.Claude5Sonnet{
			Images: []models.AnthropicImage{
				{MediaType: models.AnthropicImagePng, Data: "png-1"},
				{MediaType: models.AnthropicImagePng, Data: "png-2"},
			},
			ImageFile: map[models.AnthropicImageType]string{
				models.AnthropicImageType("image/png#3"): "png-3",
				models.AnthropicImageJpeg:                "jpeg-1",
			},
			PdfFiles: []models.AnthropicPdf{"pdf-1"},
		},
		UserMessage: "Describe these.",
	}, nil)

	assert.JSONEq(t, `{
		"model": "claude-sonnet-5",
		"messages": [{"role": "user", "content": [
			{"type": "image", "source": {"type": "base64", "media_type": "image/png", "data": "png-1"}},
			{"type": "image", "source": {"type": "base64", "media_type": "image/png", "data": "png-2"}},
			{"type": "image", "source": {"type": "base64", "media_type": "image/jpeg", "data": "jpeg-1"}},
			{"type": "image", "source": {"type": "base64", "media_type": "image/png", "data": "png-3"}},
			{"type": "document", "source": {"type": "base64", "media_type": "application/pdf", "data": "pdf-1"}},
			{"type": "text", "text": "Describe these."}
		]}],
		"max_tokens": 4096,
		"stream": true
	}`, string(captured.body))
}

func TestAnthropicStreamThinkingCacheAndRefusal(t *testing.T) {
	body := "event: message_start\n" +
		`data: {"type":"message_start","message":{"id":"msg_1","usage":{"input_tokens":20,"cache_creation_input_tokens":100,"cache_read_input_tokens":300,"output_tokens":1}}}` + "\n\n" +
		"event: ping\n" +
		`data: {"type":"ping"}` + "\n\n" +
		"event: content_block_start\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"First "}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"thought."}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig"}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"I can't"}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":2,"delta":{"type":"thinking_delta","thinking":"Second thought."}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":3,"delta":{"type":"text_delta","text":" help."}}` + "\n\n" +
		"event: message_delta\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"refusal","stop_sequence":null},"usage":{"output_tokens":42,"output_tokens_details":{"thinking_tokens":30}}}` + "\n\n" +
		"event: message_stop\n" +
		`data: {"type":"message_stop"}` + "\n\n"

	server := sseServer(t, body)
	original := anthropicBaseUrl
	anthropicBaseUrl = server.URL
	t.Cleanup(func() { anthropicBaseUrl = original })

	res, streamed := streamAndCollect(t, NewAnthropic([]string{"test-key"}), models.Claude5Sonnet{})

	assert.Equal(t, "I can't help.", res.Content)
	assert.Equal(t, "I can't help.", streamed, "thinking must not reach the chunk handler")
	assert.Equal(t, "First thought.\n\nSecond thought.", res.Thoughts)
	assert.Equal(t, response.StopReasonRefusal, res.StopReason)
	assert.Equal(t, response.Usage{
		PromptTokens:      420,
		CompletionTokens:  42,
		TotalTokens:       462,
		CachedInputTokens: 300,
		CacheWriteTokens:  100,
		ReasoningTokens:   30,
	}, res.Usage)
}

func TestAnthropicStopReasons(t *testing.T) {
	cases := map[string]response.StopReason{
		"end_turn":                      response.StopReasonStop,
		"stop_sequence":                 response.StopReasonStop,
		"pause_turn":                    response.StopReasonStop,
		"max_tokens":                    response.StopReasonMaxTokens,
		"model_context_window_exceeded": response.StopReasonMaxTokens,
		"refusal":                       response.StopReasonRefusal,
		"":                              "",
	}
	for in, want := range cases {
		assert.Equal(t, want, anthropicStopReason(in), in)
	}
}

func TestAnthropicStreamErrorEvent(t *testing.T) {
	body := "event: message_start\n" +
		`data: {"type":"message_start","message":{"usage":{"input_tokens":5}}}` + "\n\n" +
		"event: error\n" +
		`data: {"type":"error","error":{"type":"invalid_request_error","message":"bad"}}` + "\n\n"

	server := sseServer(t, body)
	original := anthropicBaseUrl
	anthropicBaseUrl = server.URL
	t.Cleanup(func() { anthropicBaseUrl = original })

	_, _, err := NewAnthropic([]string{"test-key"}).doRequest(
		context.Background(),
		request.Completion{Model: models.Claude45Haiku{}, UserMessage: "hi"},
		http.Client{},
		nil,
		"test-key",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_request_error: bad")
}

func TestAnthropicErrorStatusIncludesBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"temperature is not supported"}}`))
	}))
	t.Cleanup(server.Close)
	original := anthropicBaseUrl
	anthropicBaseUrl = server.URL
	t.Cleanup(func() { anthropicBaseUrl = original })

	_, code, err := NewAnthropic([]string{"test-key"}).doRequest(
		context.Background(),
		request.Completion{Model: models.Claude45Haiku{}, UserMessage: "hi"},
		http.Client{},
		nil,
		"test-key",
	)
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, err.Error(), "temperature is not supported")
}

func TestAnthropicRejectsNonAnthropicModel(t *testing.T) {
	_, err := NewAnthropic([]string{"test-key"}).StreamResponse(
		context.Background(),
		http.Client{},
		request.Completion{Model: models.GPT41{}, UserMessage: "hi"},
		func(string) error { return nil },
		nil,
	)
	require.Error(t, err)
}
