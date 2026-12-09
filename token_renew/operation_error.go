package token_renew

type operationError struct {
	operation error
	cause     error
}

func (e *operationError) Error() string {
	return e.operation.Error()
}

func (e *operationError) Unwrap() []error {
	return []error{e.operation, e.cause}
}
