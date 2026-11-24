package models

const AnthropicProvider = "anthropic"

const (
	// Deprecated: Claude 3 Opus was retired on January 5, 2026. Requests to this model will fail.
	AnthropicClaude3OpusAlias = "claude-3-opus-20240229"
	// Deprecated: Claude 3.5 Sonnet was retired on October 28, 2025. Requests to this model will fail.
	AnthropicClaude35SonnetAlias = "claude-3-5-sonnet-20241022"
	// Deprecated: Claude 3.5 Haiku was retired on February 19, 2026. Requests to this model will fail.
	// Use Claude45Haiku (claude-haiku-4-5) as a replacement.
	AnthropicClaude35HaikuAlias = "claude-3-5-haiku-20241022"
	// Deprecated: Claude 3.7 Sonnet was retired on February 19, 2026. Requests to this model will fail.
	// Use Claude46Sonnet (claude-sonnet-4-6) as a replacement.
	AnthropicClaude37SonnetAlias = "claude-3-7-sonnet-20250219"
	// Deprecated: Claude Sonnet 4 was retired on June 15, 2026. Requests to this model will fail.
	// Use Claude46Sonnet (claude-sonnet-4-6) as a replacement.
	AnthropicClaude4SonnetAlias = "claude-sonnet-4-20250514"
	// Deprecated: Claude Opus 4 was retired on June 15, 2026. Requests to this model will fail.
	// Use Claude48Opus (claude-opus-4-8) as a replacement.
	AnthropicClaude4OpusAlias    = "claude-opus-4-20250514"
	AnthropicClaude45HaikuAlias  = "claude-haiku-4-5"
	AnthropicClaude45SonnetAlias = "claude-sonnet-4-5-20250929"
	AnthropicClaude45OpusAlias   = "claude-opus-4-5-20251101"
	AnthropicClaude46OpusAlias   = "claude-opus-4-6"
	AnthropicClaude46SonnetAlias = "claude-sonnet-4-6"
	AnthropicClaude47OpusAlias   = "claude-opus-4-7"
	AnthropicClaude48OpusAlias   = "claude-opus-4-8"
	AnthropicClaude5OpusAlias    = "claude-opus-5"
	AnthropicClaude5SonnetAlias  = "claude-sonnet-5"
	AnthropicClaudeFable5Alias   = "claude-fable-5"
	AnthropicClaude55OpusAlias   = "claude-opus-5-5"
	AnthropicClaudeFable51Alias  = "claude-fable-5-1"
)

type (
	AnthropicImageType string
	AnthropicPdf       string
)

// AnthropicImage is one base64-encoded image.
type AnthropicImage struct {
	MediaType AnthropicImageType
	Data      string
}

// AnthropicThinking is the thinking mode of Claude 4.6 and later models.
type AnthropicThinking string

const (
	// AnthropicThinkingAdaptive lets the model decide when and how much to
	// think, guided by Effort.
	AnthropicThinkingAdaptive AnthropicThinking = "adaptive"
	// AnthropicThinkingDisabled turns thinking off on models that allow it.
	AnthropicThinkingDisabled AnthropicThinking = "disabled"
)

// AnthropicParams is what the Anthropic provider sends for a model.
type AnthropicParams struct {
	// ImageFile maps a media type to base64 data. A "#" suffix on the key
	// (for example "image/png#2") is stripped, so several images of one type
	// fit. Images are sent in key order after Images.
	ImageFile        map[AnthropicImageType]string
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens is max_tokens. Zero sends 4096.
	MaxOutputTokens int
	Effort          ReasoningEffort
	Thinking        AnthropicThinking
}

// AnthropicModel is implemented by every Claude model type.
type AnthropicModel interface {
	Model
	GetAnthropicParams() AnthropicParams
}

// AnthropicThinkingModel is implemented by Claude 4.6 and later, which think
// adaptively and take an effort level.
type AnthropicThinkingModel interface {
	AnthropicModel
	ReasoningModel
	// CanDisableThinking reports whether thinking can be turned off at the
	// given effort. An empty effort means the model default.
	CanDisableThinking(effort ReasoningEffort) bool
}

const (
	AnthropicImageJpeg AnthropicImageType = "image/jpeg"
	AnthropicImagePng  AnthropicImageType = "image/png"
	AnthropicImageGif  AnthropicImageType = "image/gif"
	AnthropicImageWebp AnthropicImageType = "image/webp"
)

type Claude3Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude3Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000015
}

func (c Claude3Opus) GetName() string {
	return AnthropicClaude3OpusAlias
}

func (c Claude3Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude3Opus)
var _ AnthropicModel = new(Claude3Opus)

func (c Claude3Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude35Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude35Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (c Claude35Sonnet) GetName() string {
	return AnthropicClaude35SonnetAlias
}

func (c Claude35Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude35Sonnet)
var _ AnthropicModel = new(Claude35Sonnet)

func (c Claude35Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude35Haiku struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude35Haiku) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000008
}

func (c Claude35Haiku) GetName() string {
	return AnthropicClaude35HaikuAlias
}

func (c Claude35Haiku) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude35Haiku)
var _ AnthropicModel = new(Claude35Haiku)

func (c Claude35Haiku) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude37Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude37Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (c Claude37Sonnet) GetName() string {
	return AnthropicClaude37SonnetAlias
}

func (c Claude37Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude37Sonnet)
var _ AnthropicModel = new(Claude37Sonnet)

func (c Claude37Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

// Deprecated: Claude Sonnet 4 was retired on June 15, 2026. Requests to this model will fail.
// Use Claude46Sonnet (claude-sonnet-4-6) as a replacement.
type Claude4Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude4Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (c Claude4Sonnet) GetName() string {
	return AnthropicClaude4SonnetAlias
}

func (c Claude4Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude4Sonnet)
var _ AnthropicModel = new(Claude4Sonnet)

func (c Claude4Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

// Deprecated: Claude Opus 4 was retired on June 15, 2026. Requests to this model will fail.
// Use Claude48Opus (claude-opus-4-8) as a replacement.
type Claude4Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude4Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000015
}

func (c Claude4Opus) GetName() string {
	return AnthropicClaude4OpusAlias
}

func (c Claude4Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude4Opus)
var _ AnthropicModel = new(Claude4Opus)

func (c Claude4Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude45Haiku struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude45Haiku) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000001
}

func (c Claude45Haiku) GetName() string {
	return AnthropicClaude45HaikuAlias
}

func (c Claude45Haiku) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude45Haiku)
var _ AnthropicModel = new(Claude45Haiku)

func (c Claude45Haiku) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude45Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
}

func (c Claude45Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (c Claude45Sonnet) GetName() string {
	return AnthropicClaude45SonnetAlias
}

func (c Claude45Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude45Sonnet)
var _ AnthropicModel = new(Claude45Sonnet)

func (c Claude45Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
	}
}

type Claude45Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
}

func (c Claude45Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000005
}

func (c Claude45Opus) GetInputCostPer1M() float64 {
	return 5.0
}

func (c Claude45Opus) GetOutputCostPer1M() float64 {
	return 25.0
}

func (c Claude45Opus) GetName() string {
	return AnthropicClaude45OpusAlias
}

func (c Claude45Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude45Opus)
var _ AnthropicModel = new(Claude45Opus)
var _ ReasoningModel = new(Claude45Opus)

func (c Claude45Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		Effort:           c.Effort,
	}
}

func (c Claude45Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh}
}

func (c Claude45Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

var _ CostBreakdown = new(Claude45Opus)

type Claude46Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// Deprecated: the 1M token context window is generally available and
	// always on, so ExtendedContext has no effect.
	ExtendedContext bool
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude46Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000005
}

func (c Claude46Opus) GetInputCostPer1M() float64 {
	return 5.0
}

func (c Claude46Opus) GetOutputCostPer1M() float64 {
	return 25.0
}

func (c Claude46Opus) GetName() string {
	return AnthropicClaude46OpusAlias
}

func (c Claude46Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude46Opus)
var _ AnthropicModel = new(Claude46Opus)
var _ AnthropicThinkingModel = new(Claude46Opus)

func (c Claude46Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude46Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningMax}
}

func (c Claude46Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude46Opus) CanDisableThinking(_ ReasoningEffort) bool {
	return true
}

var _ CostBreakdown = new(Claude46Opus)

type Claude46Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// Deprecated: the 1M token context window is generally available and
	// always on, so ExtendedContext has no effect.
	ExtendedContext bool
	// MaxOutputTokens sets the maximum output tokens (up to 64K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude46Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000003
}

func (c Claude46Sonnet) GetInputCostPer1M() float64 {
	return 3.0
}

func (c Claude46Sonnet) GetOutputCostPer1M() float64 {
	return 15.0
}

func (c Claude46Sonnet) GetName() string {
	return AnthropicClaude46SonnetAlias
}

func (c Claude46Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude46Sonnet)
var _ AnthropicModel = new(Claude46Sonnet)
var _ AnthropicThinkingModel = new(Claude46Sonnet)

func (c Claude46Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude46Sonnet) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningMax}
}

func (c Claude46Sonnet) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude46Sonnet) CanDisableThinking(_ ReasoningEffort) bool {
	return true
}

var _ CostBreakdown = new(Claude46Sonnet)

type Claude47Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude47Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000005
}

func (c Claude47Opus) GetInputCostPer1M() float64 {
	return 5.0
}

func (c Claude47Opus) GetOutputCostPer1M() float64 {
	return 25.0
}

func (c Claude47Opus) GetName() string {
	return AnthropicClaude47OpusAlias
}

func (c Claude47Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude47Opus)
var _ AnthropicModel = new(Claude47Opus)
var _ AnthropicThinkingModel = new(Claude47Opus)

func (c Claude47Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude47Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c Claude47Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude47Opus) CanDisableThinking(_ ReasoningEffort) bool {
	return true
}

var _ CostBreakdown = new(Claude47Opus)

type Claude48Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude48Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000005
}

func (c Claude48Opus) GetInputCostPer1M() float64 {
	return 5.0
}

func (c Claude48Opus) GetOutputCostPer1M() float64 {
	return 25.0
}

func (c Claude48Opus) GetName() string {
	return AnthropicClaude48OpusAlias
}

func (c Claude48Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude48Opus)
var _ AnthropicModel = new(Claude48Opus)
var _ AnthropicThinkingModel = new(Claude48Opus)

func (c Claude48Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude48Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c Claude48Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude48Opus) CanDisableThinking(_ ReasoningEffort) bool {
	return true
}

var _ CostBreakdown = new(Claude48Opus)

type Claude5Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude5Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000005
}

func (c Claude5Opus) GetInputCostPer1M() float64 {
	return 5.0
}

func (c Claude5Opus) GetOutputCostPer1M() float64 {
	return 25.0
}

func (c Claude5Opus) GetName() string {
	return AnthropicClaude5OpusAlias
}

func (c Claude5Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude5Opus)
var _ AnthropicModel = new(Claude5Opus)
var _ AnthropicThinkingModel = new(Claude5Opus)

func (c Claude5Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude5Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c Claude5Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude5Opus) CanDisableThinking(effort ReasoningEffort) bool {
	return effort != ReasoningXHigh && effort != ReasoningMax
}

var _ CostBreakdown = new(Claude5Opus)

type Claude5Sonnet struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude5Sonnet) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000002
}

func (c Claude5Sonnet) GetInputCostPer1M() float64 {
	return 2.0
}

func (c Claude5Sonnet) GetOutputCostPer1M() float64 {
	return 10.0
}

func (c Claude5Sonnet) GetName() string {
	return AnthropicClaude5SonnetAlias
}

func (c Claude5Sonnet) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude5Sonnet)
var _ AnthropicModel = new(Claude5Sonnet)
var _ AnthropicThinkingModel = new(Claude5Sonnet)

func (c Claude5Sonnet) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude5Sonnet) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c Claude5Sonnet) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c Claude5Sonnet) CanDisableThinking(_ ReasoningEffort) bool {
	return true
}

var _ CostBreakdown = new(Claude5Sonnet)

// ClaudeFable5 requires the organization to have 30-day data retention;
// requests from zero-data-retention organizations are rejected by Anthropic.
// It always thinks. Thinking cannot be disabled.
type ClaudeFable5 struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c ClaudeFable5) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00001
}

func (c ClaudeFable5) GetInputCostPer1M() float64 {
	return 10.0
}

func (c ClaudeFable5) GetOutputCostPer1M() float64 {
	return 50.0
}

func (c ClaudeFable5) GetName() string {
	return AnthropicClaudeFable5Alias
}

func (c ClaudeFable5) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(ClaudeFable5)
var _ AnthropicModel = new(ClaudeFable5)
var _ AnthropicThinkingModel = new(ClaudeFable5)

func (c ClaudeFable5) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c ClaudeFable5) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c ClaudeFable5) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c ClaudeFable5) CanDisableThinking(_ ReasoningEffort) bool {
	return false
}

var _ CostBreakdown = new(ClaudeFable5)

// Claude55Opus always thinks. Thinking counts toward MaxOutputTokens and
// cannot be disabled.
type Claude55Opus struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c Claude55Opus) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000004
}

func (c Claude55Opus) GetInputCostPer1M() float64 {
	return 4.0
}

func (c Claude55Opus) GetOutputCostPer1M() float64 {
	return 20.0
}

func (c Claude55Opus) GetName() string {
	return AnthropicClaude55OpusAlias
}

func (c Claude55Opus) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(Claude55Opus)
var _ AnthropicModel = new(Claude55Opus)
var _ AnthropicThinkingModel = new(Claude55Opus)

func (c Claude55Opus) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c Claude55Opus) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c Claude55Opus) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningMedium
}

func (c Claude55Opus) CanDisableThinking(_ ReasoningEffort) bool {
	return false
}

var _ CostBreakdown = new(Claude55Opus)

// ClaudeFable51 requires the organization to have 30-day data retention;
// requests from zero-data-retention organizations are rejected by Anthropic.
// It always thinks. Thinking counts toward MaxOutputTokens and cannot be
// disabled.
type ClaudeFable51 struct {
	ImageFile map[AnthropicImageType]string
	// Images are sent in order, before PdfFiles and the user message. Use it
	// for several images of the same media type.
	Images           []AnthropicImage
	PdfFiles         []AnthropicPdf
	StructuredOutput map[string]any
	// MaxOutputTokens sets the maximum output tokens (up to 128K).
	// Defaults to 4096 when zero.
	MaxOutputTokens int
	// Effort is sent as output_config.effort. Empty leaves the model default
	// (see DefaultReasoningEffort). A level the model does not list is dropped.
	Effort ReasoningEffort
	// Thinking sets the thinking mode. Empty omits it, unless the request
	// sets IncludeThoughts. Disabled is dropped where the model cannot turn
	// thinking off.
	Thinking AnthropicThinking
}

func (c ClaudeFable51) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00001
}

func (c ClaudeFable51) GetInputCostPer1M() float64 {
	return 10.0
}

func (c ClaudeFable51) GetOutputCostPer1M() float64 {
	return 50.0
}

func (c ClaudeFable51) GetName() string {
	return AnthropicClaudeFable51Alias
}

func (c ClaudeFable51) GetProvider() string {
	return AnthropicProvider
}

var _ Model = new(ClaudeFable51)
var _ AnthropicModel = new(ClaudeFable51)
var _ AnthropicThinkingModel = new(ClaudeFable51)

func (c ClaudeFable51) GetAnthropicParams() AnthropicParams {
	return AnthropicParams{ //nolint:staticcheck // explicit fields keep model and params independent
		ImageFile:        c.ImageFile,
		Images:           c.Images,
		PdfFiles:         c.PdfFiles,
		StructuredOutput: c.StructuredOutput,
		MaxOutputTokens:  c.MaxOutputTokens,
		Effort:           c.Effort,
		Thinking:         c.Thinking,
	}
}

func (c ClaudeFable51) ReasoningEfforts() []ReasoningEffort {
	return []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
}

func (c ClaudeFable51) DefaultReasoningEffort() ReasoningEffort {
	return ReasoningHigh
}

func (c ClaudeFable51) CanDisableThinking(_ ReasoningEffort) bool {
	return false
}

var _ CostBreakdown = new(ClaudeFable51)
