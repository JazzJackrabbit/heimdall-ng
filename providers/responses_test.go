package providers

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	return string(raw)
}

func TestResponsesStreamTextReasoningAndUsage(t *testing.T) {
	var streamed strings.Builder
	res, err := readResponsesStream(
		strings.NewReader(readFixture(t, "responses_text_reasoning.sse")),
		"openai",
		func(chunk string) error {
			streamed.WriteString(chunk)
			return nil
		},
	)
	require.NoError(t, err)

	assert.Equal(t, "Hello!", res.Content)
	assert.Equal(t, "Hello!", streamed.String())
	assert.Equal(t, "Checking the question.\n\nWriting the answer.", res.Thoughts)
	assert.Equal(t, response.StopReasonStop, res.StopReason)
	assert.Equal(t, response.Usage{
		PromptTokens:      75,
		CompletionTokens:  1186,
		TotalTokens:       1261,
		CachedInputTokens: 64,
		ReasoningTokens:   1024,
	}, res.Usage)
	assert.NotEmpty(t, res.RawResponse)
}

func TestResponsesStreamIncomplete(t *testing.T) {
	res, err := readResponsesStream(
		strings.NewReader(readFixture(t, "responses_incomplete.sse")), "openai", nil,
	)
	require.NoError(t, err)

	assert.Equal(t, "The answer is", res.Content)
	assert.Equal(t, response.StopReasonMaxTokens, res.StopReason)
	assert.Equal(t, 12, res.Usage.ReasoningTokens)
	assert.Equal(t, 36, res.Usage.TotalTokens)
}

func TestResponsesStreamRefusal(t *testing.T) {
	res, err := readResponsesStream(
		strings.NewReader(readFixture(t, "responses_refusal.sse")), "openai", nil,
	)
	require.NoError(t, err)

	assert.Equal(t, "I can't help with that.", res.Content)
	assert.Equal(t, response.StopReasonRefusal, res.StopReason)
}

func TestResponsesStreamErrorEvent(t *testing.T) {
	_, err := readResponsesStream(
		strings.NewReader(readFixture(t, "responses_error.sse")), "openai", nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "server_is_overloaded")
}

func TestResponsesStreamFailed(t *testing.T) {
	_, err := readResponsesStream(
		strings.NewReader(readFixture(t, "responses_failed.sse")), "openai", nil,
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "The model failed to respond.")
}

func TestResponsesStreamWithoutCompletionIsAnError(t *testing.T) {
	stream := `data: {"type":"response.output_text.delta","delta":"Hel"}` + "\n\n"
	_, err := readResponsesStream(strings.NewReader(stream), "openai", nil)
	require.Error(t, err)
}

func TestResponsesStreamFallsBackToOutputText(t *testing.T) {
	stream := `data: {"type":"response.completed","response":{"status":"completed","output":[` +
		`{"type":"reasoning"},{"type":"message","content":[{"type":"output_text","text":"Done."}]}]}}` + "\n\n"
	res, err := readResponsesStream(strings.NewReader(stream), "openai", nil)
	require.NoError(t, err)
	assert.Equal(t, "Done.", res.Content)
}

func TestResponsesFormat(t *testing.T) {
	assert.Nil(t, responsesFormat(nil))

	bare := map[string]any{"type": "object"}
	assert.Equal(t, map[string]any{"type": "json_schema", "name": "output", "schema": bare}, responsesFormat(bare))

	inner := map[string]any{"type": "object"}
	assert.Equal(t,
		map[string]any{"type": "json_schema", "name": "a_b-c", "schema": inner, "strict": false, "description": "d"},
		responsesFormat(map[string]any{"name": "a b-c", "schema": inner, "strict": false, "description": "d"}),
	)
	assert.Equal(t, "output", responsesFormat(map[string]any{"schema": inner})["name"])
}

func TestParseRetryAfter(t *testing.T) {
	h := http.Header{}
	assert.Equal(t, time.Duration(0), parseRetryAfter(h))

	h.Set("Retry-After", "2")
	assert.Equal(t, 2*time.Second, parseRetryAfter(h))

	h.Set("retry-after-ms", "150")
	assert.Equal(t, 150*time.Millisecond, parseRetryAfter(h))
}

func TestRetryDelayHonorsRetryAfterUpToTheCap(t *testing.T) {
	err := &statusError{Provider: "openai", StatusCode: 429, RetryAfter: 3 * time.Second}
	assert.Equal(t, 3*time.Second, retryDelay(err, 0, 100*time.Millisecond, 10*time.Second))
	assert.Equal(t, time.Second, retryDelay(err, 0, 100*time.Millisecond, time.Second))

	d := retryDelay(assert.AnError, 2, 100*time.Millisecond, 10*time.Second)
	assert.GreaterOrEqual(t, d, 320*time.Millisecond)
	assert.LessOrEqual(t, d, 480*time.Millisecond)
}
