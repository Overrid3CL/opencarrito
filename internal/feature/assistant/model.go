package assistant

import "time"

// Draft es lo que devuelve todo caso de uso: texto editable que la persona debe
// revisar. Nada de esto se persiste ni se envía a terceros por sí solo.
type Draft struct {
	Text       string
	Disclaimer string
}

// UsageRecord es una fila de assistant_usages: una por completion exitosa. No
// guarda el prompt ni el texto generado.
type UsageRecord struct {
	ID           string
	OrgID        string
	UserID       string
	UseCase      string
	InputTokens  int
	OutputTokens int
	CreatedAt    time.Time
}

// Status es lo que necesita una pantalla para decidir si ofrece el asistente y
// cuánto ha usado la organización este mes. Limit 0 significa sin tope.
type Status struct {
	Enabled bool
	Limit   int
	Used    int
}
