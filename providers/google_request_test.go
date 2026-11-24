package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// geminiCapture is what a test server saw of one Interactions request.
type geminiCapture struct {
	path    string
	headers http.Header
	rawBody []byte
	body    map[string]any
}

// captureGemini points the Google provider at a test server that records the
// request and replies with the named SSE fixture from testdata.
func captureGemini(t *testing.T, fixture string) *geminiCapture {
	t.Helper()

	stream, err := os.ReadFile("testdata/" + fixture)
	require.NoError(t, err)

	captured := &geminiCapture{}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			captured.path = r.URL.Path
			captured.headers = r.Header.Clone()
			captured.rawBody, _ = io.ReadAll(r.Body)
			_ = json.Unmarshal(captured.rawBody, &captured.body)

			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(stream)
		},
	))
	t.Cleanup(server.Close)

	original := googleBaseURL
	googleBaseURL = server.URL + "/v1beta"
	t.Cleanup(func() { googleBaseURL = original })

	return captured
}

// streamGemini sends req through StreamResponse and returns the result and the
// streamed text.
func streamGemini(t *testing.T, req request.Completion) (response.Completion, string, error) {
	t.Helper()

	var streamed strings.Builder
	res, err := NewGoogle([]string{"test-key"}).StreamResponse(
		context.Background(),
		http.Client{},
		req,
		func(chunk string) error {
			streamed.WriteString(chunk)
			return nil
		},
		nil,
	)
	return res, streamed.String(), err
}

func TestGeminiInteractionRequest(t *testing.T) {
	captured := captureGemini(t, "gemini_text_thoughts.sse")

	schema := map[string]any{
		"type":       "object",
		"properties": map[string]any{"answer": map[string]any{"type": "string"}},
	}
	_, _, err := streamGemini(t, request.Completion{
		Model: models.Gemini38Flash{
			ThinkingLevel:    models.MediumThinkingLevel,
			MediaResolution:  models.HighMediaResolution,
			StructuredOutput: schema,
			ImageFile:        []models.GoogleImagePayload{{MimeType: "image/png", Data: "data:image/png;base64,iVBORw0K"}},
			PdfFiles:         []models.GooglePdf{"JVBERi0x", "https://example.com/report.pdf"},
			Tools:            models.GoogleTool{models.GoogleSearchTool},
		},
		SystemMessage: "Be brief.",
		History: []request.Message{
			{Role: "user", Content: "Hi"},
			{Role: "assistant", Content: "Hello!"},
		},
		UserMessage:     "Describe these.",
		Temperature:     0.7,
		TopP:            0.9,
		IncludeThoughts: true,
	})
	require.NoError(t, err)

	assert.Equal(t, "/v1beta/interactions", captured.path)
	assert.Equal(t, "test-key", captured.headers.Get("x-goog-api-key"))
	assert.Equal(t, "2026-05-20", captured.headers.Get("Api-Revision"))
	assert.Equal(t, "application/json", captured.headers.Get("Content-Type"))

	want := `{
		"model": "gemini-3.8-flash",
		"system_instruction": "Be brief.",
		"input": [
			{"type": "user_input", "content": [{"type": "text", "text": "Hi"}]},
			{"type": "model_output", "content": [{"type": "text", "text": "Hello!"}]},
			{"type": "user_input", "content": [
				{"type": "text", "text": "Describe these."},
				{"type": "image", "data": "iVBORw0K", "mime_type": "image/png", "resolution": "high"},
				{"type": "document", "data": "JVBERi0x", "mime_type": "application/pdf", "resolution": "high"},
				{"type": "document", "uri": "https://example.com/report.pdf", "mime_type": "application/pdf", "resolution": "high"}
			]}
		],
		"tools": [{"type": "google_search"}],
		"generation_config": {"thinking_level": "medium", "thinking_summaries": "auto"},
		"response_format": {
			"type": "text",
			"mime_type": "application/json",
			"schema": {"type": "object", "properties": {"answer": {"type": "string"}}}
		},
		"stream": true,
		"store": false
	}`
	assert.JSONEq(t, want, string(captured.rawBody))
	assert.NotContains(t, string(captured.rawBody), "temperature")
	assert.NotContains(t, string(captured.rawBody), "top_p")
}

func TestGeminiInteractionOmitsUnsetOptions(t *testing.T) {
	captured := captureGemini(t, "gemini_text_thoughts.sse")

	_, _, err := streamGemini(t, request.Completion{
		Model:       models.Gemini37Flash{},
		UserMessage: "Say hello.",
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"model": "gemini-3.7-flash",
		"input": [{"type": "user_input", "content": [{"type": "text", "text": "Say hello."}]}],
		"stream": true,
		"store": false
	}`, string(captured.rawBody))
}

// Gemini 2.x types keep their ThinkBudget field, sent as a thinking level:
// thinkingBudget is deprecated. A schema set alongside it must survive.
func TestGemini25ThinkBudgetMapsToLevel(t *testing.T) {
	for budget, level := range map[models.ThinkBudget]string{
		models.HighThinkBudget:   "high",
		models.MediumThinkBudget: "medium",
		models.LowThinkBudget:    "low",
	} {
		captured := captureGemini(t, "gemini_text_thoughts.sse")

		_, _, err := streamGemini(t, request.Completion{
			Model: models.Gemini25FlashPreview{
				Thinking:         budget,
				StructuredOutput: map[string]any{"type": "string"},
			},
			UserMessage: "Say hello.",
		})
		require.NoError(t, err)

		config, ok := captured.body["generation_config"].(map[string]any)
		require.True(t, ok, "generation_config missing")
		assert.Equal(t, level, config["thinking_level"])
		assert.NotContains(t, string(captured.rawBody), "thinkingBudget")
		assert.NotContains(t, string(captured.rawBody), "thinking_budget")
		assert.Contains(t, captured.body, "response_format", "schema must not be lost when thinking is set")
	}
}

func TestGeminiStreamThoughtsTextAndUsage(t *testing.T) {
	captureGemini(t, "gemini_text_thoughts.sse")

	res, streamed, err := streamGemini(t, request.Completion{
		Model:           models.Gemini38Flash{},
		UserMessage:     "Say hello.",
		IncludeThoughts: true,
	})
	require.NoError(t, err)

	assert.Equal(t, "Hello there", res.Content)
	assert.Equal(t, "Hello there", streamed, "only answer text is streamed")
	assert.Equal(t, "Reading the question.\n\nChoosing a greeting.", res.Thoughts)
	assert.Equal(t, response.StopReasonStop, res.StopReason)
	assert.Equal(t, "gemini-3.8-flash", res.Model)
	assert.Equal(t, response.Usage{
		PromptTokens:      12,
		CompletionTokens:  35,
		TotalTokens:       47,
		CachedInputTokens: 4,
		ReasoningTokens:   30,
	}, res.Usage)
	assert.NotEmpty(t, res.RawRequest)
	assert.NotEmpty(t, res.RawResponse)
}

func TestGeminiStreamIncomplete(t *testing.T) {
	captureGemini(t, "gemini_incomplete.sse")

	res, _, err := streamGemini(t, request.Completion{
		Model:       models.Gemini38Flash{},
		UserMessage: "Tell a story.",
	})
	require.NoError(t, err)
	assert.Equal(t, "Once upon a", res.Content)
	assert.Equal(t, response.StopReasonMaxTokens, res.StopReason)
	assert.Equal(t, 11, res.Usage.TotalTokens)
}

func TestGeminiStreamErrorEvent(t *testing.T) {
	captureGemini(t, "gemini_error.sse")

	res, code, err := NewGoogle([]string{"test-key"}).doRequest(
		context.Background(),
		request.Completion{Model: models.Gemini38Flash{}, UserMessage: "Hi"},
		http.Client{},
		nil,
		"test-key",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "gateway_timeout: The request timed out.")
	assert.True(t, isRetryableError(code), "in-stream errors are retried")
	assert.Empty(t, res.Content)
}

func TestGeminiUsageWhenOutputHoldsThoughts(t *testing.T) {
	usage := geminiUsage{
		TotalInputTokens:   10,
		TotalOutputTokens:  40,
		TotalThoughtTokens: 30,
		TotalTokens:        50,
	}.toUsage()
	assert.Equal(t, 40, usage.CompletionTokens, "thoughts are not counted twice")
	assert.Equal(t, 30, usage.ReasoningTokens)
	assert.Equal(t, 50, usage.TotalTokens)
}
