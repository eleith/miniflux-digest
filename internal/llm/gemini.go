package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"google.golang.org/genai"
	"miniflux-digest/internal/app/services"
	"miniflux-digest/internal/config"
)

const (
	maxRetries    = 3
	perTryTimeout = 5 * time.Minute
)

type modelClient interface {
	GenerateContent(ctx context.Context, model string, parts []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error)
}

type GeminiService struct {
	client        modelClient
	modelName     string
	thinkingLevel string
	sleep         func(time.Duration)
}

func NewGeminiService(cfg config.ConfigAI) (services.LLMService, error) {
	service := &GeminiService{modelName: cfg.EffectiveModel(), thinkingLevel: cfg.ThinkingLevel, sleep: time.Sleep}
	if cfg.ApiKey == "" {
		return service, nil
	}

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: cfg.ApiKey})
	if err != nil {
		return nil, err
	}

	service.client = client.Models
	return service, nil
}

func (s *GeminiService) structuredResponseConfig(schema *genai.Schema) *genai.GenerateContentConfig {
	requestConfig := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
	}
	if s.thinkingLevel != "" {
		// This SDK version supports thinkingBudget but not thinkingLevel.
		requestConfig.HTTPOptions = &genai.HTTPOptions{ExtraBody: map[string]any{
			"generationConfig": map[string]any{
				"thinkingConfig": map[string]any{"thinkingLevel": strings.ToUpper(s.thinkingLevel)},
			},
		}}
	}
	return requestConfig
}

func (s *GeminiService) generateContentWithRetry(ctx context.Context, prompt string, schema *genai.Schema) (*genai.GenerateContentResponse, error) {
	requestConfig := s.structuredResponseConfig(schema)
	var lastErr error
	for i := 1; i <= maxRetries; i++ {
		tryCtx, tryCancel := context.WithTimeout(ctx, perTryTimeout)
		resp, err := s.client.GenerateContent(tryCtx, s.modelName, genai.Text(prompt), requestConfig)
		tryCancel()

		if err == nil {
			return resp, nil
		}

		lastErr = err

		log.Printf("LLM attempt %d/%d failed: %v", i, maxRetries, err)

		var apiError genai.APIError
		if errors.As(err, &apiError) && (apiError.Code == 503 || apiError.Code == 500) {
			if i < maxRetries {
				log.Printf("Retrying after server error...")
				s.sleep(time.Second * time.Duration(i))
				continue
			}
		}

		break
	}

	return nil, lastErr
}

func (s *GeminiService) GenerateContent(ctx context.Context, prompt string, schema *genai.Schema) ([]byte, error) {
	if s.client == nil {
		return nil, errors.New("LLM service is disabled: no API key provided")
	}

	resp, err := s.generateContentWithRetry(ctx, prompt, schema)
	if err != nil {
		return nil, err
	}

	var candidate *genai.Candidate
	if resp != nil && len(resp.Candidates) > 0 {
		candidate = resp.Candidates[0]
	}
	if candidate != nil && candidate.FinishReason != genai.FinishReasonStop {
		log.Printf("LLM: Unexpected finish reason: %s", candidate.FinishReason)
	}

	if candidate == nil || candidate.Content == nil || len(candidate.Content.Parts) == 0 || candidate.Content.Parts[0] == nil {
		log.Println("LLM: No content returned from LLM (empty candidates or parts).")
		return nil, errors.New("no content returned from LLM")
	}

	return []byte(candidate.Content.Parts[0].Text), nil
}

func (s *GeminiService) GenerateContentWithResponse(ctx context.Context, prompt string, schema *genai.Schema, response interface{}) error {
	llmResponseBytes, err := s.GenerateContent(ctx, prompt, schema)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(llmResponseBytes, &response); err != nil {
		return fmt.Errorf("failed to parse LLM response: %w", err)
	}
	return nil
}
