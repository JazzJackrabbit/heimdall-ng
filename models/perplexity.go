package models

const PerplexityProvider = "perplexity"

// The Sonar types run on Perplexity's Agent API. Sonar calls the
// perplexity/sonar model with the web_search tool. SonarPro and
// SonarReasoningPro select the "fast" and "low" effort presets, which
// Perplexity names as their replacements and which search the web by default.
// The preset sets the reasoning level, so these types take no reasoning field.

// SonarReasoningPro runs as the Agent API "low" effort preset.
type SonarReasoningPro struct {
	StructuredOutput map[string]any
	// MaxOutputTokens caps the answer, reasoning included. Perplexity allows
	// up to 128,000 per generation when it is unset.
	MaxOutputTokens int
}

func (s SonarReasoningPro) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000002
}

func (s SonarReasoningPro) GetName() string {
	return "sonar-reasoning-pro"
}

func (s SonarReasoningPro) GetProvider() string {
	return PerplexityProvider
}

var _ Model = new(SonarReasoningPro)

// Deprecated: sonar-reasoning was removed from the Perplexity API on December 15, 2025.
// It now runs as the Agent API "low" effort preset, the same as SonarReasoningPro.
// Use SonarReasoningPro instead.
type SonarReasoning struct {
	StructuredOutput map[string]any
	// MaxOutputTokens caps the answer, reasoning included. Perplexity allows
	// up to 128,000 per generation when it is unset.
	MaxOutputTokens int
}

func (s SonarReasoning) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000001
}

func (s SonarReasoning) GetName() string {
	return "sonar-reasoning"
}

func (s SonarReasoning) GetProvider() string {
	return PerplexityProvider
}

var _ Model = new(SonarReasoning)

// SonarPro runs as the Agent API "fast" effort preset.
type SonarPro struct {
	StructuredOutput map[string]any
	// MaxOutputTokens caps the answer, reasoning included. Perplexity allows
	// up to 128,000 per generation when it is unset.
	MaxOutputTokens int
}

func (s SonarPro) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (s SonarPro) GetName() string {
	return "sonar-pro"
}

func (s SonarPro) GetProvider() string {
	return PerplexityProvider
}

var _ Model = new(SonarPro)

// Sonar runs as the perplexity/sonar model with the web_search tool.
type Sonar struct {
	StructuredOutput map[string]any
	// MaxOutputTokens caps the answer, reasoning included. Perplexity allows
	// up to 128,000 per generation when it is unset.
	MaxOutputTokens int
}

func (s Sonar) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000001
}

func (s Sonar) GetName() string {
	return "sonar"
}

func (s Sonar) GetProvider() string {
	return PerplexityProvider
}

var _ Model = new(Sonar)
