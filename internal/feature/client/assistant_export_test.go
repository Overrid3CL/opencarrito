package client

import "context"

// AssistantProps expone assistantProps a los tests del paquete client_test.
func (h *Handler) AssistantProps(ctx context.Context) AssistantPropsDTO { return h.assistantProps(ctx) }
