package providers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

func vertexChunk(reason genai.FinishReason, parts ...*genai.Part) *genai.GenerateContentResponse {
	return &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{{
			Content:      &genai.Content{Role: genai.RoleModel, Parts: parts},
			FinishReason: reason,
		}},
	}
}

func TestVertexStreamKeepsThoughtsOutOfContent(t *testing.T) {
	var result vertexStreamResult
	var streamed strings.Builder
	handler := func(chunk string) error {
		streamed.WriteString(chunk)
		return nil
	}

	chunks := []*genai.GenerateContentResponse{
		vertexChunk("", &genai.Part{Text: "Considering the request.", Thought: true}),
		vertexChunk("", &genai.Part{Text: "Hello"}),
		vertexChunk(genai.FinishReasonStop, &genai.Part{Text: " there"}),
		{UsageMetadata: &genai.GenerateContentResponseUsageMetadata{
			PromptTokenCount:        10,
			CandidatesTokenCount:    4,
			ThoughtsTokenCount:      20,
			CachedContentTokenCount: 6,
			TotalTokenCount:         34,
		}},
	}
	for _, c := range chunks {
		require.NoError(t, result.add(c, handler))
	}

	res, err := result.completion()
	require.NoError(t, err)
	assert.Equal(t, "Hello there", res.Content)
	assert.Equal(t, "Hello there", streamed.String())
	assert.Equal(t, "Considering the request.", res.Thoughts)
	assert.Equal(t, response.StopReasonStop, res.StopReason)
	assert.Equal(t, response.Usage{
		PromptTokens:      10,
		CompletionTokens:  24,
		TotalTokens:       34,
		CachedInputTokens: 6,
		ReasoningTokens:   20,
	}, res.Usage)
	assert.Contains(t, string(res.RawResponse), "Considering the request.")
}

func TestVertexStreamImageAndStopReasons(t *testing.T) {
	var result vertexStreamResult
	require.NoError(t, result.add(vertexChunk(genai.FinishReasonMaxTokens,
		&genai.Part{InlineData: &genai.Blob{MIMEType: "image/png", Data: []byte("png")}},
	), nil))

	res, err := result.completion()
	require.NoError(t, err)
	assert.Equal(t, "cG5n", res.Content)
	assert.Equal(t, "image/png", res.MimeType)
	assert.Equal(t, response.StopReasonMaxTokens, res.StopReason)

	assert.Equal(t, response.StopReasonContentFilter, vertexStopReason(genai.FinishReasonSafety))
	assert.Equal(t, response.StopReasonContentFilter, vertexStopReason(genai.FinishReasonProhibitedContent))
	assert.Equal(t, response.StopReasonStop, vertexStopReason(""))
}

func TestVertexThinkingConfig(t *testing.T) {
	config := buildThinkingConfig(models.HighThinkBudget, models.MinimalThinkingLevel, false)
	require.NotNil(t, config)
	assert.Equal(t, genai.ThinkingLevelMinimal, config.ThinkingLevel, "level takes precedence")
	assert.Nil(t, config.ThinkingBudget)
	assert.False(t, config.IncludeThoughts)

	config = buildThinkingConfig(models.LowThinkBudget, "", true)
	require.NotNil(t, config)
	require.NotNil(t, config.ThinkingBudget)
	assert.Equal(t, int32(4096), *config.ThinkingBudget)
	assert.True(t, config.IncludeThoughts)

	assert.Nil(t, buildThinkingConfig("", "", false))
	config = buildThinkingConfig("", "", true)
	require.NotNil(t, config)
	assert.True(t, config.IncludeThoughts)
}
