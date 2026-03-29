package problem

import (
	"errors"
	"strings"
)

type Kind string

const (
	KindInput                 Kind = "input_error"
	KindValidation            Kind = "validation_error"
	KindRequestBuild          Kind = "request_build_error"
	KindConnectTimeout        Kind = "connect_timeout"
	KindWriteTimeout          Kind = "write_timeout"
	KindReadTimeout           Kind = "read_timeout"
	KindTLSHandshake          Kind = "tls_handshake_error"
	KindCertificateValidation Kind = "certificate_validation_error"
	KindOutputWrite           Kind = "output_write_error"
	KindNotImplemented        Kind = "not_implemented"
)

type Error struct {
	Kind    Kind
	Message string
	Err     error
}

func New(kind Kind, message string) *Error {
	return &Error{
		Kind:    kind,
		Message: message,
	}
}

func Wrap(kind Kind, message string, err error) *Error {
	return &Error{
		Kind:    kind,
		Message: message,
		Err:     err,
	}
}

func Input(message string) error {
	return New(KindInput, message)
}

func Validation(message string) error {
	return New(KindValidation, message)
}

func RequestBuild(message string, err error) error {
	return Wrap(KindRequestBuild, message, err)
}

func ConnectTimeout(message string, err error) error {
	return Wrap(KindConnectTimeout, message, err)
}

func WriteTimeout(message string, err error) error {
	return Wrap(KindWriteTimeout, message, err)
}

func ReadTimeout(message string, err error) error {
	return Wrap(KindReadTimeout, message, err)
}

func TLSHandshake(message string, err error) error {
	return Wrap(KindTLSHandshake, message, err)
}

func CertificateValidation(message string, err error) error {
	return Wrap(KindCertificateValidation, message, err)
}

func OutputWrite(message string, err error) error {
	return Wrap(KindOutputWrite, message, err)
}

func NotImplemented(message string) error {
	return New(KindNotImplemented, message)
}

func (e *Error) Error() string {
	label := e.Kind.Label()
	message := strings.TrimSpace(e.Message)

	if message == "" && e.Err != nil {
		message = strings.TrimSpace(e.Err.Error())
	}

	if e.Err != nil {
		cause := strings.TrimSpace(e.Err.Error())
		if cause != "" && cause != message {
			if message != "" {
				message += ": " + cause
			} else {
				message = cause
			}
		}
	}

	switch {
	case label == "":
		return message
	case message == "":
		return label
	default:
		return label + ": " + message
	}
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (k Kind) Label() string {
	switch k {
	case KindInput:
		return "input error"
	case KindValidation:
		return "validation error"
	case KindRequestBuild:
		return "request build error"
	case KindConnectTimeout:
		return "connect timeout"
	case KindWriteTimeout:
		return "write timeout"
	case KindReadTimeout:
		return "read timeout"
	case KindTLSHandshake:
		return "TLS handshake error"
	case KindCertificateValidation:
		return "certificate validation error"
	case KindOutputWrite:
		return "output write error"
	case KindNotImplemented:
		return "not implemented"
	default:
		return ""
	}
}

func KindOf(err error) Kind {
	var target *Error
	if errors.As(err, &target) {
		return target.Kind
	}
	return ""
}

func IsKind(err error, kind Kind) bool {
	return KindOf(err) == kind
}
