package domain

type ErrorKind int

const (
	ErrorKindInvalid ErrorKind = iota + 1
	ErrorKindNotFound
)

type AppError struct {
	Kind    ErrorKind
	Message string
}

func (e *AppError) Error() string { return e.Message }

var (
	ErrInvalidTitle       = &AppError{Kind: ErrorKindInvalid, Message: "invalid title"}
	ErrNotFound           = &AppError{Kind: ErrorKindNotFound, Message: "todo not found"}
	ErrInvalidStatus      = &AppError{Kind: ErrorKindInvalid, Message: "invalid status"}
	ErrInvalidDescription = &AppError{Kind: ErrorKindInvalid, Message: "invalid description"}
)
