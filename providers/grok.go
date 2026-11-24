package providers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/JazzJackrabbit/heimdall-ng/models"
	"github.com/JazzJackrabbit/heimdall-ng/request"
	"github.com/JazzJackrabbit/heimdall-ng/response"
)

var grokBaseURL = "https://api.x.ai/v1"

type Grok struct {
	apiKeys []string
}

func NewGrok(apiKeys []string) Grok {
	return Grok{
		apiKeys: apiKeys,
	}
}

func (g Grok) Name() string {
	return models.GrokProvider
}

func (g Grok) doRequest(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	key string,
) (response.Completion, int, error) {
	return doResponsesRequest(
		ctx,
		client,
		"grok",
		grokBaseURL,
		key,
		grokResponsesCall(req),
		req.Model.GetName(),
		chunkHandler,
	)
}

// grokResponsesCall maps a request for a Grok model onto a Responses API
// call. Grok reasons on every request; ReasoningEffort only sets how much.
func grokResponsesCall(req request.Completion) responsesCall {
	call := responsesCall{
		Model:       req.Model.GetName(),
		System:      req.SystemMessage,
		History:     req.History,
		User:        req.UserMessage,
		Temperature: req.Temperature,
		TopP:        req.TopP,
	}

	m, ok := req.Model.(models.GrokModel)
	if !ok {
		return call
	}
	params := m.GetGrokParams()

	call.Schema = params.StructuredOutput
	for _, img := range params.ImageFile {
		call.Images = append(call.Images, responsesImage{URL: img.URL, Detail: img.Detail})
	}
	if rm, isReasoning := req.Model.(models.ReasoningModel); isReasoning {
		call.Effort = supportedEffort(rm, params.ReasoningEffort)
		call.Summary = req.IncludeThoughts
	}

	return call
}

func grokEffortOf(m models.Model) models.ReasoningEffort {
	if gm, ok := m.(models.GrokModel); ok {
		return gm.GetGrokParams().ReasoningEffort
	}
	return ""
}

func (g Grok) tryWithBackup(
	ctx context.Context,
	req request.Completion,
	client http.Client,
	chunkHandler func(chunk string) error,
	requestLog *response.Logging,
) (response.Completion, error) {
	key := g.apiKeys[0]

	maxRetries := 5
	initialBackoff := 100 * time.Millisecond
	maxBackoff := 10 * time.Second

	var lastErr error
	for attempt := range maxRetries {
		requestLog.Events = append(requestLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with exponential backoff. attempt: %v",
				attempt,
			),
		})

		select {
		case <-ctx.Done():
			requestLog.Events = append(requestLog.Events, response.Event{
				Timestamp: time.Now(),
				Description: fmt.Sprintf(
					"context was cancelled with error: %v",
					ctx.Err(),
				),
			})
			return response.Completion{}, ctx.Err()
		default:
			res, resCode, err := g.doRequest(
				ctx,
				req,
				client,
				chunkHandler,
				key,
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

			lastErr = err

			timer := time.NewTimer(retryDelay(err, attempt, initialBackoff, maxBackoff))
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

func (g Grok) CompleteResponse(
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
			Events: []response.Event{
				{
					Timestamp:   time.Now(),
					Description: "start of call to CompleteResponse",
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
	logUnsupportedEffort(reqLog, req.Model, grokEffortOf(req.Model))

	for i, key := range g.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})
		res, _, err := g.doRequest(ctx, req, client, nil, key)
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
	}

	return g.tryWithBackup(ctx, req, client, nil, reqLog)
}

func (g Grok) StreamResponse(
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
	logUnsupportedEffort(reqLog, req.Model, grokEffortOf(req.Model))

	for i, key := range g.apiKeys {
		reqLog.Events = append(reqLog.Events, response.Event{
			Timestamp: time.Now(),
			Description: fmt.Sprintf(
				"attempting to complete request with key_number: %v",
				i,
			),
		})
		res, _, err := g.doRequest(ctx, req, client, chunkHandler, key)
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
	}

	return g.tryWithBackup(ctx, req, client, chunkHandler, reqLog)
}

var _ LLMProvider = new(Grok)
