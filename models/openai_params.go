package models

// Verbosity is how long and detailed an OpenAI model's answer is, sent as
// text.verbosity.
type Verbosity string

const (
	VerbosityLow    Verbosity = "low"
	VerbosityMedium Verbosity = "medium"
	VerbosityHigh   Verbosity = "high"
)

// OpenAIParams is what the OpenAI provider sends for a text model. Fields a
// model type does not have are left empty.
type OpenAIParams struct {
	StructuredOutput map[string]any
	PdfFile          map[string]string
	ImageFile        []OpenaiImagePayload
	ReasoningEffort  ReasoningEffort
	Verbosity        Verbosity
	MaxOutputTokens  int
}

// OpenAIModel is implemented by every OpenAI text model type. Reasoning
// models also implement ReasoningModel.
type OpenAIModel interface {
	Model
	GetOpenAIParams() OpenAIParams
	// AcceptsSampling reports whether the model takes temperature and top_p
	// when it runs at the given reasoning effort. Models without reasoning
	// ignore the argument.
	AcceptsSampling(effort ReasoningEffort) bool
}

// Reasoning levels per model family, as listed in OpenAI's model docs.
var (
	gpt5Efforts       = []ReasoningEffort{ReasoningMinimal, ReasoningLow, ReasoningMedium, ReasoningHigh}
	gpt51Efforts      = []ReasoningEffort{ReasoningNone, ReasoningLow, ReasoningMedium, ReasoningHigh}
	gptCodexEfforts   = []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh}
	gpt53CodexEfforts = []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh}
	gpt52Efforts      = []ReasoningEffort{ReasoningNone, ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh}
	gpt56Efforts      = []ReasoningEffort{ReasoningNone, ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
	gpt6AstraEfforts  = []ReasoningEffort{ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh, ReasoningMax}
)

func (GPT4) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{}
}

func (GPT4) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT4)

func (m GPT4Turbo) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{ImageFile: m.ImageFile}
}

func (GPT4Turbo) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT4Turbo)

func (m GPT4O) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT4O) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT4O)

func (m GPT4OMini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT4OMini) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT4OMini)

func (m GPT41) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT41) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT41)

func (m GPT41Mini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT41Mini) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT41Mini)

func (m GPT41Nano) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT41Nano) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT41Nano)

func (m GPT5Chat) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT5Chat) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT5Chat)

func (m GPT51Chat) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (GPT51Chat) AcceptsSampling(ReasoningEffort) bool { return true }

var _ OpenAIModel = new(GPT51Chat)

func (m O1) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (O1) AcceptsSampling(ReasoningEffort) bool { return false }

var _ OpenAIModel = new(O1)

func (m O3Mini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput}
}

func (O3Mini) AcceptsSampling(ReasoningEffort) bool { return false }

var _ OpenAIModel = new(O3Mini)

func (m O3) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (O3) AcceptsSampling(ReasoningEffort) bool { return false }

var _ OpenAIModel = new(O3)

func (m O4Mini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams{StructuredOutput: m.StructuredOutput, PdfFile: m.PdfFile, ImageFile: m.ImageFile}
}

func (O4Mini) AcceptsSampling(ReasoningEffort) bool { return false }

var _ OpenAIModel = new(O4Mini)

func (m GPT5) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT5) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT5) ReasoningEfforts() []ReasoningEffort { return gpt5Efforts }

func (GPT5) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT5)
var _ ReasoningModel = new(GPT5)

func (m GPT5Mini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT5Mini) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT5Mini) ReasoningEfforts() []ReasoningEffort { return gpt5Efforts }

func (GPT5Mini) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT5Mini)
var _ ReasoningModel = new(GPT5Mini)

func (m GPT5Nano) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT5Nano) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT5Nano) ReasoningEfforts() []ReasoningEffort { return gpt5Efforts }

func (GPT5Nano) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT5Nano)
var _ ReasoningModel = new(GPT5Nano)

func (m GPT51) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT51) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT51) ReasoningEfforts() []ReasoningEffort { return gpt51Efforts }

func (GPT51) DefaultReasoningEffort() ReasoningEffort { return ReasoningNone }

var _ OpenAIModel = new(GPT51)
var _ ReasoningModel = new(GPT51)

func (m GPT51Codex) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT51Codex) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT51Codex) ReasoningEfforts() []ReasoningEffort { return gptCodexEfforts }

func (GPT51Codex) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT51Codex)
var _ ReasoningModel = new(GPT51Codex)

func (m GPT51CodexMini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT51CodexMini) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT51CodexMini) ReasoningEfforts() []ReasoningEffort { return gptCodexEfforts }

func (GPT51CodexMini) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT51CodexMini)
var _ ReasoningModel = new(GPT51CodexMini)

func (m GPT52) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT52) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT52) ReasoningEfforts() []ReasoningEffort { return gpt52Efforts }

func (GPT52) DefaultReasoningEffort() ReasoningEffort { return ReasoningNone }

var _ OpenAIModel = new(GPT52)
var _ ReasoningModel = new(GPT52)

func (m GPT53Codex) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT53Codex) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT53Codex) ReasoningEfforts() []ReasoningEffort { return gpt53CodexEfforts }

func (GPT53Codex) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT53Codex)
var _ ReasoningModel = new(GPT53Codex)

func (m GPT54) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT54) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT54) ReasoningEfforts() []ReasoningEffort { return gpt52Efforts }

func (GPT54) DefaultReasoningEffort() ReasoningEffort { return ReasoningNone }

var _ OpenAIModel = new(GPT54)
var _ ReasoningModel = new(GPT54)

func (m GPT54Mini) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT54Mini) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT54Mini) ReasoningEfforts() []ReasoningEffort { return gpt52Efforts }

func (GPT54Mini) DefaultReasoningEffort() ReasoningEffort { return ReasoningNone }

var _ OpenAIModel = new(GPT54Mini)
var _ ReasoningModel = new(GPT54Mini)

func (m GPT54Nano) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT54Nano) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT54Nano) ReasoningEfforts() []ReasoningEffort { return gpt52Efforts }

func (GPT54Nano) DefaultReasoningEffort() ReasoningEffort { return ReasoningNone }

var _ OpenAIModel = new(GPT54Nano)
var _ ReasoningModel = new(GPT54Nano)

func (m GPT55) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT55) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT55) ReasoningEfforts() []ReasoningEffort { return gpt52Efforts }

func (GPT55) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT55)
var _ ReasoningModel = new(GPT55)

func (m GPT56Sol) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT56Sol) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT56Sol) ReasoningEfforts() []ReasoningEffort { return gpt56Efforts }

func (GPT56Sol) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT56Sol)
var _ ReasoningModel = new(GPT56Sol)

func (m GPT56Terra) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT56Terra) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT56Terra) ReasoningEfforts() []ReasoningEffort { return gpt56Efforts }

func (GPT56Terra) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT56Terra)
var _ ReasoningModel = new(GPT56Terra)

func (m GPT56Luna) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT56Luna) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT56Luna) ReasoningEfforts() []ReasoningEffort { return gpt56Efforts }

func (GPT56Luna) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT56Luna)
var _ ReasoningModel = new(GPT56Luna)

func (m GPT6Astra) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT6Astra) AcceptsSampling(ReasoningEffort) bool { return false }

func (GPT6Astra) ReasoningEfforts() []ReasoningEffort { return gpt6AstraEfforts }

func (GPT6Astra) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT6Astra)
var _ ReasoningModel = new(GPT6Astra)

func (m GPT6Sol) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT6Sol) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT6Sol) ReasoningEfforts() []ReasoningEffort { return gpt56Efforts }

func (GPT6Sol) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT6Sol)
var _ ReasoningModel = new(GPT6Sol)

func (m GPT6Luna) GetOpenAIParams() OpenAIParams {
	return OpenAIParams(m)
}

func (GPT6Luna) AcceptsSampling(effort ReasoningEffort) bool { return effort == ReasoningNone }

func (GPT6Luna) ReasoningEfforts() []ReasoningEffort { return gpt56Efforts }

func (GPT6Luna) DefaultReasoningEffort() ReasoningEffort { return ReasoningMedium }

var _ OpenAIModel = new(GPT6Luna)
var _ ReasoningModel = new(GPT6Luna)
