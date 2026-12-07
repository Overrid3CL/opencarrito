package assistant

import (
	"context"
	"log/slog"
)

// LogLLM es el driver de desarrollo (ASSISTANT_DRIVER=log): no llama a ningún
// proveedor, registra solo metadatos de la petición (nunca el texto del
// prompt, que lleva datos de clientes) y devuelve un texto fijo.
type LogLLM struct{}

func NewLogLLM() *LogLLM { return &LogLLM{} }

func (l *LogLLM) Complete(ctx context.Context, req Request) (Response, error) {
	slog.InfoContext(ctx, "assistant llm stub",
		"use_case", req.UseCase,
		"prompt_bytes", len(req.Prompt),
	)
	return Response{
		Text: "[Asistente de IA - modo desarrollo] Configura ASSISTANT_API_KEY y ASSISTANT_DRIVER=anthropic " +
			"para generar borradores reales.",
	}, nil
}
