package apperr

import "fmt"

// Errores espejo de AppError (Rust): se serializan hacia el frontend como string plano.

type DatabaseError struct{ msg string }

func (e *DatabaseError) Error() string { return "Database error: " + e.msg }

// Database envuelve err preservando nil (los servicios lo devuelven directamente).
func Database(err error) error {
	if err == nil {
		return nil
	}
	return &DatabaseError{msg: err.Error()}
}

func Databasef(format string, a ...any) error {
	return &DatabaseError{msg: fmt.Sprintf(format, a...)}
}

type ValidationError struct{ msg string }

func (e *ValidationError) Error() string { return "Error de Validación: " + e.msg }

func Validation(format string, a ...any) error {
	return &ValidationError{msg: fmt.Sprintf(format, a...)}
}

type BiometricError struct{ msg string }

func (e *BiometricError) Error() string { return "Biometric service error: " + e.msg }

func Biometric(format string, a ...any) error {
	return &BiometricError{msg: fmt.Sprintf(format, a...)}
}

type InternalError struct{ msg string }

func (e *InternalError) Error() string { return "Internal error: " + e.msg }

func Internal(format string, a ...any) error {
	return &InternalError{msg: fmt.Sprintf(format, a...)}
}

// InternalText es para mensajes ya compuestos (evita reinterpretar '%').
func InternalText(msg string) error { return &InternalError{msg: msg} }

type NotFoundError struct{ msg string }

func (e *NotFoundError) Error() string { return "No encontrado: " + e.msg }

func NotFound(format string, a ...any) error {
	return &NotFoundError{msg: fmt.Sprintf(format, a...)}
}
