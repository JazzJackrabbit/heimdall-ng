package models

const OpenRouterProvider = "openrouter"

type OpenRouterImagePayload struct {
	Url    string
	Detail string
}

// OpenRouterModel is any model OpenRouter serves, named in ModelName.
type OpenRouterModel struct {
	ModelName        string
	ImageFile        []OpenRouterImagePayload
	PdfFile          map[string]string
	StructuredOutput map[string]any
	// ReasoningEffort is sent as reasoning.effort. OpenRouter translates it
	// for the upstream model. It takes precedence over ReasoningMaxTokens.
	ReasoningEffort ReasoningEffort
	// ReasoningMaxTokens is sent as reasoning.max_tokens, a reasoning token
	// budget, when ReasoningEffort is empty. Anthropic models need at least
	// 1024.
	ReasoningMaxTokens int
}

func (o OpenRouterModel) EstimateCost(text string) float64 {
	return 0
}

func (o OpenRouterModel) GetName() string {
	return o.ModelName
}

func (o OpenRouterModel) GetProvider() string {
	return OpenRouterProvider
}

var _ Model = new(OpenRouterModel)
