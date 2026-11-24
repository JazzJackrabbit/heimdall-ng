package models

const GoogleProvider = "google"

const (
	// NOTE: Gemini 1.5 models (gemini-1.5-flash-002, gemini-1.5-pro-002) have been retired by Google as of 2025

	// Deprecated: gemini-2.0-flash-001 has been shut down by Google. Requests to this model will fail.
	// Use Gemini25FlashModel (gemini-2.5-flash) as a replacement.
	Gemini20FlashModel = "gemini-2.0-flash-001"
	// Deprecated: gemini-2.0-flash-lite-001 has been shut down by Google. Requests to this model will fail.
	// Use Gemini25FlashLiteModel (gemini-2.5-flash-lite) as a replacement.
	Gemini20FlashLiteModel  = "gemini-2.0-flash-lite-001"
	Gemini25FlashModel      = "gemini-2.5-flash"
	Gemini25FlashLiteModel  = "gemini-2.5-flash-lite"
	Gemini25ProModel        = "gemini-2.5-pro"
	Gemini25FlashImageModel = "gemini-2.5-flash-image"
	// Deprecated: gemini-3-pro-preview has been shut down by Google. Requests to this model will fail.
	// Use Gemini31ProModel (gemini-3.1-pro-preview) as a replacement.
	Gemini3ProModel = "gemini-3-pro-preview"
	// Deprecated: gemini-3-pro-image-preview was shut down by Google on June 25, 2026. Requests to this model will fail.
	// Use Gemini3ProImageModel (gemini-3-pro-image) as a replacement.
	Gemini3ProImagePreviewModel = "gemini-3-pro-image-preview"
	Gemini3ProImageModel        = "gemini-3-pro-image"
	Gemini3FlashModel           = "gemini-3-flash-preview"
	Gemini31ProModel            = "gemini-3.1-pro-preview"
	Gemini31FlashLiteModel      = "gemini-3.1-flash-lite"
	Gemini31FlashImageModel     = "gemini-3.1-flash-image"
	Gemini35FlashModel          = "gemini-3.5-flash"
	Gemini35FlashLiteModel      = "gemini-3.5-flash-lite"
	Gemini36FlashModel          = "gemini-3.6-flash"
	Gemini37FlashModel          = "gemini-3.7-flash"
	Gemini38FlashModel          = "gemini-3.8-flash"
)

// ThinkBudget is the thinking setting of Gemini 2.x model types. It is sent as
// the matching ThinkingLevel (see Level).
type ThinkBudget string

const (
	HighThinkBudget   ThinkBudget = "thinking_budget.high"
	MediumThinkBudget ThinkBudget = "thinking_budget.medium"
	LowThinkBudget    ThinkBudget = "thinking_budget.low"
)

// ThinkingLevel is how much a Gemini model thinks before it answers, sent as
// generation_config.thinking_level. Support varies by model: Gemini 3.6 Flash
// and Flash-Lite accept minimal through high, Gemini 3.8 Flash accepts low,
// medium and high, and Gemini 3 Pro models accept low and high. A level the
// model does not accept is rejected with a 400.
type ThinkingLevel string

const (
	// MinimalThinkingLevel is accepted by Gemini 3.6 Flash and Flash-Lite.
	MinimalThinkingLevel ThinkingLevel = "minimal"
	LowThinkingLevel     ThinkingLevel = "low"
	// MediumThinkingLevel is accepted by Gemini 3.5 Flash and later Flash models.
	MediumThinkingLevel ThinkingLevel = "medium"
	HighThinkingLevel   ThinkingLevel = "high"
	// XHighThinkingLevel is accepted by the Gemini 4 models that list it.
	XHighThinkingLevel ThinkingLevel = "xhigh"
)

// Level maps a Gemini 2.x thinking budget onto the thinking level the
// Interactions API takes. thinkingBudget is deprecated and is never sent.
func (b ThinkBudget) Level() ThinkingLevel {
	switch b {
	case HighThinkBudget:
		return HighThinkingLevel
	case MediumThinkBudget:
		return MediumThinkingLevel
	case LowThinkBudget:
		return LowThinkingLevel
	default:
		return ""
	}
}

type MediaResolution string

const (
	HighMediaResolution   MediaResolution = "high"
	MediumMediaResolution MediaResolution = "medium"
	LowMediaResolution    MediaResolution = "low"
)

// GoogleTool lists tools by name, each with its configuration. The Interactions
// API receives each entry as {"type": name, ...configuration}, so
// GoogleSearchTool is sent as {"type": "google_search"}.
type GoogleTool []map[string]map[string]any

var GoogleSearchTool = map[string]map[string]any{
	"google_search": {},
}

type DynamicRetrievalConf struct {
	Mode             string `json:"mode"`
	DynamicThreshold int64  `json:"dynamic_threshold"`
}

var GoogleSearchRetrievalTool = map[string]map[string]any{
	"google_search_retrieval": {
		"dynamic_retrieval_config": DynamicRetrievalConf{
			Mode:             "MODE_DYNAMIC",
			DynamicThreshold: 1,
		},
	},
}

type GoogleImagePayload struct {
	MimeType string
	// Data can be either a base64 encoded payload or a file_uri.
	// If you pass a base64 encoded image you must omit the `data:image/<type>;base64,` part
	Data string
}

type GoogleFilePayload struct {
	MimeType string
	// Data can be either a base64 encoded payload or a file_uri.
	// If you pass a base64 encoded file you must omit the `data:<mimetype>;base64,` part
	Data string
}

type (
	// GooglePdf represents a PDF input, either as a URI or base64 data
	// The string can be either:
	// - A file URI (starts with "https://")
	// - Base64 encoded PDF data (with or without the data:application/pdf;base64, prefix)
	GooglePdf string
)

// NOTE: Gemini15Pro and Gemini15Flash types have been removed as these models were retired by Google in 2025

// Deprecated: gemini-2.0-flash-001 has been shut down by Google. Requests to this model will fail.
// Use Gemini25FlashPreview (gemini-2.5-flash) as a replacement.
type Gemini20Flash struct {
	Tools GoogleTool
	// StructuredOutput represents a subset of the OpenAPI 3.0 Schema Object. Refer to gemini documentation for complete and up-to-date information. An example structure could be:
	//
	// 	var schemaGoogle = map[string]any{
	// 		"type": "object",
	// 		"properties": map[string]any{
	// 			"final_answer": map[string]any{"type": "string"},
	// 			"valuation": map[string]any{
	// 				"type": "number",
	// 			},
	// 		},
	// 	}
	StructuredOutput map[string]any
	// PdfFiles accepts one or more PDFs, either URIs or base64 data
	PdfFiles  []GooglePdf
	ImageFile []GoogleImagePayload
	// Files accepts any file type with URI and mime type
	Files    []GoogleFilePayload
	Thinking ThinkBudget
}

func (g Gemini20Flash) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000001
}

func (g Gemini20Flash) GetName() string {
	return Gemini20FlashModel
}

func (g Gemini20Flash) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini20Flash)

// Deprecated: gemini-2.0-flash-lite-001 has been shut down by Google. Requests to this model will fail.
// Use Gemini25FlashLite (gemini-2.5-flash-lite) as a replacement.
type Gemini20FlashLite struct {
	Tools GoogleTool
	// StructuredOutput represents a subset of the OpenAPI 3.0 Schema Object. Refer to gemini documentation for complete and up-to-date information. An example structure could be:
	//
	// 	var schemaGoogle = map[string]any{
	// 		"type": "object",
	// 		"properties": map[string]any{
	// 			"final_answer": map[string]any{"type": "string"},
	// 			"valuation": map[string]any{
	// 				"type": "number",
	// 			},
	// 		},
	// 	}
	StructuredOutput map[string]any
	// PdfFiles accepts one or more PDFs, either URIs or base64 data
	PdfFiles  []GooglePdf
	ImageFile []GoogleImagePayload
	// Files accepts any file type with URI and mime type
	Files    []GoogleFilePayload
	Thinking ThinkBudget
}

func (g Gemini20FlashLite) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000000075
}

func (g Gemini20FlashLite) GetName() string {
	return Gemini20FlashLiteModel
}

func (g Gemini20FlashLite) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini20FlashLite)

type Gemini25FlashPreview struct {
	Tools GoogleTool
	// StructuredOutput represents a subset of the OpenAPI 3.0 Schema Object. Refer to gemini documentation for complete and up-to-date information. An example structure could be:
	//
	// 	var schemaGoogle = map[string]any{
	// 		"type": "object",
	// 		"properties": map[string]any{
	// 			"final_answer": map[string]any{"type": "string"},
	// 			"valuation": map[string]any{
	// 				"type": "number",
	// 			},
	// 		},
	// 	}
	StructuredOutput map[string]any
	// PdfFiles accepts one or more PDFs, either URIs or base64 data
	PdfFiles  []GooglePdf
	ImageFile []GoogleImagePayload
	// Files accepts any file type with URI and mime type
	Files    []GoogleFilePayload
	Thinking ThinkBudget
}

func (g Gemini25FlashPreview) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000003
}

func (g Gemini25FlashPreview) GetName() string {
	return Gemini25FlashModel
}

func (g Gemini25FlashPreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini25FlashPreview)

type Gemini25FlashLite struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	Thinking         ThinkBudget
}

func (g Gemini25FlashLite) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000000075
}

func (g Gemini25FlashLite) GetInputCostPer1M() float64 {
	return 0.075
}

func (g Gemini25FlashLite) GetOutputCostPer1M() float64 {
	return 0.30
}

func (g Gemini25FlashLite) GetName() string {
	return Gemini25FlashLiteModel
}

func (g Gemini25FlashLite) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini25FlashLite)
var _ CostBreakdown = new(Gemini25FlashLite)

type Gemini25ProPreview struct {
	Tools GoogleTool
	// StructuredOutput represents a subset of the OpenAPI 3.0 Schema Object. Refer to gemini documentation for complete and up-to-date information. An example structure could be:
	//
	// 	var schemaGoogle = map[string]any{
	// 		"type": "object",
	// 		"properties": map[string]any{
	// 			"final_answer": map[string]any{"type": "string"},
	// 			"valuation": map[string]any{
	// 				"type": "number",
	// 			},
	// 		},
	// 	}
	StructuredOutput map[string]any
	// PdfFiles accepts one or more PDFs, either URIs or base64 data
	PdfFiles  []GooglePdf
	ImageFile []GoogleImagePayload
	// Files accepts any file type with URI and mime type
	Files    []GoogleFilePayload
	Thinking ThinkBudget
}

func (g Gemini25ProPreview) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00000125
}

func (g Gemini25ProPreview) GetName() string {
	return Gemini25ProModel
}

func (g Gemini25ProPreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini25ProPreview)

// AspectRatio represents the supported aspect ratios for image generation
type AspectRatio string

const (
	AspectRatio1x1  AspectRatio = "1:1"
	AspectRatio3x4  AspectRatio = "3:4"
	AspectRatio4x3  AspectRatio = "4:3"
	AspectRatio9x16 AspectRatio = "9:16"
	AspectRatio16x9 AspectRatio = "16:9"
)

// PersonGeneration controls whether images can contain people
type PersonGeneration string

const (
	PersonGenerationDontAllow  PersonGeneration = "dont_allow"
	PersonGenerationAllowAdult PersonGeneration = "allow_adult"
	PersonGenerationAllowAll   PersonGeneration = "allow_all"
)

// Gemini25FlashImage represents the Gemini 2.5 Flash image generation model
// This model generates images conversationally within the chat interface
// Scheduled for shutdown by Google on October 2, 2026. Use gemini-3.1-flash-image as a replacement.
type Gemini25FlashImage struct {
	// NumberOfImages specifies how many images to generate (1-4)
	NumberOfImages int
	// AspectRatio specifies the image aspect ratio
	AspectRatio AspectRatio
	// ImageFile accepts input images for image-to-image generation or reference
	ImageFile []GoogleImagePayload
	// PdfFiles accepts one or more PDFs, either URIs or base64 data
	PdfFiles []GooglePdf
	// Files accepts any file type with URI and mime type
	Files []GoogleFilePayload
}

func (g Gemini25FlashImage) EstimateCost(text string) float64 {
	// Gemini 2.5 Flash Image: $30.00 per 1M output tokens
	// Each image = 1290 output tokens = $0.039 per image
	numImages := g.NumberOfImages
	if numImages == 0 {
		numImages = 1
	}
	return float64(numImages) * 0.039
}

func (g Gemini25FlashImage) GetInputCostPer1M() float64 {
	// Official pricing: https://ai.google.dev/gemini-api/docs/pricing
	return 0.30
}

func (g Gemini25FlashImage) GetOutputCostPer1M() float64 {
	// Official pricing: $0.039 per image = 1290 tokens = $30.23 per 1M tokens
	return 30.23
}

func (g Gemini25FlashImage) GetName() string {
	return Gemini25FlashImageModel
}

func (g Gemini25FlashImage) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini25FlashImage)
var _ CostBreakdown = new(Gemini25FlashImage)

// Deprecated: gemini-3-pro-preview was shut down on March 9, 2026. Requests to this model will fail.
// Use Gemini31ProPreview (gemini-3.1-pro-preview) as a replacement.
type Gemini3ProPreview struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini3ProPreview) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000002
}

func (g Gemini3ProPreview) GetInputCostPer1M() float64 {
	return 2.0
}

func (g Gemini3ProPreview) GetOutputCostPer1M() float64 {
	return 12.0
}

func (g Gemini3ProPreview) GetName() string {
	return Gemini3ProModel
}

func (g Gemini3ProPreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini3ProPreview)
var _ CostBreakdown = new(Gemini3ProPreview)

// Deprecated: gemini-3-pro-image-preview was shut down by Google on June 25, 2026. Requests to this model will fail.
// Use Gemini3ProImage (gemini-3-pro-image) as a replacement.
type Gemini3ProImagePreview struct {
	NumberOfImages  int
	AspectRatio     AspectRatio
	ImageFile       []GoogleImagePayload
	PdfFiles        []GooglePdf
	Files           []GoogleFilePayload
	ThinkingLevel   ThinkingLevel
	MediaResolution MediaResolution
}

func (g Gemini3ProImagePreview) EstimateCost(text string) float64 {
	numImages := g.NumberOfImages
	if numImages == 0 {
		numImages = 1
	}
	return float64(numImages) * 0.134
}

func (g Gemini3ProImagePreview) GetInputCostPer1M() float64 {
	return 2.0
}

func (g Gemini3ProImagePreview) GetOutputCostPer1M() float64 {
	return 30.0
}

func (g Gemini3ProImagePreview) GetName() string {
	return Gemini3ProImagePreviewModel
}

func (g Gemini3ProImagePreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini3ProImagePreview)
var _ CostBreakdown = new(Gemini3ProImagePreview)

type Gemini3FlashPreview struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini3FlashPreview) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000005
}

func (g Gemini3FlashPreview) GetInputCostPer1M() float64 {
	return 0.50
}

func (g Gemini3FlashPreview) GetOutputCostPer1M() float64 {
	return 3.0
}

func (g Gemini3FlashPreview) GetName() string {
	return Gemini3FlashModel
}

func (g Gemini3FlashPreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini3FlashPreview)
var _ CostBreakdown = new(Gemini3FlashPreview)

type Gemini31ProPreview struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini31ProPreview) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.000002
}

func (g Gemini31ProPreview) GetInputCostPer1M() float64 {
	return 2.0
}

func (g Gemini31ProPreview) GetOutputCostPer1M() float64 {
	return 12.0
}

func (g Gemini31ProPreview) GetName() string {
	return Gemini31ProModel
}

func (g Gemini31ProPreview) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini31ProPreview)
var _ CostBreakdown = new(Gemini31ProPreview)

// Scheduled for shutdown by Google on May 7, 2027. Use gemini-3.5-flash-lite as a replacement.
type Gemini31FlashLite struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini31FlashLite) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00000025
}

func (g Gemini31FlashLite) GetInputCostPer1M() float64 {
	return 0.25
}

func (g Gemini31FlashLite) GetOutputCostPer1M() float64 {
	return 1.50
}

func (g Gemini31FlashLite) GetName() string {
	return Gemini31FlashLiteModel
}

func (g Gemini31FlashLite) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini31FlashLite)
var _ CostBreakdown = new(Gemini31FlashLite)

type Gemini35Flash struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini35Flash) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000015
}

func (g Gemini35Flash) GetInputCostPer1M() float64 {
	return 1.50
}

func (g Gemini35Flash) GetOutputCostPer1M() float64 {
	return 9.0
}

func (g Gemini35Flash) GetName() string {
	return Gemini35FlashModel
}

func (g Gemini35Flash) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini35Flash)
var _ CostBreakdown = new(Gemini35Flash)

type Gemini35FlashLite struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

func (g Gemini35FlashLite) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.0000003
}

func (g Gemini35FlashLite) GetInputCostPer1M() float64 {
	return 0.30
}

func (g Gemini35FlashLite) GetOutputCostPer1M() float64 {
	return 2.50
}

func (g Gemini35FlashLite) GetName() string {
	return Gemini35FlashLiteModel
}

func (g Gemini35FlashLite) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini35FlashLite)
var _ CostBreakdown = new(Gemini35FlashLite)

type Gemini36Flash struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

// Gemini 3.6 Flash is priced at $0.75/$3.75 per 1M input/output tokens through
// December 31, 2026. Google's published price returns to $1.50/$7.50 on January 1, 2027.
func (g Gemini36Flash) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00000075
}

func (g Gemini36Flash) GetInputCostPer1M() float64 {
	return 0.75
}

func (g Gemini36Flash) GetOutputCostPer1M() float64 {
	return 3.75
}

func (g Gemini36Flash) GetName() string {
	return Gemini36FlashModel
}

func (g Gemini36Flash) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini36Flash)
var _ CostBreakdown = new(Gemini36Flash)

type Gemini37Flash struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

// Gemini 3.7 Flash is priced at $0.75/$3.75 per 1M input/output tokens through
// December 31, 2026. Google's published price returns to $1.50/$7.50 on January 1, 2027.
func (g Gemini37Flash) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00000075
}

func (g Gemini37Flash) GetInputCostPer1M() float64 {
	return 0.75
}

func (g Gemini37Flash) GetOutputCostPer1M() float64 {
	return 3.75
}

func (g Gemini37Flash) GetName() string {
	return Gemini37FlashModel
}

func (g Gemini37Flash) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini37Flash)
var _ CostBreakdown = new(Gemini37Flash)

type Gemini38Flash struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
}

// Gemini 3.8 Flash is priced at $0.75/$3.75 per 1M input/output tokens through
// December 31, 2026. Google's published price returns to $1.50/$7.50 on January 1, 2027.
func (g Gemini38Flash) EstimateCost(text string) float64 {
	return (float64(len(text)) / 4) * 0.00000075
}

func (g Gemini38Flash) GetInputCostPer1M() float64 {
	return 0.75
}

func (g Gemini38Flash) GetOutputCostPer1M() float64 {
	return 3.75
}

func (g Gemini38Flash) GetName() string {
	return Gemini38FlashModel
}

func (g Gemini38Flash) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini38Flash)
var _ CostBreakdown = new(Gemini38Flash)

type Gemini3ProImage struct {
	NumberOfImages  int
	AspectRatio     AspectRatio
	ImageFile       []GoogleImagePayload
	PdfFiles        []GooglePdf
	Files           []GoogleFilePayload
	ThinkingLevel   ThinkingLevel
	MediaResolution MediaResolution
}

func (g Gemini3ProImage) EstimateCost(text string) float64 {
	// 1K/2K image = $0.134 at $120 per 1M output tokens
	numImages := g.NumberOfImages
	if numImages == 0 {
		numImages = 1
	}
	return float64(numImages) * 0.134
}

func (g Gemini3ProImage) GetInputCostPer1M() float64 {
	return 2.0
}

func (g Gemini3ProImage) GetOutputCostPer1M() float64 {
	return 120.0
}

func (g Gemini3ProImage) GetName() string {
	return Gemini3ProImageModel
}

func (g Gemini3ProImage) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini3ProImage)
var _ CostBreakdown = new(Gemini3ProImage)

type Gemini31FlashImage struct {
	NumberOfImages int
	AspectRatio    AspectRatio
	ImageFile      []GoogleImagePayload
	PdfFiles       []GooglePdf
	Files          []GoogleFilePayload
}

func (g Gemini31FlashImage) EstimateCost(text string) float64 {
	// 1K image = $0.067 at $60 per 1M output tokens
	numImages := g.NumberOfImages
	if numImages == 0 {
		numImages = 1
	}
	return float64(numImages) * 0.067
}

func (g Gemini31FlashImage) GetInputCostPer1M() float64 {
	return 0.50
}

func (g Gemini31FlashImage) GetOutputCostPer1M() float64 {
	return 60.0
}

func (g Gemini31FlashImage) GetName() string {
	return Gemini31FlashImageModel
}

func (g Gemini31FlashImage) GetProvider() string {
	return GoogleProvider
}

var _ Model = new(Gemini31FlashImage)
var _ CostBreakdown = new(Gemini31FlashImage)

// GeminiParams is what the Gemini provider sends for a model. Text models
// leave the image fields empty, and image models leave Tools and
// StructuredOutput empty.
type GeminiParams struct {
	Tools            GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []GooglePdf
	ImageFile        []GoogleImagePayload
	Files            []GoogleFilePayload
	ThinkingLevel    ThinkingLevel
	MediaResolution  MediaResolution
	// ImageOutput marks an image generation model.
	ImageOutput bool
	AspectRatio AspectRatio
}

// GeminiModel is implemented by every Gemini model type, by value and by
// pointer.
type GeminiModel interface {
	Model
	GetGeminiParams() GeminiParams
}

func (g Gemini20Flash) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.Thinking.Level(),
	}
}

func (g Gemini20FlashLite) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.Thinking.Level(),
	}
}

func (g Gemini25FlashPreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.Thinking.Level(),
	}
}

func (g Gemini25FlashLite) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.Thinking.Level(),
	}
}

func (g Gemini25ProPreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.Thinking.Level(),
	}
}

func (g Gemini3ProPreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini3FlashPreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini31ProPreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini31FlashLite) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini35Flash) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini35FlashLite) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini36Flash) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini37Flash) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini38Flash) GetGeminiParams() GeminiParams {
	return GeminiParams{
		Tools:            g.Tools,
		StructuredOutput: g.StructuredOutput,
		PdfFiles:         g.PdfFiles,
		ImageFile:        g.ImageFile,
		Files:            g.Files,
		ThinkingLevel:    g.ThinkingLevel,
		MediaResolution:  g.MediaResolution,
	}
}

func (g Gemini25FlashImage) GetGeminiParams() GeminiParams {
	return GeminiParams{
		PdfFiles:    g.PdfFiles,
		ImageFile:   g.ImageFile,
		Files:       g.Files,
		ImageOutput: true,
		AspectRatio: g.AspectRatio,
	}
}

func (g Gemini31FlashImage) GetGeminiParams() GeminiParams {
	return GeminiParams{
		PdfFiles:    g.PdfFiles,
		ImageFile:   g.ImageFile,
		Files:       g.Files,
		ImageOutput: true,
		AspectRatio: g.AspectRatio,
	}
}

func (g Gemini3ProImage) GetGeminiParams() GeminiParams {
	return GeminiParams{
		PdfFiles:        g.PdfFiles,
		ImageFile:       g.ImageFile,
		Files:           g.Files,
		ThinkingLevel:   g.ThinkingLevel,
		MediaResolution: g.MediaResolution,
		ImageOutput:     true,
		AspectRatio:     g.AspectRatio,
	}
}

func (g Gemini3ProImagePreview) GetGeminiParams() GeminiParams {
	return GeminiParams{
		PdfFiles:        g.PdfFiles,
		ImageFile:       g.ImageFile,
		Files:           g.Files,
		ThinkingLevel:   g.ThinkingLevel,
		MediaResolution: g.MediaResolution,
		ImageOutput:     true,
		AspectRatio:     g.AspectRatio,
	}
}

var (
	_ GeminiModel = Gemini20Flash{}
	_ GeminiModel = Gemini20FlashLite{}
	_ GeminiModel = Gemini25FlashPreview{}
	_ GeminiModel = Gemini25FlashLite{}
	_ GeminiModel = Gemini25ProPreview{}
	_ GeminiModel = Gemini3ProPreview{}
	_ GeminiModel = Gemini3FlashPreview{}
	_ GeminiModel = Gemini31ProPreview{}
	_ GeminiModel = Gemini31FlashLite{}
	_ GeminiModel = Gemini35Flash{}
	_ GeminiModel = Gemini35FlashLite{}
	_ GeminiModel = Gemini36Flash{}
	_ GeminiModel = Gemini37Flash{}
	_ GeminiModel = Gemini38Flash{}
	_ GeminiModel = Gemini25FlashImage{}
	_ GeminiModel = Gemini31FlashImage{}
	_ GeminiModel = Gemini3ProImage{}
	_ GeminiModel = Gemini3ProImagePreview{}
)
