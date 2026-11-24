package providers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/genai"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

// convertSchemaToGenai converts a map[string]any schema to *genai.Schema
func convertSchemaToGenai(schema map[string]any) *genai.Schema {
	if schema == nil {
		return nil
	}

	result := &genai.Schema{}

	if typ, ok := schema["type"].(string); ok {
		result.Type = genai.Type(typ)
	}

	if desc, ok := schema["description"].(string); ok {
		result.Description = desc
	}

	if format, ok := schema["format"].(string); ok {
		result.Format = format
	}

	if enum, ok := schema["enum"].([]any); ok {
		for _, e := range enum {
			if s, ok := e.(string); ok {
				result.Enum = append(result.Enum, s)
			}
		}
	}

	if properties, ok := schema["properties"].(map[string]any); ok {
		result.Properties = make(map[string]*genai.Schema)
		for key, val := range properties {
			if propSchema, ok := val.(map[string]any); ok {
				result.Properties[key] = convertSchemaToGenai(propSchema)
			}
		}
	}

	if required, ok := schema["required"].([]any); ok {
		for _, r := range required {
			if s, ok := r.(string); ok {
				result.Required = append(result.Required, s)
			}
		}
	}

	if items, ok := schema["items"].(map[string]any); ok {
		result.Items = convertSchemaToGenai(items)
	}

	return result
}

// Thinking budgets sent for Gemini 2.x ThinkBudget values on Vertex AI.
// Each level halves the one above it, except low, which keeps a small budget
// of 4096 tokens rather than turning thinking off.
const (
	vertexHighThinkingBudget   int32 = 24576
	vertexMediumThinkingBudget int32 = 12288
	vertexLowThinkingBudget    int32 = 4096
)

// buildThinkingConfig creates a ThinkingConfig from a ThinkingLevel (Gemini 3
// and later) or a ThinkBudget (Gemini 2.x). The level takes precedence: the two
// are mutually exclusive and Gemini 3 models reject a budget. includeThoughts
// asks for thought summaries, returned in response.Completion.Thoughts.
func buildThinkingConfig(budget models.ThinkBudget, level models.ThinkingLevel, includeThoughts bool) *genai.ThinkingConfig {
	if level != "" {
		config := &genai.ThinkingConfig{IncludeThoughts: includeThoughts}
		switch level {
		case models.HighThinkingLevel:
			config.ThinkingLevel = genai.ThinkingLevelHigh
		case models.MediumThinkingLevel:
			config.ThinkingLevel = genai.ThinkingLevelMedium
		case models.LowThinkingLevel:
			config.ThinkingLevel = genai.ThinkingLevelLow
		case models.MinimalThinkingLevel:
			config.ThinkingLevel = genai.ThinkingLevelMinimal
		case models.XHighThinkingLevel:
			// genai has no constant for xhigh yet.
			config.ThinkingLevel = genai.ThinkingLevel("XHIGH")
		default:
			config.ThinkingLevel = genai.ThinkingLevel(strings.ToUpper(string(level)))
		}
		return config
	}

	var budgetVal int32
	switch budget {
	case models.HighThinkBudget:
		budgetVal = vertexHighThinkingBudget
	case models.MediumThinkBudget:
		budgetVal = vertexMediumThinkingBudget
	case models.LowThinkBudget:
		budgetVal = vertexLowThinkingBudget
	default:
		if includeThoughts {
			return &genai.ThinkingConfig{IncludeThoughts: true}
		}
		return nil
	}

	return &genai.ThinkingConfig{
		IncludeThoughts: includeThoughts,
		ThinkingBudget:  &budgetVal,
	}
}

// convertMediaResolution converts models.MediaResolution (lowercase) to genai.MediaResolution
// models uses "high", "medium", "low" while genai uses "MEDIA_RESOLUTION_HIGH", etc.
func convertMediaResolution(resolution models.MediaResolution) genai.MediaResolution {
	switch resolution {
	case models.HighMediaResolution:
		return genai.MediaResolutionHigh
	case models.MediumMediaResolution:
		return genai.MediaResolutionMedium
	case models.LowMediaResolution:
		return genai.MediaResolutionLow
	default:
		return genai.MediaResolutionUnspecified
	}
}

// convertToolsToGenai converts GoogleTool to []*genai.Tool
// GoogleTool is []map[string]map[string]any where each element can be:
// - {"code_execution": {}} for code execution
// - {"google_search": {}} for Google search
// - {"google_search_retrieval": {...}} for Google search retrieval
func convertToolsToGenai(tools models.GoogleTool) []*genai.Tool {
	if len(tools) == 0 {
		return nil
	}

	var result []*genai.Tool

	for _, toolMap := range tools {
		tool := &genai.Tool{}
		hasValidTool := false

		// Handle code_execution tool
		if _, hasCodeExec := toolMap["code_execution"]; hasCodeExec {
			tool.CodeExecution = &genai.ToolCodeExecution{}
			hasValidTool = true
		}

		// Handle google_search tool
		if _, hasGoogleSearch := toolMap["google_search"]; hasGoogleSearch {
			tool.GoogleSearch = &genai.GoogleSearch{}
			hasValidTool = true
		}

		// Handle google_search_retrieval tool
		if config, hasRetrieval := toolMap["google_search_retrieval"]; hasRetrieval {
			retrieval := &genai.GoogleSearchRetrieval{}
			// Extract dynamic_retrieval_config if present
			if dynamicConfig, ok := config["dynamic_retrieval_config"]; ok {
				if configMap, ok := dynamicConfig.(map[string]any); ok {
					dynamicRetrieval := &genai.DynamicRetrievalConfig{}
					if mode, ok := configMap["mode"].(string); ok {
						dynamicRetrieval.Mode = genai.DynamicRetrievalConfigMode(mode)
					}
					if threshold, ok := configMap["dynamic_threshold"].(float64); ok {
						thresholdFloat := float32(threshold)
						dynamicRetrieval.DynamicThreshold = &thresholdFloat
					}
					retrieval.DynamicRetrievalConfig = dynamicRetrieval
				}
			}
			tool.GoogleSearchRetrieval = retrieval
			hasValidTool = true
		}

		if hasValidTool {
			result = append(result, tool)
		}
	}

	return result
}

type VertexAI struct {
	vertexAIClient *genai.Client
}

// CompleteResponse implements LLMProvider.
func (v *VertexAI) CompleteResponse(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	requestLog *response.Logging,
) (response.Completion, error) {
	reqLog := &response.Logging{}
	if requestLog == nil {
		if req.Tags == nil {
			req.Tags = make(map[string]string)
		}
		req.Tags["request_type"] = "streaming"

		reqLog = &response.Logging{
			Events: []response.Event{
				{
					Timestamp:   time.Now(),
					Description: "start of call to StreamResponse",
				},
			},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	}
	if requestLog != nil {
		reqLog = requestLog
	}

	return v.tryWithBackup(ctx, req, http.Client{}, nil, reqLog)
}

func (v *VertexAI) Name() string {
	return models.VertexProvider
}

func (v *VertexAI) StreamResponse(
	ctx context.Context,
	client http.Client,
	req request.Completion,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	reqLog := &response.Logging{}
	if requestLog == nil {
		if req.Tags == nil {
			req.Tags = make(map[string]string)
		}
		req.Tags["request_type"] = "streaming"

		reqLog = &response.Logging{
			Events: []response.Event{
				{
					Timestamp:   time.Now(),
					Description: "start of call to StreamResponse",
				},
			},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	}
	if requestLog != nil {
		reqLog = requestLog
	}

	reqLog.Events = append(reqLog.Events, response.Event{
		Timestamp: time.Now(),
		Description: fmt.Sprintf(
			"attempting to complete request with key_number: %v",
			1,
		),
	})
	res, _, err := v.doRequest(ctx, req, client, chunkHandler, "")
	if err == nil {
		return res, nil
	}

	reqLog.Events = append(reqLog.Events, response.Event{
		Timestamp: time.Now(),
		Description: fmt.Sprintf(
			"request could not be completed, err: %v",
			err,
		),
	})

	return v.tryWithBackup(ctx, req, client, chunkHandler, requestLog)
}

// extractModelConfig extracts configuration from various Vertex model types
type vertexModelConfig struct {
	Tools            models.GoogleTool
	StructuredOutput map[string]any
	PdfFiles         []models.GooglePdf
	ImageFile        []models.GoogleImagePayload
	Files            []models.GoogleFilePayload
	Thinking         models.ThinkBudget
	ThinkingLevel    models.ThinkingLevel
	MediaResolution  models.MediaResolution
	// Image generation config for models that support image output via GenerateContent
	// Note: NumberOfImages is extracted but not applied - it's only applicable to the
	// dedicated GenerateImages API (Imagen models), not GenerateContent. For Gemini
	// image models, the API generates one image per request.
	NumberOfImages int
	AspectRatio    models.AspectRatio
	IsImageModel   bool
}

func extractVertexModelConfig(model models.Model) vertexModelConfig {
	config := vertexModelConfig{}

	switch m := model.(type) {
	case models.VertexGemini20Flash: //nolint:staticcheck // backward compatibility
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.Thinking = m.Thinking
	case models.VertexGemini20FlashLite: //nolint:staticcheck // backward compatibility
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.Thinking = m.Thinking
	case models.VertexGemini25Pro:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.Thinking = m.Thinking
	case models.VertexGemini25Flash:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.Thinking = m.Thinking
	case models.VertexGemini25FlashLite:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.Thinking = m.Thinking
	case models.VertexGemini3ProPreview: //nolint:staticcheck // backward compatibility
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini3FlashPreview:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini31ProPreview:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini31FlashLite:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini35Flash:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini35FlashLite:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini36Flash:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini37Flash:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini38Flash:
		config.Tools = m.Tools
		config.StructuredOutput = m.StructuredOutput
		config.PdfFiles = m.PdfFiles
		config.ImageFile = m.ImageFile
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
	case models.VertexGemini25FlashImage:
		config.ImageFile = m.ImageFile
		config.PdfFiles = m.PdfFiles
		config.Files = m.Files
		config.NumberOfImages = m.NumberOfImages
		config.AspectRatio = m.AspectRatio
		config.IsImageModel = true
	case models.VertexGemini3ProImagePreview: //nolint:staticcheck // backward compatibility
		config.ImageFile = m.ImageFile
		config.PdfFiles = m.PdfFiles
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
		config.NumberOfImages = m.NumberOfImages
		config.AspectRatio = m.AspectRatio
		config.IsImageModel = true
	case models.VertexGemini3ProImage:
		config.ImageFile = m.ImageFile
		config.PdfFiles = m.PdfFiles
		config.Files = m.Files
		config.ThinkingLevel = m.ThinkingLevel
		config.MediaResolution = m.MediaResolution
		config.NumberOfImages = m.NumberOfImages
		config.AspectRatio = m.AspectRatio
		config.IsImageModel = true
	case models.VertexGemini31FlashImage:
		config.ImageFile = m.ImageFile
		config.PdfFiles = m.PdfFiles
		config.Files = m.Files
		config.NumberOfImages = m.NumberOfImages
		config.AspectRatio = m.AspectRatio
		config.IsImageModel = true
	}

	return config
}

func (v *VertexAI) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	// Extract model configuration
	modelConfig := extractVertexModelConfig(req.Model)

	// Build content parts
	var parts []*genai.Content

	// Add history
	for _, his := range req.History {
		parts = append(
			parts,
			genai.NewContentFromText(his.Content, genai.Role(his.Role)),
		)
	}

	// Build user content with text and any files
	userParts := []*genai.Part{
		genai.NewPartFromText(req.UserMessage),
	}

	// Add image files
	for _, img := range modelConfig.ImageFile {
		if strings.HasPrefix(img.Data, "https://") || strings.HasPrefix(img.Data, "gs://") {
			// File URI
			userParts = append(userParts, genai.NewPartFromURI(img.Data, img.MimeType))
		} else {
			// Base64 data
			data, err := base64.StdEncoding.DecodeString(img.Data)
			if err != nil {
				// Try without decoding if it fails (might already be raw)
				data = []byte(img.Data)
			}
			userParts = append(userParts, genai.NewPartFromBytes(data, img.MimeType))
		}
	}

	// Add PDF files
	for _, pdf := range modelConfig.PdfFiles {
		pdfStr := string(pdf)
		if strings.HasPrefix(pdfStr, "https://") || strings.HasPrefix(pdfStr, "gs://") {
			// File URI
			userParts = append(userParts, genai.NewPartFromURI(pdfStr, "application/pdf"))
		} else {
			// Base64 data
			data, err := base64.StdEncoding.DecodeString(pdfStr)
			if err != nil {
				data = []byte(pdfStr)
			}
			userParts = append(userParts, genai.NewPartFromBytes(data, "application/pdf"))
		}
	}

	// Add generic files
	for _, file := range modelConfig.Files {
		if strings.HasPrefix(file.Data, "https://") || strings.HasPrefix(file.Data, "gs://") {
			userParts = append(userParts, genai.NewPartFromURI(file.Data, file.MimeType))
		} else {
			data, err := base64.StdEncoding.DecodeString(file.Data)
			if err != nil {
				data = []byte(file.Data)
			}
			userParts = append(userParts, genai.NewPartFromBytes(data, file.MimeType))
		}
	}

	// Create user content
	userContent := genai.NewContentFromParts(userParts, genai.RoleUser)
	parts = append(parts, userContent)

	// Build generation config
	genConfig := &genai.GenerateContentConfig{}

	// Add system instruction
	if req.SystemMessage != "" {
		genConfig.SystemInstruction = genai.NewContentFromText(req.SystemMessage, genai.RoleUser)
	}

	// Add structured output (response schema)
	if len(modelConfig.StructuredOutput) > 0 {
		genConfig.ResponseMIMEType = "application/json"
		genConfig.ResponseSchema = convertSchemaToGenai(modelConfig.StructuredOutput)
	}

	// Add tools
	if len(modelConfig.Tools) > 0 {
		genConfig.Tools = convertToolsToGenai(modelConfig.Tools)
	}

	// Add thinking configuration
	if thinkingConfig := buildThinkingConfig(modelConfig.Thinking, modelConfig.ThinkingLevel, req.IncludeThoughts); thinkingConfig != nil {
		genConfig.ThinkingConfig = thinkingConfig
	}

	// Add media resolution
	if modelConfig.MediaResolution != "" {
		genConfig.MediaResolution = convertMediaResolution(modelConfig.MediaResolution)
	}

	// Add image generation configuration for image models
	if modelConfig.IsImageModel {
		genConfig.ResponseModalities = []string{"Text", "Image"}
		if modelConfig.AspectRatio != "" {
			genConfig.ImageConfig = &genai.ImageConfig{
				AspectRatio: string(modelConfig.AspectRatio),
			}
		}
	}

	rawReq, err := json.Marshal(map[string]any{
		"model":    req.Model.GetName(),
		"contents": parts,
		"config":   genConfig,
	})
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal vertex request: %w", err)
	}

	stream := v.vertexAIClient.Models.GenerateContentStream(
		ctx,
		req.Model.GetName(),
		parts,
		genConfig,
	)

	var result vertexStreamResult
	for streamPart, err := range stream {
		if err != nil {
			return response.Completion{}, 0, err
		}
		if err := result.add(streamPart, chunkHandler); err != nil {
			return response.Completion{}, 0, err
		}
	}

	res, err := result.completion()
	if err != nil {
		return response.Completion{}, 0, err
	}
	res.Model = req.Model.GetName()
	res.RawRequest = rawReq
	return res, 0, nil
}

// vertexStreamResult collects a streamed Vertex AI response.
type vertexStreamResult struct {
	content  strings.Builder
	thoughts strings.Builder
	mimeType string
	usage    response.Usage
	finish   genai.FinishReason
	chunks   []*genai.GenerateContentResponse
}

// add applies one streamed chunk. Answer text and image data are passed to
// chunkHandler; thought parts go to Thoughts and are not streamed.
func (r *vertexStreamResult) add(
	chunk *genai.GenerateContentResponse,
	chunkHandler func(chunk string) error,
) error {
	if chunk == nil {
		return nil
	}
	r.chunks = append(r.chunks, chunk)

	// Vertex reports cumulative usage; the final chunk carries the complete
	// counts and may have no content parts. candidatesTokenCount excludes
	// thoughts, so they are added to CompletionTokens.
	if u := chunk.UsageMetadata; u != nil && u.TotalTokenCount > 0 {
		r.usage = response.Usage{
			PromptTokens:      int(u.PromptTokenCount),
			CompletionTokens:  int(u.CandidatesTokenCount + u.ThoughtsTokenCount),
			TotalTokens:       int(u.TotalTokenCount),
			CachedInputTokens: int(u.CachedContentTokenCount),
			ReasoningTokens:   int(u.ThoughtsTokenCount),
		}
	}

	if len(chunk.Candidates) == 0 || chunk.Candidates[0] == nil {
		return nil
	}
	candidate := chunk.Candidates[0]
	if candidate.FinishReason != "" {
		r.finish = candidate.FinishReason
	}
	if candidate.Content == nil {
		return nil
	}

	for _, part := range candidate.Content.Parts {
		if part == nil {
			continue
		}
		var text string
		switch {
		case part.Thought:
			r.thoughts.WriteString(part.Text)
			continue
		case part.InlineData != nil && len(part.InlineData.Data) > 0:
			text = base64.StdEncoding.EncodeToString(part.InlineData.Data)
			r.mimeType = part.InlineData.MIMEType
		case part.Text != "" && part.Text != "Analyzing":
			text = part.Text
		default:
			continue
		}
		r.content.WriteString(text)
		if chunkHandler != nil {
			if err := chunkHandler(text); err != nil {
				return err
			}
		}
	}
	return nil
}

// completion turns the collected stream into a response.
func (r *vertexStreamResult) completion() (response.Completion, error) {
	rawResp, err := json.Marshal(r.chunks)
	if err != nil {
		return response.Completion{}, fmt.Errorf("marshal vertex response chunks: %w", err)
	}
	return response.Completion{
		Content:     r.content.String(),
		Thoughts:    r.thoughts.String(),
		Usage:       r.usage,
		StopReason:  vertexStopReason(r.finish),
		MimeType:    r.mimeType,
		RawResponse: rawResp,
	}, nil
}

// vertexStopReason normalizes a Vertex finish reason. Reasons not listed are
// a normal stop.
func vertexStopReason(reason genai.FinishReason) response.StopReason {
	//exhaustive:ignore // the remaining reasons all map to a normal stop
	switch reason {
	case genai.FinishReasonMaxTokens:
		return response.StopReasonMaxTokens
	case genai.FinishReasonSafety,
		genai.FinishReasonProhibitedContent,
		genai.FinishReasonBlocklist,
		genai.FinishReasonSPII,
		genai.FinishReasonImageSafety,
		genai.FinishReasonImageProhibitedContent:
		return response.StopReasonContentFilter
	default:
		return response.StopReasonStop
	}
}

func (v *VertexAI) tryWithBackup(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	maxRetries := 5
	initialBackoff := 100 * time.Millisecond
	maxBackoff := 10 * time.Second

	var lastErr error
	for attempt := range maxRetries {
		requestLog.Events = append(requestLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with expoential backoff. attempt: %v",
				attempt,
			),
		})

		select {
		case <-ctx.Done():
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"context was called with error: %v",
					ctx.Err(),
				),
			})
			return response.Completion{}, ctx.Err()
		default:
			res, resCode, err := v.doRequest(
				ctx,
				req,
				client,
				chunkHandler,
				"",
			)
			if err == nil {
				return res, nil
			}
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"request could not be completed, err: %v",
					err,
				),
			})

			if !isRetryableError(resCode) {
				requestLog.Events = append(requestLog.Events, response.Event{
					Timestamp: time.Now(),
					Description: fmt.Sprintf(
						"request was not retryable due to err: %v",
						err,
					),
				})
				return response.Completion{}, err
			}

			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"request could not be completed, err: %v",
					err,
				),
			})

			lastErr = err

			backoff := min(initialBackoff*time.Duration(
				1<<attempt,
			), maxBackoff)

			var randomBytes [8]byte
			var jitter time.Duration
			if _, err := rand.Read(randomBytes[:]); err != nil {
				jitter = backoff
			} else {
				randFloat := float64(binary.LittleEndian.Uint64(randomBytes[:])) / (1 << 64)
				jitter = time.Duration(float64(backoff) * (0.8 + 0.4*randFloat))
			}

			timer := time.NewTimer(jitter)
			select {
			case <-ctx.Done():
				timer.Stop()
				return response.Completion{}, ctx.Err()
			case <-timer.C:
				continue
			}
		}
	}

	return response.Completion{}, fmt.Errorf(
		"max retries exceeded: %w",
		lastErr,
	)
}

func NewVertexAI(
	ctx context.Context,
	projectID string,
	location string,
	credentialsJSON ...[]byte,
) (VertexAI, error) {
	httpClient := &http.Client{}

	// If credentials JSON is provided, create an authenticated HTTP client
	if len(credentialsJSON) > 0 && len(credentialsJSON[0]) > 0 {
		creds, err := google.CredentialsFromJSON(ctx, credentialsJSON[0],
			"https://www.googleapis.com/auth/cloud-platform")
		if err != nil {
			return VertexAI{}, fmt.Errorf("could not parse credentials JSON: %w", err)
		}
		httpClient = oauth2.NewClient(ctx, creds.TokenSource)
	}

	client, err := genai.NewClient(
		ctx,
		&genai.ClientConfig{
			Project:    projectID,
			Location:   location,
			Backend:    genai.BackendVertexAI,
			HTTPClient: httpClient,
			// Use the base endpoint instead of regional endpoint for Gemini 3 compatibility
			HTTPOptions: genai.HTTPOptions{
				BaseURL: "https://aiplatform.googleapis.com/",
			},
		},
	)
	if err != nil {
		return VertexAI{}, fmt.Errorf("could not setup new genai client: %w", err)
	}

	return VertexAI{
		vertexAIClient: client,
	}, nil
}

var _ LLMProvider = new(VertexAI)
