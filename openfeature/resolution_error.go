package openfeature

import (
	"errors"
	"fmt"
)

// ErrorCode is a standardized identifier describing why a flag evaluation
// failed. Values correspond to the error codes defined by the OpenFeature
// specification and are reported alongside a resolution's reason so callers
// can handle failures programmatically instead of parsing error messages.
type ErrorCode string

// isValid reports whether c is one of the error codes defined by the
// OpenFeature specification. Empty or unrecognized values return false.
func (c ErrorCode) isValid() bool {
	switch c {
	case ProviderNotReadyCode, ProviderFatalCode, FlagNotFoundCode, ParseErrorCode,
		TypeMismatchCode, TargetingKeyMissingCode, InvalidContextCode, GeneralCode:
		return true
	default:
		return false
	}
}

const (
	// ProviderNotReadyCode - the value was resolved before the provider was ready.
	ProviderNotReadyCode ErrorCode = "PROVIDER_NOT_READY"
	// ProviderFatalCode - a fatal provider error occurred
	ProviderFatalCode ErrorCode = "PROVIDER_FATAL"
	// FlagNotFoundCode - the flag could not be found.
	FlagNotFoundCode ErrorCode = "FLAG_NOT_FOUND"
	// ParseErrorCode - an error was encountered parsing data, such as a flag configuration.
	ParseErrorCode ErrorCode = "PARSE_ERROR"
	// TypeMismatchCode - the type of the flag value does not match the expected type.
	TypeMismatchCode ErrorCode = "TYPE_MISMATCH"
	// TargetingKeyMissingCode - the provider requires a targeting key and one was not provided in the evaluation context.
	TargetingKeyMissingCode ErrorCode = "TARGETING_KEY_MISSING"
	// InvalidContextCode - the evaluation context does not meet provider requirements.
	InvalidContextCode ErrorCode = "INVALID_CONTEXT"
	// GeneralCode - the error was for a reason not enumerated above.
	GeneralCode ErrorCode = "GENERAL"
)

// ResolutionError is an enumerated error code with an optional message
type ResolutionError struct {
	// fields are unexported, this means providers are forced to create structs of this type using one of the constructors below.
	// this effectively emulates an enum
	code        ErrorCode
	message     string
	originalErr error
}

// Error implements the error interface for ResolutionError.
func (r ResolutionError) Error() string {
	// Avoid including original error message to prevent leaking internal details externally.
	return fmt.Sprintf("%s: %s", r.code, r.message)
}

// Unwrap allows access to the original error, if any.
func (r ResolutionError) Unwrap() error {
	return r.originalErr
}

// NewProviderNotReadyResolutionError constructs a resolution error with code PROVIDER_NOT_READY
//
// Explanation - The value was resolved before the provider was ready.
func NewProviderNotReadyResolutionError(msg string) ResolutionError {
	return newResolutionError(ProviderNotReadyCode, msg)
}

// NewFlagNotFoundResolutionError constructs a resolution error with code FLAG_NOT_FOUND
//
// Explanation - The flag could not be found.
func NewFlagNotFoundResolutionError(msg string) ResolutionError {
	return newResolutionError(FlagNotFoundCode, msg)
}

// NewParseErrorResolutionError constructs a resolution error with code PARSE_ERROR
//
// Explanation - An error was encountered parsing data, such as a flag configuration.
func NewParseErrorResolutionError(msg string, errs ...error) ResolutionError {
	return newResolutionError(ParseErrorCode, msg, errs...)
}

// NewTypeMismatchResolutionError constructs a resolution error with code TYPE_MISMATCH
//
// Explanation - The type of the flag value does not match the expected type.
func NewTypeMismatchResolutionError(msg string) ResolutionError {
	return newResolutionError(TypeMismatchCode, msg)
}

// NewTargetingKeyMissingResolutionError constructs a resolution error with code TARGETING_KEY_MISSING
//
// Explanation - The provider requires a targeting key and one was not provided in the evaluation context.
func NewTargetingKeyMissingResolutionError(msg string) ResolutionError {
	return newResolutionError(TargetingKeyMissingCode, msg)
}

// NewInvalidContextResolutionError constructs a resolution error with code INVALID_CONTEXT
//
// Explanation - The evaluation context does not meet provider requirements.
func NewInvalidContextResolutionError(msg string) ResolutionError {
	return newResolutionError(InvalidContextCode, msg)
}

// NewProviderFatalResolutionError constructs a resolution error with code PROVIDER_FATAL
//
// Explanation - The provider is in an irrecoverable error state.
func NewProviderFatalResolutionError(msg string) ResolutionError {
	return newResolutionError(ProviderFatalCode, msg)
}

// NewGeneralResolutionError constructs a resolution error with code GENERAL
//
// Explanation - The error was for a reason not enumerated above.
func NewGeneralResolutionError(msg string, errs ...error) ResolutionError {
	return newResolutionError(GeneralCode, msg, errs...)
}

// NewResolutionError constructs a resolution error with the given code.
// Codes that are not part of the specification are replaced with GENERAL,
// so providers cannot expose invalid codes to end users.
// An optional wrapped cause can be supplied so errors.Is/errors.As keep
// working across conversions.
func NewResolutionError(code ErrorCode, msg string, errs ...error) ResolutionError {
	if !code.isValid() {
		code = GeneralCode
	}
	return newResolutionError(code, msg, errs...)
}

// newResolutionError is a helper to create a ResolutionError with an optional original error.
func newResolutionError(code ErrorCode, msg string, errs ...error) ResolutionError {
	var originalErr error
	switch len(errs) {
	case 0:
		originalErr = nil // being explicit
	case 1:
		originalErr = errs[0]
	default:
		originalErr = errors.Join(errs...)
	}
	return ResolutionError{
		code:        code,
		message:     msg,
		originalErr: originalErr,
	}
}

// ProviderInitError represents an error that occurs during provider initialization.
type ProviderInitError struct {
	ErrorCode ErrorCode // Field to store the specific error code
	Message   string    // Custom error message
}

// Error implements the error interface for ProviderInitError.
func (e *ProviderInitError) Error() string {
	return fmt.Sprintf("ProviderInitError: %s (code: %s)", e.Message, e.ErrorCode)
}

var (
	// ProviderNotReadyError signifies that an operation failed because the provider is in a NOT_READY state.
	ProviderNotReadyError = NewProviderNotReadyResolutionError("provider not yet initialized")
	// ProviderFatalError signifies that an operation failed because the provider is in a FATAL state.
	ProviderFatalError = NewProviderFatalResolutionError("provider is in an irrecoverable error state")
)
