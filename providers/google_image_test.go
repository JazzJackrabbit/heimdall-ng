package providers_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/providers"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureTransport records the outgoing request and replies with the Gemini
// image stream fixture, so payload construction is testable offline.
type captureTransport struct {
	path   string
	body   []byte
	stream []byte
}

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.path = r.URL.Path
	c.body, _ = io.ReadAll(r.Body)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(c.stream))),
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
	}, nil
}

func newImageTransport(t *testing.T) *captureTransport {
	t.Helper()
	stream, err := os.ReadFile("testdata/gemini_image.sse")
	require.NoError(t, err)
	return &captureTransport{stream: stream}
}

// Gemini image models do not apply system instructions, so the system message
// must be folded into the prompt text part. Otherwise a caller's brief is
// silently dropped.
func TestGoogleImageModelsFoldSystemMessageIntoPrompt(t *testing.T) {
	t.Parallel()

	for _, m := range []models.Model{
		&models.Gemini25FlashImage{},
		&models.Gemini31FlashImage{AspectRatio: models.AspectRatio16x9},
		&models.Gemini3ProImage{ThinkingLevel: models.HighThinkingLevel},
		models.Gemini3ProImage{},
	} {
		transport := newImageTransport(t)
		client := http.Client{Transport: transport}
		google := providers.NewGoogle([]string{"test-key"})

		res, err := google.CompleteResponse(context.Background(), request.Completion{
			Model:         m,
			SystemMessage: "Draw the subject as a flat vector sticker.",
			UserMessage:   "A red panda sipping bubble tea",
			Temperature:   1,
		}, client, nil)
		require.NoError(t, err, "%T: CompleteResponse returned an unexpected error", m)
		assert.Equal(t, "/9j/4AAQSkZJRg==", res.Content, "%T: content should be the image base64", m)
		assert.Equal(t, "image/jpeg", res.MimeType, "%T", m)
		assert.Equal(t, 1290, res.Usage.CompletionTokens, "%T", m)
		assert.Equal(t, "/v1beta/interactions", transport.path, "%T", m)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(transport.body, &payload), "%T: request body should be JSON", m)
		assert.Equal(t, m.GetName(), payload["model"], "%T", m)
		assert.NotContains(t, payload, "system_instruction", "%T: image models must not send a system instruction", m)

		format, ok := payload["response_format"].(map[string]any)
		require.True(t, ok, "%T: response_format missing", m)
		assert.Equal(t, "image", format["type"], "%T", m)

		text := string(transport.body)
		assert.Contains(t, text, "Draw the subject as a flat vector sticker.\\n\\nA red panda sipping bubble tea",
			"%T: prompt text part should carry the folded system message", m)
	}
}

func TestGoogleImageModelOptions(t *testing.T) {
	t.Parallel()

	transport := newImageTransport(t)
	google := providers.NewGoogle([]string{"test-key"})

	var streamed strings.Builder
	_, err := google.StreamResponse(context.Background(), http.Client{Transport: transport}, request.Completion{
		Model: &models.Gemini3ProImage{
			AspectRatio:     models.AspectRatio16x9,
			ThinkingLevel:   models.HighThinkingLevel,
			MediaResolution: models.LowMediaResolution,
			ImageFile:       []models.GoogleImagePayload{{MimeType: "image/png", Data: "iVBORw0K"}},
		},
		UserMessage: "Make it blue.",
	}, func(chunk string) error {
		streamed.WriteString(chunk)
		return nil
	}, nil)
	require.NoError(t, err)
	assert.Empty(t, streamed.String(), "image runs stream nothing")

	assert.JSONEq(t, `{
		"model": "gemini-3-pro-image",
		"input": [{"type": "user_input", "content": [
			{"type": "text", "text": "Make it blue."},
			{"type": "image", "data": "iVBORw0K", "mime_type": "image/png", "resolution": "low"}
		]}],
		"generation_config": {"thinking_level": "high"},
		"response_format": {"type": "image", "aspect_ratio": "16:9"},
		"stream": true,
		"store": false
	}`, string(transport.body))
}

// A system-prompt-only sheet (image sample with empty input) must still send a
// non-empty prompt.
func TestGoogleImageModelsSystemMessageOnly(t *testing.T) {
	t.Parallel()

	transport := newImageTransport(t)
	client := http.Client{Transport: transport}
	google := providers.NewGoogle([]string{"test-key"})

	_, err := google.CompleteResponse(context.Background(), request.Completion{
		Model:         &models.Gemini25FlashImage{},
		SystemMessage: "Draw a lighthouse at dusk.",
		Temperature:   1,
	}, client, nil)
	require.NoError(t, err)
	assert.Contains(t, string(transport.body), "Draw a lighthouse at dusk.")
}
