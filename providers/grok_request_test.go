package providers

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setGrokBase(url string) func() {
	original := grokBaseURL
	grokBaseURL = url
	return func() { grokBaseURL = original }
}

func TestGrokRequestAndStream(t *testing.T) {
	got := captureResponsesRequest(t, "grok_reasoning.sse", setGrokBase)

	var streamed strings.Builder
	res, err := NewGrok([]string{"test-key"}).StreamResponse(
		context.Background(),
		http.Client{},
		request.Completion{
			Model: models.Grok46{
				ReasoningEffort:  models.ReasoningXHigh,
				ImageFile:        []models.GrokImagePayload{{URL: "https://example.com/a.png"}},
				StructuredOutput: map[string]any{"name": "answer", "schema": map[string]any{"type": "object"}},
			},
			SystemMessage:   "Be brief.",
			UserMessage:     "Say hello.",
			Temperature:     0.5,
			IncludeThoughts: true,
		},
		func(chunk string) error {
			streamed.WriteString(chunk)
			return nil
		},
		nil,
	)
	require.NoError(t, err)

	assert.Equal(t, "/responses", got.Path)
	assert.Equal(t, "Bearer test-key", got.Header.Get("Authorization"))
	assert.Equal(t, jsonOf(t, map[string]any{
		"model":        "grok-4.6",
		"instructions": "Be brief.",
		"input": []any{
			map[string]any{"type": "message", "role": "user", "content": []any{
				map[string]any{"type": "input_image", "image_url": "https://example.com/a.png", "detail": "auto"},
				map[string]any{"type": "input_text", "text": "Say hello."},
			}},
		},
		"stream":      true,
		"store":       false,
		"temperature": 0.5,
		"reasoning":   map[string]any{"effort": "xhigh", "summary": "auto"},
		"text": map[string]any{
			"format": map[string]any{"type": "json_schema", "name": "answer", "schema": map[string]any{"type": "object"}},
		},
	}), jsonOf(t, got.Body))

	assert.Equal(t, "Hello", res.Content)
	assert.Equal(t, "Hello", streamed.String())
	assert.Equal(t, "Thinking it over.", res.Thoughts)
	assert.Equal(t, response.StopReasonStop, res.StopReason)
	assert.Equal(t, 27, res.Usage.ReasoningTokens)
	assert.Equal(t, 38, res.Usage.TotalTokens)
}

func TestGrokEffortPerModel(t *testing.T) {
	cases := []struct {
		name   string
		model  models.Model
		effort any
	}{
		{"grok-4.5 rejects xhigh", models.Grok45{ReasoningEffort: models.ReasoningXHigh}, nil},
		{"grok-4.5 low", models.Grok45{ReasoningEffort: models.ReasoningLow}, "low"},
		{"grok-4.3 has no effort", models.Grok43{}, nil},
		{"pointer types keep their images", &models.Grok43{ImageFile: []models.GrokImagePayload{{URL: "https://x/a.png"}}}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := captureResponsesRequest(t, "grok_reasoning.sse", setGrokBase)
			_, err := NewGrok([]string{"test-key"}).CompleteResponse(
				context.Background(),
				request.Completion{Model: tc.model, UserMessage: "Hi"},
				http.Client{},
				nil,
			)
			require.NoError(t, err)

			if tc.effort == nil {
				assert.NotContains(t, got.Body, "reasoning")
			} else {
				assert.Equal(t, tc.effort, got.Body["reasoning"].(map[string]any)["effort"])
			}
			if p, ok := tc.model.(*models.Grok43); ok {
				content := got.Body["input"].([]any)[0].(map[string]any)["content"].([]any)
				assert.Equal(t, p.ImageFile[0].URL, content[0].(map[string]any)["image_url"])
			}
		})
	}
}
