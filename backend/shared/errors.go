package shared

import "errors"

// Domain-wide sentinel errors.
var (
	ErrNotFound          = errors.New("resource not found")
	ErrScanInProgress    = errors.New("a scan is already in progress")
	ErrScanNotRunning    = errors.New("no scan is currently running")
	ErrProtectedPath     = errors.New("path is protected and cannot be modified")
	ErrUnauthorizedOp    = errors.New("explicit user authorization is required for destructive operations")
	ErrInaccessiblePath  = errors.New("path is inaccessible")
	ErrInvalidArgument   = errors.New("invalid argument")
	ErrNotImplemented    = errors.New("feature not yet implemented")
	ErrFileStateChanged  = errors.New("file state changed since scan")
	ErrSymlinkEscape     = errors.New("symlink or junction points outside allowed scope")
)

// AppError wraps an error with a structured code and human-readable message.
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a structured application error.
func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
