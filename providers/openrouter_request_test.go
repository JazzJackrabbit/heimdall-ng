package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openRouterServer points the OpenRouter provider at a test server that
// records each request body and answers with the given status and body.
func openRouterServer(t *testing.T, status int, body string) (*[]string, *atomic.Int32) {
	t.Helper()

	var bodies []string
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			assert.Equal(t, "/chat/completions", r.URL.Path)
			assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
			raw, _ := io.ReadAll(r.Body)
			bodies = append(bodies, string(raw))

			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		},
	))
	t.Cleanup(server.Close)

	original := openRouterBaseURL
	openRouterBaseURL = server.URL
	t.Cleanup(func() { openRouterBaseURL = original })

	return &bodies, &calls
}

const openRouterDone = `data: {"choices":[{"delta":{"content":"ok"},"finish_reason":"stop"}]}` + "\n\n" +
	`data: {"choices":[],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}` + "\n\n" +
	"data: [DONE]\n\n"

func complete(t *testing.T, provider LLMProvider, req request.Completion) response.Completion {
	t.Helper()
	res, err := provider.CompleteResponse(context.Background(), req, http.Client{}, nil)
	require.NoError(t, err)
	return res
}

func TestOpenRouterRequestWithReasoningEffort(t *testing.T) {
	bodies, _ := openRouterServer(t, http.StatusOK, openRouterDone)

	res := complete(t, NewOpenRouter([]string{"test-key"}), request.Completion{
		Model: models.OpenRouterModel{
			ModelName:          "anthropic/claude-sonnet-5",
			ReasoningEffort:    models.ReasoningHigh,
			ReasoningMaxTokens: 4000,
		},
		SystemMessage:   "Be brief.",
		UserMessage:     "Hi",
		IncludeThoughts: true,
	})
	assert.Equal(t, response.StopReasonStop, res.StopReason)

	assert.JSONEq(t, `{
		"model": "anthropic/claude-sonnet-5",
		"messages": [
			{"role": "system", "content": "Be brief."},
			{"role": "user", "content": "Hi"}
		],
		"stream": true,
		"stream_options": {"include_usage": true},
		"reasoning": {"effort": "high", "exclude": false}
	}`, (*bodies)[0])
}

func TestOpenRouterRequestWithReasoningBudgetAndSampling(t *testing.T) {
	bodies, _ := openRouterServer(t, http.StatusOK, openRouterDone)

	complete(t, NewOpenRouter([]string{"test-key"}), request.Completion{
		Model: models.OpenRouterModel{
			ModelName:          "deepseek/deepseek-v4",
			ReasoningMaxTokens: 2048,
		},
		UserMessage: "Hi",
		Temperature: 0.3,
		TopP:        0.9,
	})

	assert.JSONEq(t, `{
		"model": "deepseek/deepseek-v4",
		"messages": [{"role": "user", "content": "Hi"}],
		"stream": true,
		"stream_options": {"include_usage": true},
		"temperature": 0.3,
		"top_p": 0.9,
		"reasoning": {"max_tokens": 2048, "exclude": true}
	}`, (*bodies)[0])
}

func TestOpenRouterRequestWithoutReasoningOrSampling(t *testing.T) {
	bodies, _ := openRouterServer(t, http.StatusOK, openRouterDone)

	complete(t, NewOpenRouter([]string{"test-key"}), request.Completion{
		Model:           models.OpenRouterModel{ModelName: "openai/gpt-4o-mini"},
		UserMessage:     "Hi",
		IncludeThoughts: true,
	})

	assert.JSONEq(t, `{
		"model": "openai/gpt-4o-mini",
		"messages": [{"role": "user", "content": "Hi"}],
		"stream": true,
		"stream_options": {"include_usage": true}
	}`, (*bodies)[0])
}

func TestOpenRouterImageRequestKeepsSystemAndHistory(t *testing.T) {
	bodies, _ := openRouterServer(t, http.StatusOK, openRouterDone)

	complete(t, NewOpenRouter([]string{"test-key"}), request.Completion{
		Model: models.OpenRouterModel{
			ModelName: "google/gemini-3.8-flash",
			ImageFile: []models.OpenRouterImagePayload{{Url: "data:image/png;base64,AAAA"}},
		},
		SystemMessage: "Describe images.",
		History:       []request.Message{{Role: "user", Content: "Earlier"}, {Role: "assistant", Content: "Sure"}},
		UserMessage:   "What is this?",
	})

	assert.JSONEq(t, `{
		"model": "google/gemini-3.8-flash",
		"messages": [
			{"role": "system", "content": [{"type": "text", "text": "Describe images."}]},
			{"role": "user", "content": [{"type": "text", "text": "Earlier"}]},
			{"role": "assistant", "content": [{"type": "text", "text": "Sure"}]},
			{"role": "user", "content": [
				{"type": "image_url", "image_url": {"url": "data:image/png;base64,AAAA", "detail": "auto"}},
				{"type": "text", "text": "What is this?"}
			]}
		],
		"stream": true,
		"stream_options": {"include_usage": true}
	}`, (*bodies)[0])
}

func TestOpenRouterStreamReasoningUsageAndCost(t *testing.T) {
	body, err := os.ReadFile("testdata/openrouter_reasoning_stream.txt")
	require.NoError(t, err)
	openRouterServer(t, http.StatusOK, string(body))

	var streamed string
	res, err := NewOpenRouter([]string{"test-key"}).StreamResponse(
		context.Background(),
		http.Client{},
		request.Completion{
			Model:       models.OpenRouterModel{ModelName: "openai/gpt-6-sol", ReasoningEffort: models.ReasoningLow},
			UserMessage: "Hi",
		},
		func(chunk string) error {
			streamed += chunk
			return nil
		},
		nil,
	)
	require.NoError(t, err)

	assert.Equal(t, "Hello there", res.Content)
	assert.Equal(t, "Hello there", streamed)
	assert.Equal(t, "Think first.", res.Thoughts)
	assert.Equal(t, response.StopReasonMaxTokens, res.StopReason)
	assert.Equal(t, response.Usage{
		PromptTokens:      200,
		CompletionTokens:  50,
		TotalTokens:       250,
		CachedInputTokens: 150,
		CacheWriteTokens:  20,
		ReasoningTokens:   30,
		CostUSD:           0.00123,
	}, res.Usage)
}

func TestOpenRouterMidStreamErrorIsRetryable(t *testing.T) {
	openRouterServer(t, http.StatusOK,
		`data: {"error":{"message":"provider overloaded"},"choices":[]}`+"\n\n")

	_, status, err := NewOpenRouter([]string{"test-key"}).doRequest(
		context.Background(),
		request.Completion{Model: models.OpenRouterModel{ModelName: "x/y"}, UserMessage: "Hi"},
		http.Client{},
		nil,
		"test-key",
	)
	require.Error(t, err)
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Contains(t, err.Error(), "provider overloaded")
}
