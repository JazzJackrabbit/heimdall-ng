package models

// ReasoningEffort is how much a model reasons before it answers. Providers
// send it as reasoning.effort (OpenAI, xAI, Perplexity, OpenRouter),
// output_config.effort (Anthropic) or reasoning_effort (ai&). Each model
// accepts its own subset, listed by its ReasoningEfforts method.
type ReasoningEffort string

const (
	ReasoningNone    ReasoningEffort = "none"
	ReasoningMinimal ReasoningEffort = "minimal"
	ReasoningLow     ReasoningEffort = "low"
	ReasoningMedium  ReasoningEffort = "medium"
	ReasoningHigh    ReasoningEffort = "high"
	ReasoningXHigh   ReasoningEffort = "xhigh"
	ReasoningMax     ReasoningEffort = "max"
)

// ReasoningModel is implemented by model types that take a reasoning effort.
type ReasoningModel interface {
	Model
	// ReasoningEfforts lists the effort values the model accepts.
	ReasoningEfforts() []ReasoningEffort
	// DefaultReasoningEffort is the level the provider applies when none is
	// sent.
	DefaultReasoningEffort() ReasoningEffort
}

// AcceptsReasoningEffort reports whether effort is one of the levels m lists.
func AcceptsReasoningEffort(m ReasoningModel, effort ReasoningEffort) bool {
	for _, e := range m.ReasoningEfforts() {
		if e == effort {
			return true
		}
	}
	return false
}
