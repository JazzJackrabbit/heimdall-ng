package providers

import (
	"os"
	"testing"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPerplexityStreamingUsageParsing(t *testing.T) {
	body, err := os.ReadFile("testdata/perplexity_agent_stream.txt")
	require.NoError(t, err)

	server := sseServer(t, string(body))
	original := perplexityBaseUrl
	perplexityBaseUrl = server.URL
	t.Cleanup(func() { perplexityBaseUrl = original })

	res, streamed := streamAndCollect(
		t,
		NewPerplexity([]string{"test-key"}),
		models.Sonar{},
	)

	assert.Equal(t, "Sunny today [1].", res.Content)
	assert.Equal(t, "Sunny today [1].", streamed)
	assert.Equal(t, response.Usage{
		PromptTokens:      120,
		CompletionTokens:  40,
		TotalTokens:       160,
		CachedInputTokens: 64,
		CacheWriteTokens:  8,
		ReasoningTokens:   12,
		CostUSD:           0.00513,
	}, res.Usage)
	assert.Equal(t, response.StopReasonStop, res.StopReason)
	assert.Equal(t, []response.Citation{
		{URL: "https://example.com/a", Title: "Source A"},
		{URL: "https://example.com/b", Title: "Source B"},
		{URL: "https://example.com/c", Title: "Source C"},
	}, res.Citations)
}
