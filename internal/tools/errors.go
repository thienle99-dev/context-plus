package tools

import (
	"fmt"
)

// ErrorCode represents standardized error codes
type ErrorCode string

const (
	ErrorCodeInvalidInput      ErrorCode = "INVALID_INPUT"
	ErrorCodeNotFound          ErrorCode = "NOT_FOUND"
	ErrorCodePermissionDenied  ErrorCode = "PERMISSION_DENIED"
	ErrorCodeTimeout           ErrorCode = "TIMEOUT"
	ErrorCodeDependencyFailed  ErrorCode = "DEPENDENCY_FAILED"
	ErrorCodeInternalError     ErrorCode = "INTERNAL_ERROR"
	ErrorCodeResourceExhausted ErrorCode = "RESOURCE_EXHAUSTED"
)

// ToolError represents a standardized error response
type ToolError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Hint    string    `json:"hint,omitempty"`
}

// Error implements the error interface
func (e *ToolError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("[%s] %s (Hint: %s)", e.Code, e.Message, e.Hint)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewToolError creates a new ToolError
func NewToolError(code ErrorCode, message string, hint string) *ToolError {
	return &ToolError{
		Code:    code,
		Message: message,
		Hint:    hint,
	}
}

// Common error constructors
func ErrInvalidInput(message string) *ToolError {
	return NewToolError(ErrorCodeInvalidInput, message, "Check the input parameters and try again")
}

func ErrNotFound(resource string) *ToolError {
	return NewToolError(ErrorCodeNotFound, resource+" not found", "Verify the resource exists and try again")
}

func ErrPermissionDenied(operation string) *ToolError {
	return NewToolError(ErrorCodePermissionDenied, "Permission denied: "+operation, "Check file permissions or sandboxing rules")
}

func ErrTimeout(operation string) *ToolError {
	return NewToolError(ErrorCodeTimeout, operation+" timed out", "Try reducing the scope or increasing timeout")
}

func ErrDependencyFailed(dependency string, err error) *ToolError {
	hint := "Check if " + dependency + " is available and configured correctly"
	return NewToolError(ErrorCodeDependencyFailed, dependency+" failed: "+err.Error(), hint)
}

func ErrInternal(err error) *ToolError {
	return NewToolError(ErrorCodeInternalError, "Internal error: "+err.Error(), "This is unexpected. Please report this issue")
}

func ErrResourceExhausted(resource string) *ToolError {
	return NewToolError(ErrorCodeResourceExhausted, resource+" exhausted", "Try reducing the request size or wait before retrying")
}
