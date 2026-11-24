package providers

import "github.com/JazzJackrabbit/heimdall-ng/response"

// This file holds the OpenAI-compatible Chat Completions pieces shared by the
// providers that stay on /chat/completions (OpenRouter and ai&).

type compatStreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// compatUsage is the usage object of a Chat Completions stream. OpenRouter
// also reports cache writes and the cost of the request.
type compatUsage struct {
	PromptTokens        int      `json:"prompt_tokens"`
	CompletionTokens    int      `json:"completion_tokens"`
	TotalTokens         int      `json:"total_tokens"`
	Cost                *float64 `json:"cost"`
	PromptTokensDetails struct {
		CachedTokens     int `json:"cached_tokens"`
		CacheWriteTokens int `json:"cache_write_tokens"`
	} `json:"prompt_tokens_details"`
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func (u compatUsage) toUsage() response.Usage {
	usage := response.Usage{
		PromptTokens:      u.PromptTokens,
		CompletionTokens:  u.CompletionTokens,
		TotalTokens:       u.TotalTokens,
		CachedInputTokens: u.PromptTokensDetails.CachedTokens,
		CacheWriteTokens:  u.PromptTokensDetails.CacheWriteTokens,
		ReasoningTokens:   u.CompletionTokensDetails.ReasoningTokens,
	}
	if u.Cost != nil {
		usage.CostUSD = *u.Cost
	}
	return usage
}

// compatStopReason maps a Chat Completions finish_reason.
func compatStopReason(finishReason string) response.StopReason {
	switch finishReason {
	case "":
		return ""
	case "length":
		return response.StopReasonMaxTokens
	case "content_filter":
		return response.StopReasonContentFilter
	default:
		return response.StopReasonStop
	}
}

type imageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

type imageInput struct {
	Type     string   `json:"type"`
	ImageURL imageURL `json:"image_url"`
}
