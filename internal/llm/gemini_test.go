package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
	"miniflux-digest/internal/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGeminiRequestOptions(t *testing.T) {
	for _, tc := range []struct {
		name         string
		config       config.ConfigAI
		wantModel    string
		wantThinking string
	}{
		{name: "defaults", wantModel: "gemini-3.5-flash-lite"},
		{
			name:         "configured",
			config:       config.ConfigAI{Model: "gemini-4-hydrogen", ThinkingLevel: "low"},
			wantModel:    "gemini-4-hydrogen",
			wantThinking: "LOW",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var request struct {
				GenerationConfig struct {
					ResponseMIMEType string
					ResponseSchema   genai.Schema
					Temperature      json.RawMessage
					ThinkingConfig   *struct{ ThinkingLevel string }
				}
			}
			var path string
			client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
				APIKey:  "test-key",
				Backend: genai.BackendGeminiAPI,
				HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					path = req.URL.Path
					if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
						return nil, err
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": {"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}]}`)),
					}, nil
				})},
			})
			require.NoError(t, err)
			service, err := NewGeminiService(tc.config)
			require.NoError(t, err)
			service.(*GeminiService).client = client.Models

			_, err = service.GenerateContent(context.Background(), "test prompt", &genai.Schema{Type: genai.TypeObject})
			require.NoError(t, err)
			require.True(t, strings.HasSuffix(path, "/models/"+tc.wantModel+":generateContent"), path)
			require.Equal(t, "application/json", request.GenerationConfig.ResponseMIMEType)
			require.Equal(t, genai.TypeObject, request.GenerationConfig.ResponseSchema.Type)
			require.Nil(t, request.GenerationConfig.Temperature)
			if tc.wantThinking == "" {
				require.Nil(t, request.GenerationConfig.ThinkingConfig)
			} else {
				require.NotNil(t, request.GenerationConfig.ThinkingConfig)
				require.Equal(t, tc.wantThinking, request.GenerationConfig.ThinkingConfig.ThinkingLevel)
			}
		})
	}
}

func TestGenerateContentWithRetry(t *testing.T) {
	mockClient := &mockModelClient{}
	var slept time.Duration
	service := &GeminiService{
		client:    mockClient,
		modelName: "test-model",
		sleep: func(d time.Duration) {
			slept += d
		},
	}

	attempts := 0
	mockClient.GenerateContentFunc = func(ctx context.Context, model string, parts []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
		attempts++
		if attempts <= 2 {
			return nil, genai.APIError{Code: 503, Message: "Model overloaded"}
		}
		return &genai.GenerateContentResponse{}, nil
	}

	_, err := service.generateContentWithRetry(context.Background(), "test prompt", nil)

	if err != nil {
		t.Fatalf("Expected generateContentWithRetry to succeed, but it failed: %v", err)
	}

	if mockClient.callCount != 3 {
		t.Errorf("Expected GenerateContent to be called 3 times, but it was called %d times", mockClient.callCount)
	}

	expectedSleep := 3 * time.Second // 1s + 2s
	if slept != expectedSleep {
		t.Errorf("Expected to sleep for %v, but slept for %v", expectedSleep, slept)
	}
}

func TestGenerateContentWithRetry_NonRecoverableError(t *testing.T) {
	mockClient := &mockModelClient{}
	var slept time.Duration
	service := &GeminiService{
		client:    mockClient,
		modelName: "test-model",
		sleep: func(d time.Duration) {
			slept += d
		},
	}

	mockClient.GenerateContentFunc = func(ctx context.Context, model string, parts []*genai.Content, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
		return nil, errors.New("a non-recoverable error")
	}

	_, err := service.generateContentWithRetry(context.Background(), "test prompt", nil)

	if err == nil {
		t.Fatal("Expected generateContentWithRetry to fail, but it succeeded")
	}

	if mockClient.callCount != 1 {
		t.Errorf("Expected GenerateContent to be called 1 time, but it was called %d times", mockClient.callCount)
	}

	if slept != 0 {
		t.Errorf("Expected not to sleep, but slept for %v", slept)
	}
}
