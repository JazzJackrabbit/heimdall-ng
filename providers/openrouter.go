package providers

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

var openRouterBaseURL = "https://openrouter.ai/api/v1"

type openRouterReasoning struct {
	Effort    string `json:"effort,omitempty"`
	MaxTokens int    `json:"max_tokens,omitempty"`
	Exclude   bool   `json:"exclude"`
}

type openRouterRequest struct {
	Model          string               `json:"model"`
	Messages       any                  `json:"messages"`
	Stream         bool                 `json:"stream"`
	StreamOptions  compatStreamOptions  `json:"stream_options"`
	Temperature    float32              `json:"temperature,omitempty"`
	TopP           float32              `json:"top_p,omitempty"`
	Reasoning      *openRouterReasoning `json:"reasoning,omitempty"`
	ResponseFormat map[string]any       `json:"response_format,omitempty"`
}

type openRouterChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *compatUsage `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type openRouterMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type openRouterMessageParts struct {
	Role    string `json:"role"`
	Content []any  `json:"content"`
}

type openRouterTextPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type openRouterImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

type openRouterImagePart struct {
	Type     string             `json:"type"`
	ImageURL openRouterImageURL `json:"image_url"`
}

type openRouterFile struct {
	Filename string `json:"filename"`
	FileData string `json:"file_data"`
}

type openRouterFilePart struct {
	Type string         `json:"type"`
	File openRouterFile `json:"file"`
}

// openRouterReasoningFor builds the reasoning object, or nil when the model
// sets no reasoning option. Effort wins over a token budget, since OpenRouter
// takes only one of them.
func openRouterReasoningFor(model models.OpenRouterModel, includeThoughts bool) *openRouterReasoning {
	switch {
	case model.ReasoningEffort != "":
		return &openRouterReasoning{Effort: string(model.ReasoningEffort), Exclude: !includeThoughts}
	case model.ReasoningMaxTokens > 0:
		return &openRouterReasoning{MaxTokens: model.ReasoningMaxTokens, Exclude: !includeThoughts}
	}
	return nil
}

type OpenRouter struct {
	apiKeys []string
}

func NewOpenRouter(apiKeys []string) OpenRouter {
	return OpenRouter{
		apiKeys: apiKeys,
	}
}

func (or OpenRouter) Name() string {
	return models.OpenRouterProvider
}

func (or OpenRouter) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	model, ok := req.Model.(models.OpenRouterModel)
	if !ok {
		return response.Completion{}, 0, errors.New("model must be OpenRouterModel")
	}

	openRouterReq := openRouterRequest{
		Model:         model.ModelName,
		Stream:        true,
		StreamOptions: compatStreamOptions{IncludeUsage: true},
		Temperature:   req.Temperature,
		TopP:          req.TopP,
		Reasoning:     openRouterReasoningFor(model, req.IncludeThoughts),
	}

	if len(model.StructuredOutput) > 0 {
		openRouterReq.ResponseFormat = map[string]any{
			"type":        "json_schema",
			"json_schema": model.StructuredOutput,
		}
	}

	preparedReq, err := prepareOpenRouterRequest(
		openRouterReq,
		model,
		req.SystemMessage,
		req.UserMessage,
		req.History,
	)
	if err != nil {
		return response.Completion{}, 0, err
	}

	body, err := json.Marshal(preparedReq)
	if err != nil {
		return response.Completion{}, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/chat/completions", openRouterBaseURL),
		bytes.NewReader(body))
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+key)

	resp, err := client.Do(httpReq) //nolint:gosec // URL is a known API endpoint
	if err != nil {
		return response.Completion{}, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return response.Completion{}, resp.StatusCode, fmt.Errorf(
			"received status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var fullContent strings.Builder
	var thoughts strings.Builder
	var usage response.Usage
	var rawEvents []json.RawMessage
	var stopReason response.StopReason

	err = readSSE(resp.Body, func(e sseEvent) error {
		var chunk openRouterChunk
		if err := json.Unmarshal(e.Data, &chunk); err != nil {
			return fmt.Errorf("unmarshal chunk: %w", err)
		}
		if chunk.Error != nil {
			return errOpenRouterStream{chunk.Error.Message}
		}

		rawEvents = append(rawEvents, json.RawMessage(e.Data))

		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]
			thoughts.WriteString(choice.Delta.Reasoning)
			if reason := compatStopReason(choice.FinishReason); reason != "" {
				stopReason = reason
			}
			if choice.Delta.Content != "" {
				fullContent.WriteString(choice.Delta.Content)
				if chunkHandler != nil {
					if err := chunkHandler(choice.Delta.Content); err != nil {
						return err
					}
				}
			}
		}

		if chunk.Usage != nil && chunk.Usage.TotalTokens != 0 {
			usage = chunk.Usage.toUsage()
		}
		return nil
	})
	if err != nil {
		var streamErr errOpenRouterStream
		if errors.As(err, &streamErr) {
			// Errors reported after the 200 are treated as server errors and
			// retried.
			return response.Completion{}, http.StatusBadGateway, err
		}
		return response.Completion{}, 0, err
	}

	rawResp, err := json.Marshal(rawEvents)
	if err != nil {
		return response.Completion{}, 0, fmt.Errorf("marshal raw response events: %w", err)
	}

	return response.Completion{
		Content:     fullContent.String(),
		Thoughts:    thoughts.String(),
		Model:       model.ModelName,
		Usage:       usage,
		StopReason:  stopReason,
		RawRequest:  body,
		RawResponse: rawResp,
	}, 0, nil
}

// errOpenRouterStream is an error OpenRouter reported inside the stream.
type errOpenRouterStream struct {
	message string
}

func (e errOpenRouterStream) Error() string {
	return "openrouter stream error: " + e.message
}

func (or OpenRouter) tryWithBackup(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	key := or.apiKeys[0]

	maxRetries := 5
	initialBackoff := 100 * time.Millisecond
	maxBackoff := 10 * time.Second

	var lastErr error
	for attempt := range maxRetries {
		requestLog.Events = append(requestLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("attempting request with exponential backoff. attempt: %v", attempt),
		})

		select {
		case <-ctx.Done():
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp:   time.Now(),
				Description: fmt.Sprintf("context cancelled: %v", ctx.Err()),
			})
			return response.Completion{}, ctx.Err()
		default:
			res, resCode, err := or.doRequest(ctx, req, client, chunkHandler, key)
			if err == nil {
				return res, nil
			}

			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp:   time.Now(),
				Description: fmt.Sprintf("request failed: %v", err),
			})

			if !isRetryableError(resCode) {
				return response.Completion{}, err
			}

			lastErr = err

			backoff := min(initialBackoff*time.Duration(1<<attempt), maxBackoff)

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

	return response.Completion{}, fmt.Errorf("max retries exceeded: %w", lastErr)
}

func (or OpenRouter) CompleteResponse(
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
		req.Tags["request_type"] = "completion"
		reqLog = &response.Logging{
			Events: []response.Event{{
				Timestamp:   time.Now(),
				Description: "start of call to CompleteResponse",
			}},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	} else {
		reqLog = requestLog
	}

	for i, key := range or.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("attempting request with key_number: %v", i),
		})
		res, _, err := or.doRequest(ctx, req, client, nil, key)
		if err == nil {
			return res, nil
		}

		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("request failed: %v", err),
		})
	}

	return or.tryWithBackup(ctx, req, client, nil, reqLog)
}

func (or OpenRouter) StreamResponse(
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
			Events: []response.Event{{
				Timestamp:   time.Now(),
				Description: "start of call to StreamResponse",
			}},
			SystemMsg: req.SystemMessage,
			UserMsg:   req.UserMessage,
			Start:     time.Now(),
		}
	} else {
		reqLog = requestLog
	}

	for i, key := range or.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("attempting request with key_number: %v", i),
		})
		res, _, err := or.doRequest(ctx, req, client, chunkHandler, key)
		if err == nil {
			return res, nil
		}

		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp:   time.Now(),
			Description: fmt.Sprintf("request failed: %v", err),
		})
	}

	return or.tryWithBackup(ctx, req, client, chunkHandler, reqLog)
}

var _ LLMProvider = new(OpenRouter)

func prepareOpenRouterRequest(
	req openRouterRequest,
	model models.OpenRouterModel,
	systemInst string,
	userMsg string,
	history []request.Message,
) (openRouterRequest, error) {
	if len(model.PdfFile) > 0 && len(model.ImageFile) > 0 {
		return openRouterRequest{}, errors.New("only pdf file or image file, not both")
	}

	if len(model.ImageFile) > 0 {
		return prepareOpenRouterRequestWithImage(req, model.ImageFile, systemInst, userMsg, history)
	}

	if len(model.PdfFile) > 0 {
		return prepareOpenRouterRequestWithPdf(req, model.PdfFile, systemInst, userMsg, history)
	}

	return prepareOpenRouterBasicMessages(req, systemInst, userMsg, history)
}

func prepareOpenRouterRequestWithImage(
	req openRouterRequest,
	imageFiles []models.OpenRouterImagePayload,
	systemInst string,
	userMsg string,
	history []request.Message,
) (openRouterRequest, error) {
	reqMsgWithImage := []openRouterMessageParts{}

	if systemInst != "" {
		reqMsgWithImage = append(reqMsgWithImage, openRouterMessageParts{
			Role: "system",
			Content: []any{
				openRouterTextPart{Type: "text", Text: systemInst},
			},
		})
	}

	for _, his := range history {
		reqMsgWithImage = append(reqMsgWithImage, openRouterMessageParts{
			Role: his.Role,
			Content: []any{
				openRouterTextPart{Type: "text", Text: his.Content},
			},
		})
	}

	lastIndex := 0
	if len(reqMsgWithImage) > 0 {
		lastIndex = len(reqMsgWithImage) - 1
	}

	if len(reqMsgWithImage) == 0 || reqMsgWithImage[lastIndex].Role != "user" {
		reqMsgWithImage = append(reqMsgWithImage, openRouterMessageParts{
			Role:    "user",
			Content: []any{},
		})
		lastIndex = len(reqMsgWithImage) - 1
	}

	for _, img := range imageFiles {
		detail := "auto"
		if img.Detail != "" {
			detail = img.Detail
		}

		ii := openRouterImagePart{
			Type: "image_url",
			ImageURL: openRouterImageURL{
				URL:    img.Url,
				Detail: detail,
			},
		}
		reqMsgWithImage[lastIndex].Content = append(reqMsgWithImage[lastIndex].Content, ii)
	}

	reqMsgWithImage[lastIndex].Content = append(reqMsgWithImage[lastIndex].Content,
		openRouterTextPart{Type: "text", Text: userMsg})

	req.Messages = reqMsgWithImage
	return req, nil
}

func prepareOpenRouterRequestWithPdf(
	req openRouterRequest,
	pdfFiles map[string]string,
	systemInst string,
	userMsg string,
	history []request.Message,
) (openRouterRequest, error) {
	reqMsgWithFile := []openRouterMessageParts{}

	if systemInst != "" {
		reqMsgWithFile = append(reqMsgWithFile, openRouterMessageParts{
			Role: "system",
			Content: []any{
				openRouterTextPart{Type: "text", Text: systemInst},
			},
		})
	}

	for _, his := range history {
		reqMsgWithFile = append(reqMsgWithFile, openRouterMessageParts{
			Role: his.Role,
			Content: []any{
				openRouterTextPart{Type: "text", Text: his.Content},
			},
		})
	}

	lastIndex := 0
	if len(reqMsgWithFile) > 0 {
		lastIndex = len(reqMsgWithFile) - 1
	}

	if len(reqMsgWithFile) == 0 || reqMsgWithFile[lastIndex].Role != "user" {
		reqMsgWithFile = append(reqMsgWithFile, openRouterMessageParts{
			Role:    "user",
			Content: []any{},
		})
		lastIndex = len(reqMsgWithFile) - 1
	}

	var filename string
	var fileData string
	for name, data := range pdfFiles {
		filename = name
		fileData = data
	}

	fi := openRouterFilePart{
		Type: "file",
		File: openRouterFile{
			Filename: filename,
			FileData: fileData,
		},
	}
	reqMsgWithFile[lastIndex].Content = append(reqMsgWithFile[lastIndex].Content, fi)

	reqMsgWithFile[lastIndex].Content = append(reqMsgWithFile[lastIndex].Content,
		openRouterTextPart{Type: "text", Text: userMsg})

	req.Messages = reqMsgWithFile
	return req, nil
}

func prepareOpenRouterBasicMessages(
	req openRouterRequest,
	systemInst string,
	userMsg string,
	history []request.Message,
) (openRouterRequest, error) {
	hisLen := len(history)
	capacity := hisLen + 2
	if systemInst == "" {
		capacity = hisLen + 1
	}
	requestMessages := make([]openRouterMessage, 0, capacity)

	if systemInst != "" {
		requestMessages = append(requestMessages, openRouterMessage{
			Role:    "system",
			Content: systemInst,
		})
	}

	for i := range history {
		requestMessages = append(requestMessages, openRouterMessage{
			Role:    history[i].Role,
			Content: history[i].Content,
		})
	}

	requestMessages = append(requestMessages, openRouterMessage{
		Role:    "user",
		Content: userMsg,
	})

	req.Messages = requestMessages
	return req, nil
}
