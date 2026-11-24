package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// perplexityServer points the Perplexity provider at a test server that
// records each request body and answers with the given status and body.
func perplexityServer(t *testing.T, status int, body string) (*[]string, *atomic.Int32) {
	t.Helper()

	var bodies []string
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			assert.Equal(t, "/v1/agent", r.URL.Path)
			assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
			raw, _ := io.ReadAll(r.Body)
			bodies = append(bodies, string(raw))

			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		},
	))
	t.Cleanup(server.Close)

	original := perplexityBaseUrl
	perplexityBaseUrl = server.URL
	t.Cleanup(func() { perplexityBaseUrl = original })

	return &bodies, &calls
}

const perplexityDone = `data: {"type":"response.output_text.delta","delta":"ok"}` + "\n\n" +
	`data: {"type":"response.completed","response":{"status":"completed","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}` + "\n\n"

func TestPerplexitySonarRequest(t *testing.T) {
	bodies, _ := perplexityServer(t, http.StatusOK, perplexityDone)

	_, err := NewPerplexity([]string{"test-key"}).CompleteResponse(
		context.Background(),
		request.Completion{
			Model: models.Sonar{
				MaxOutputTokens: 500,
				StructuredOutput: map[string]any{
					"type":       "object",
					"properties": map[string]any{"city": map[string]any{"type": "string"}},
				},
			},
			SystemMessage: "Be brief.",
			UserMessage:   "Where is the Eiffel Tower?",
			Temperature:   0.4,
		},
		http.Client{},
		nil,
	)
	require.NoError(t, err)
	require.Len(t, *bodies, 1)

	assert.JSONEq(t, `{
		"model": "perplexity/sonar",
		"input": "Where is the Eiffel Tower?",
		"instructions": "Be brief.",
		"tools": [{"type": "web_search"}],
		"max_output_tokens": 500,
		"response_format": {
			"type": "json_schema",
			"json_schema": {
				"name": "output",
				"schema": {"type": "object", "properties": {"city": {"type": "string"}}},
				"strict": true
			}
		},
		"stream": true
	}`, (*bodies)[0])
}

func TestPerplexityPresetModelsAndHistory(t *testing.T) {
	bodies, _ := perplexityServer(t, http.StatusOK, perplexityDone)
	provider := NewPerplexity([]string{"test-key"})

	history := []request.Message{
		{Role: "user", Content: "I'm planning a trip to Japan."},
		{Role: "assistant", Content: "When are you planning to go?"},
	}
	for _, model := range []models.Model{
		models.SonarPro{StructuredOutput: map[string]any{
			"name":   "trip",
			"schema": map[string]any{"type": "object"},
		}},
		models.SonarReasoningPro{},
	} {
		res, err := provider.CompleteResponse(context.Background(), request.Completion{
			Model:       model,
			History:     history,
			UserMessage: "In April.",
		}, http.Client{}, nil)
		require.NoError(t, err)
		assert.Equal(t, "ok", res.Content)
	}
	require.Len(t, *bodies, 2)

	assert.JSONEq(t, `{
		"effort": "fast",
		"input": [
			{"type": "message", "role": "user", "content": "I'm planning a trip to Japan."},
			{"type": "message", "role": "assistant", "content": "When are you planning to go?"},
			{"type": "message", "role": "user", "content": "In April."}
		],
		"response_format": {
			"type": "json_schema",
			"json_schema": {"name": "trip", "schema": {"type": "object"}, "strict": true}
		},
		"stream": true
	}`, (*bodies)[0])

	var second map[string]any
	require.NoError(t, json.Unmarshal([]byte((*bodies)[1]), &second))
	assert.Equal(t, "low", second["effort"])
	assert.NotContains(t, second, "model")
	assert.Len(t, second["input"], 3)
}

func TestPerplexityIncompleteIsMaxTokens(t *testing.T) {
	perplexityServer(t, http.StatusOK,
		`data: {"type":"response.output_text.delta","delta":"Par"}`+"\n\n"+
			`data: {"type":"response.completed","response":{"status":"incomplete","output":[],"usage":{"input_tokens":5,"output_tokens":3,"total_tokens":8}}}`+"\n\n")

	res, err := NewPerplexity([]string{"test-key"}).CompleteResponse(
		context.Background(),
		request.Completion{Model: models.Sonar{}, UserMessage: "Paris?"},
		http.Client{},
		nil,
	)
	require.NoError(t, err)
	assert.Equal(t, "Par", res.Content)
	assert.Equal(t, response.StopReasonMaxTokens, res.StopReason)
}

func TestPerplexityStreamFailureIsAnError(t *testing.T) {
	for name, body := range map[string]string{
		"failed": `data: {"type":"response.failed","error":{"message":"upstream timeout","code":"timeout"}}` + "\n\n",
		"error":  `data: {"type":"error","error":{"message":"overloaded"}}` + "\n\n",
	} {
		t.Run(name, func(t *testing.T) {
			perplexityServer(t, http.StatusOK, body)
			_, status, err := NewPerplexity([]string{"test-key"}).doRequest(
				context.Background(),
				request.Completion{Model: models.Sonar{}, UserMessage: "hi"},
				http.Client{},
				nil,
				"test-key",
			)
			require.Error(t, err)
			assert.Equal(t, http.StatusBadGateway, status)
		})
	}
}

func TestPerplexityBadRequestIsNotRetried(t *testing.T) {
	_, calls := perplexityServer(t, http.StatusBadRequest, `{"error":{"message":"bad"}}`)

	_, err := NewPerplexity([]string{"test-key"}).CompleteResponse(
		context.Background(),
		request.Completion{Model: models.Sonar{}, UserMessage: "hi"},
		http.Client{},
		nil,
	)
	require.Error(t, err)
	assert.Equal(t, int32(2), calls.Load(), "one key attempt and one backoff attempt")
}

func TestPerplexityRejectsOtherModels(t *testing.T) {
	_, calls := perplexityServer(t, http.StatusOK, perplexityDone)

	_, err := NewPerplexity([]string{"test-key"}).CompleteResponse(
		context.Background(),
		request.Completion{Model: models.GPT41{}, UserMessage: "hi"},
		http.Client{},
		nil,
	)
	require.Error(t, err)
	assert.Equal(t, int32(0), calls.Load())
}
