package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AnthropicConfig configura el adaptador HTTP de la Messages API de Anthropic.
// Se usa net/http directo (sin SDK en go.mod).
type AnthropicConfig struct {
	APIKey     string
	Model      string
	BaseURL    string // por defecto https://api.anthropic.com
	Timeout    time.Duration
	HTTPClient *http.Client
}

const (
	defaultAnthropicBaseURL = "https://api.anthropic.com"
	// anthropicVersion es el valor de la cabecera anthropic-version de la
	// Messages API.
	anthropicVersion = "2023-06-01"
	// DefaultAnthropicModel es el modelo más capaz vigente. Se puede bajar a
	// claude-sonnet-5-5 o claude-haiku-5-5 con ASSISTANT_MODEL por coste.
	DefaultAnthropicModel = "claude-opus-5-5"

	defaultMaxTokens = 4096
	// maxResponseBytes acota la lectura de la respuesta del proveedor.
	maxResponseBytes = 4 << 20
)

// AnthropicLLM implementa LLM sobre POST /v1/messages.
type AnthropicLLM struct {
	cfg AnthropicConfig
}

func NewAnthropicLLM(cfg AnthropicConfig) *AnthropicLLM {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultAnthropicBaseURL
	}
	if cfg.Model == "" {
		cfg.Model = DefaultAnthropicModel
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.Timeout}
	}
	return &AnthropicLLM{cfg: cfg}
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// anthropicOutputConfig fija el esfuerzo en "low": son borradores cortos, no
// trabajo agéntico, y un esfuerzo bajo recorta latencia y coste. `thinking` y
// los parámetros de muestreo (temperature, top_p, top_k) se omiten a propósito:
// los modelos actuales rechazan los segundos con 400 y piensan de forma
// adaptativa por defecto.
type anthropicOutputConfig struct {
	Effort string `json:"effort,omitempty"`
}

type anthropicRequest struct {
	Model        string                 `json:"model"`
	MaxTokens    int                    `json:"max_tokens"`
	System       string                 `json:"system,omitempty"`
	Messages     []anthropicMessage     `json:"messages"`
	OutputConfig *anthropicOutputConfig `json:"output_config,omitempty"`
}

type anthropicContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicResponse struct {
	Content    []anthropicContentBlock `json:"content"`
	StopReason string                  `json:"stop_reason"`
	Usage      anthropicUsage          `json:"usage"`
}

type anthropicErrorBody struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Complete llama al proveedor. Nunca registra la API key ni el contenido del
// prompt; los errores llevan solo el status y el mensaje del proveedor.
func (a *AnthropicLLM) Complete(ctx context.Context, req Request) (Response, error) {
	if a.cfg.APIKey == "" {
		return Response{}, NewPermanentError(errors.New("anthropic: missing API key"))
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	body, err := json.Marshal(anthropicRequest{
		Model:        a.cfg.Model,
		MaxTokens:    maxTokens,
		System:       req.System,
		Messages:     []anthropicMessage{{Role: "user", Content: req.Prompt}},
		OutputConfig: &anthropicOutputConfig{Effort: "low"},
	})
	if err != nil {
		return Response{}, NewPermanentError(fmt.Errorf("anthropic: encode request: %w", err))
	}

	url := strings.TrimRight(a.cfg.BaseURL, "/") + "/v1/messages"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Response{}, NewPermanentError(fmt.Errorf("anthropic: build request: %w", err))
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", a.cfg.APIKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	resp, err := a.cfg.HTTPClient.Do(httpReq)
	if err != nil {
		// Fallo de red (incluido timeout o contexto vencido): reintentable.
		// err puede incluir la URL pero nunca cabeceras ni cuerpo.
		return Response{}, NewRetryableError(fmt.Errorf("anthropic: request failed: %w", err))
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return parseAnthropicSuccess(respBody)
	}

	msgText := fmt.Sprintf("anthropic: http %d", resp.StatusCode)
	var out anthropicErrorBody
	if json.Unmarshal(respBody, &out) == nil && out.Error.Message != "" {
		msgText = fmt.Sprintf("anthropic: http %d: %s", resp.StatusCode, out.Error.Message)
	}
	if isRetryableStatus(resp.StatusCode) {
		return Response{}, NewRetryableError(errors.New(msgText))
	}
	return Response{}, NewPermanentError(errors.New(msgText))
}

// isRetryableStatus: 408/409 (transitorios), 429 (rate_limit_error), 5xx
// (api_error) y 529 (overloaded_error) pueden funcionar al reintentar; el resto
// de 4xx (400/401/403/404/413) no.
func isRetryableStatus(code int) bool {
	return code == http.StatusRequestTimeout || code == http.StatusConflict ||
		code == http.StatusTooManyRequests || code >= 500
}

func parseAnthropicSuccess(respBody []byte) (Response, error) {
	var out anthropicResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return Response{}, NewRetryableError(fmt.Errorf("anthropic: decode response: %w", err))
	}
	if out.StopReason == "refusal" {
		// Los clasificadores de seguridad declinaron la petición: reintentar
		// el mismo prompt no cambia el resultado.
		return Response{}, NewPermanentError(errors.New("anthropic: the model declined the request"))
	}
	var text strings.Builder
	for _, block := range out.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		// Sin texto (p. ej. max_tokens agotado pensando): no hay borrador que
		// devolver ni uso que registrar.
		return Response{}, NewRetryableError(fmt.Errorf("anthropic: empty response (stop_reason=%q)", out.StopReason))
	}
	return Response{
		Text:         text.String(),
		InputTokens:  out.Usage.InputTokens,
		OutputTokens: out.Usage.OutputTokens,
	}, nil
}
