package assistant

import "context"

// FakeLLM es el driver determinista para tests y desarrollo
// (ASSISTANT_DRIVER=fake). Nunca toca la red.
type FakeLLM struct{}

func NewFakeLLM() *FakeLLM { return &FakeLLM{} }

const (
	fakeClientSummaryText = "Cliente activo desde hace varios meses. Resumen de prueba generado por el driver fake: " +
		"revisa los datos de contacto y las sedes antes de la próxima gestión."
	fakeGenericText = "Borrador de prueba generado por el driver fake del asistente de IA."
)

// Tokens deterministas distintos de cero para que los registros de uso y los
// tests tengan algo que verificar.
const (
	fakeInputTokens  = 120
	fakeOutputTokens = 60
)

func (f *FakeLLM) Complete(_ context.Context, req Request) (Response, error) {
	text := fakeGenericText
	if req.UseCase == UseCaseClientSummary {
		text = fakeClientSummaryText
	}
	return Response{Text: text, InputTokens: fakeInputTokens, OutputTokens: fakeOutputTokens}, nil
}
