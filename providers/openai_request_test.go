package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captured is one request a test server received.
type captured struct {
	Path   string
	Header http.Header
	Body   map[string]any
}

// captureResponsesRequest serves the given SSE fixture from testdata and
// records the request. setBase points the provider under test at the server
// and returns a restore function.
func captureResponsesRequest(t *testing.T, fixture string, setBase func(string) func()) *captured {
	t.Helper()

	stream, err := os.ReadFile("testdata/" + fixture)
	require.NoError(t, err)

	got := &captured{}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			got.Path = r.URL.Path
			got.Header = r.Header.Clone()
			if raw, err := io.ReadAll(r.Body); err == nil {
				_ = json.Unmarshal(raw, &got.Body)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(stream)
		},
	))
	t.Cleanup(server.Close)
	t.Cleanup(setBase(server.URL))

	return got
}

func setOpenAIBase(url string) func() {
	original := openAIBaseURL
	openAIBaseURL = url
	return func() { openAIBaseURL = original }
}

func streamOpenAI(t *testing.T, req request.Completion) {
	t.Helper()
	_, err := NewOpenAI([]string{"test-key"}).StreamResponse(
		context.Background(), http.Client{}, req,
		func(string) error { return nil }, nil,
	)
	require.NoError(t, err)
}

// jsonOf round-trips v through JSON so it compares equal to a decoded body.
func jsonOf(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	var out any
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func TestOpenAIReasoningModelRequest(t *testing.T) {
	got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)

	schema := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"city": map[string]any{"type": "string"}},
		"required":             []string{"city"},
		"additionalProperties": false,
	}
	streamOpenAI(t, request.Completion{
		Model: models.GPT6Sol{
			ReasoningEffort:  models.ReasoningHigh,
			Verbosity:        models.VerbosityLow,
			MaxOutputTokens:  2048,
			StructuredOutput: map[string]any{"name": "city answer", "schema": schema, "strict": true},
		},
		SystemMessage:   "Answer in JSON.",
		UserMessage:     "Capital of France?",
		Temperature:     0.4,
		TopP:            0.9,
		IncludeThoughts: true,
	})

	assert.Equal(t, "/responses", got.Path)
	assert.Equal(t, "Bearer test-key", got.Header.Get("Authorization"))
	assert.Equal(t, jsonOf(t, map[string]any{
		"model":        "gpt-6-sol",
		"instructions": "Answer in JSON.",
		"input": []any{
			map[string]any{"type": "message", "role": "user", "content": []any{
				map[string]any{"type": "input_text", "text": "Capital of France?"},
			}},
		},
		"stream":            true,
		"store":             false,
		"max_output_tokens": 2048,
		"reasoning":         map[string]any{"effort": "high", "summary": "auto"},
		"text": map[string]any{
			"format": map[string]any{
				"type":   "json_schema",
				"name":   "city_answer",
				"schema": schema,
				"strict": true,
			},
			"verbosity": "low",
		},
	}), jsonOf(t, got.Body))
}

func TestOpenAISamplingParamsPerModel(t *testing.T) {
	cases := []struct {
		name     string
		model    models.Model
		sampling bool
	}{
		{"gpt-4.1 always samples", models.GPT41{}, true},
		{"chat-latest samples", models.GPT51Chat{}, true},
		{"gpt-5.4 defaults to effort none", models.GPT54{}, true},
		{"gpt-5.6 at default effort medium", models.GPT56Sol{}, false},
		{"gpt-6-sol at effort none", models.GPT6Sol{ReasoningEffort: models.ReasoningNone}, true},
		{"gpt-6-sol at effort low", models.GPT6Sol{ReasoningEffort: models.ReasoningLow}, false},
		{"gpt-6-astra never samples", models.GPT6Astra{}, false},
		{"gpt-5 never samples", models.GPT5{}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)
			streamOpenAI(t, request.Completion{
				Model:       tc.model,
				UserMessage: "Say hello.",
				Temperature: 0.3,
				TopP:        0.8,
			})

			if tc.sampling {
				assert.InDelta(t, 0.3, got.Body["temperature"], 1e-6)
				assert.InDelta(t, 0.8, got.Body["top_p"], 1e-6)
			} else {
				assert.NotContains(t, got.Body, "temperature")
				assert.NotContains(t, got.Body, "top_p")
			}
		})
	}
}

func TestOpenAINonReasoningModelSendsNoReasoning(t *testing.T) {
	got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)
	streamOpenAI(t, request.Completion{
		Model:           models.GPT41{StructuredOutput: map[string]any{"type": "object"}},
		UserMessage:     "Say hello.",
		Temperature:     0.7,
		IncludeThoughts: true,
	})

	assert.NotContains(t, got.Body, "reasoning")
	assert.NotContains(t, got.Body, "instructions")
	assert.InDelta(t, 0.7, got.Body["temperature"], 1e-6)
	// A bare schema is sent under a default name.
	assert.Equal(t, jsonOf(t, map[string]any{
		"format": map[string]any{"type": "json_schema", "name": "output", "schema": map[string]any{"type": "object"}},
	}), jsonOf(t, got.Body["text"]))
}

func TestOpenAIUnsupportedEffortIsDropped(t *testing.T) {
	got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)
	streamOpenAI(t, request.Completion{
		Model:       models.GPT6Astra{ReasoningEffort: models.ReasoningNone},
		UserMessage: "Say hello.",
	})

	assert.NotContains(t, got.Body, "reasoning")
}

func TestOpenAIImagesFilesAndSystemTogether(t *testing.T) {
	got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)
	streamOpenAI(t, request.Completion{
		Model: models.GPT55{
			ImageFile: []models.OpenaiImagePayload{
				{Url: "data:image/png;base64,AAAA"},
				{Url: "https://example.com/b.jpg", Detail: "high"},
			},
			PdfFile: map[string]string{
				"b.pdf": "data:application/pdf;base64,QkJC",
				"a.pdf": "QUFB",
			},
		},
		SystemMessage: "Describe the attachments.",
		UserMessage:   "What is in these?",
	})

	assert.Equal(t, "Describe the attachments.", got.Body["instructions"])
	assert.Equal(t, jsonOf(t, []any{
		map[string]any{"type": "message", "role": "user", "content": []any{
			map[string]any{"type": "input_image", "image_url": "data:image/png;base64,AAAA", "detail": "auto"},
			map[string]any{"type": "input_image", "image_url": "https://example.com/b.jpg", "detail": "high"},
			map[string]any{"type": "input_file", "filename": "a.pdf", "file_data": "data:application/pdf;base64,QUFB"},
			map[string]any{"type": "input_file", "filename": "b.pdf", "file_data": "data:application/pdf;base64,QkJC"},
			map[string]any{"type": "input_text", "text": "What is in these?"},
		}},
	}), jsonOf(t, got.Body["input"]))
}

func TestOpenAIHistory(t *testing.T) {
	got := captureResponsesRequest(t, "responses_text_reasoning.sse", setOpenAIBase)
	streamOpenAI(t, request.Completion{
		Model:         models.GPT54Mini{},
		SystemMessage: "You are a travel assistant.",
		History: []request.Message{
			{Role: "user", Content: "I'm planning a trip to Japan."},
			{Role: "assistant", Content: "When are you going?"},
		},
		UserMessage: "In April.",
	})

	assert.Equal(t, jsonOf(t, []any{
		map[string]any{"type": "message", "role": "user", "content": []any{
			map[string]any{"type": "input_text", "text": "I'm planning a trip to Japan."},
		}},
		map[string]any{"type": "message", "role": "assistant", "content": "When are you going?"},
		map[string]any{"type": "message", "role": "user", "content": []any{
			map[string]any{"type": "input_text", "text": "In April."},
		}},
	}), jsonOf(t, got.Body["input"]))
}

func TestOpenAIRetryAfterOn429(t *testing.T) {
	stream, err := os.ReadFile("testdata/responses_text_reasoning.sse")
	require.NoError(t, err)

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			calls++
			if calls == 1 {
				w.Header().Set("Retry-After", "0.05")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":"slow_down"}}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write(stream)
		},
	))
	t.Cleanup(server.Close)
	t.Cleanup(setOpenAIBase(server.URL))

	res, err := NewOpenAI([]string{"test-key"}).CompleteResponse(
		context.Background(), request.Completion{Model: models.GPT55{}, UserMessage: "Hi"},
		http.Client{}, nil,
	)
	require.NoError(t, err)
	assert.Equal(t, "Hello!", res.Content)
	assert.Equal(t, 2, calls)
}
