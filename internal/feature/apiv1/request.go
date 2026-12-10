package apiv1

// bodyError is a client mistake in the request envelope (400 / 415).
type bodyError struct {
	status  int
	code    string
	message string
}

func (e *bodyError) Error() string { return e.message }
