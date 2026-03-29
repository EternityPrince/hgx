package validate

import (
	"fmt"
	"strings"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/tlsutil"
)

func Command(cmd domain.Command) error {
	switch c := cmd.(type) {
	case domain.HTTPCommand:
		return validateHTTP(c)
	case domain.TCPCommand:
		return validateTCP(c)
	case domain.ListenCommand:
		return validateListen(c)
	default:
		return problem.Validation(fmt.Sprintf("unsupported command type %T", cmd))
	}
}

func validateHTTP(cmd domain.HTTPCommand) error {
	if strings.TrimSpace(cmd.URL) == "" {
		return problem.Validation("http URL must not be empty")
	}
	if strings.TrimSpace(cmd.Method) == "" {
		return problem.Validation("http method must not be empty")
	}
	if cmd.CookieJarFile != "" && cmd.SessionFile != "" {
		return problem.Validation("http cookie jar and session cannot be used together")
	}
	for _, cookie := range cmd.Cookies {
		if strings.TrimSpace(cookie.Name) == "" {
			return problem.Validation("http cookie name must not be empty")
		}
	}
	if err := validateHTTPForm(cmd.Form); err != nil {
		return err
	}
	if cmd.BasicAuth != "" && cmd.BearerToken != "" {
		return problem.Validation("basic and bearer auth cannot be used together")
	}
	if cmd.BasicAuth != "" {
		user, _, ok := strings.Cut(cmd.BasicAuth, ":")
		if !ok || strings.TrimSpace(user) == "" {
			return problem.Validation("basic auth must be in user:pass form")
		}
	}
	if err := tlsutil.ValidateOptions(cmd.TLS); err != nil {
		return err
	}

	return validateBodyInput("http body", cmd.Body, true)
}

func validateHTTPForm(form domain.HTTPForm) error {
	if !form.Enabled {
		if len(form.Fields) > 0 || len(form.Files) > 0 {
			return problem.Validation("http form fields/files require form mode")
		}
		return nil
	}

	for _, field := range form.Fields {
		if strings.TrimSpace(field.Name) == "" {
			return problem.Validation("http form field name must not be empty")
		}
	}

	for _, file := range form.Files {
		if strings.TrimSpace(file.Name) == "" {
			return problem.Validation("http form file field name must not be empty")
		}
		if strings.TrimSpace(file.Path) == "" {
			return problem.Validation("http form file path must not be empty")
		}
	}

	return nil
}

func validateTCP(cmd domain.TCPCommand) error {
	if strings.TrimSpace(cmd.Address) == "" {
		return problem.Validation("tcp address must not be empty")
	}
	if err := validateBodyInput("tcp input", cmd.Input, true); err != nil {
		return err
	}
	if cmd.Interactive && cmd.Input.Kind != domain.BodyInputNone {
		return problem.Validation("interactive tcp mode cannot be combined with --send, --send-file, or --stdin")
	}
	if cmd.LineMode && !cmd.Interactive && cmd.Input.Kind != domain.BodyInputStdin {
		return problem.Validation("tcp line mode requires --interactive or --stdin")
	}
	if cmd.HalfClose && cmd.KeepOpen {
		return problem.Validation("tcp half-close cannot be combined with keep-open")
	}

	if !cmd.TLS.Enabled {
		if hasTCPExtraTLSOptions(cmd.TLS) {
			return problem.Validation("tcp TLS options require --tls")
		}
		return nil
	}

	if err := tlsutil.ValidateOptions(cmd.TLS); err != nil {
		return err
	}

	return nil
}

func hasTCPExtraTLSOptions(opts domain.TLSOptions) bool {
	return opts.Insecure ||
		opts.CAFile != "" ||
		opts.CertFile != "" ||
		opts.KeyFile != "" ||
		opts.ServerName != "" ||
		opts.ShowTLS ||
		opts.MinVersion != "" ||
		opts.MaxVersion != ""
}

func validateListen(cmd domain.ListenCommand) error {
	if strings.TrimSpace(cmd.BindAddress) == "" {
		return problem.Validation("listen bind address must not be empty")
	}
	if cmd.MaxConns < 1 {
		return problem.Validation("listen max-conns must be >= 1")
	}
	if !cmd.TLS.Enabled {
		if hasListenExtraTLSOptions(cmd.TLS) {
			return problem.Validation("listen TLS options require --tls")
		}
	} else {
		if err := tlsutil.ValidateServerOptions(cmd.TLS); err != nil {
			return err
		}
	}

	return validateBodyInput("listen response", cmd.Response, false)
}

func hasListenExtraTLSOptions(opts domain.TLSOptions) bool {
	return opts.Insecure ||
		opts.CAFile != "" ||
		opts.CertFile != "" ||
		opts.KeyFile != "" ||
		opts.ServerName != "" ||
		opts.ShowTLS ||
		opts.MinVersion != "" ||
		opts.MaxVersion != ""
}

func validateBodyInput(name string, input domain.BodyInput, allowStdin bool) error {
	switch input.Kind {
	case domain.BodyInputNone:
		if strings.TrimSpace(input.Value) != "" {
			return problem.Validation(name + " must not include a value when no source is selected")
		}
		return nil

	case domain.BodyInputString, domain.BodyInputFile:
		if strings.TrimSpace(input.Value) == "" {
			return problem.Validation(name + " source must not be empty")
		}
		return nil

	case domain.BodyInputStdin:
		if !allowStdin {
			return problem.Validation(name + " does not support stdin")
		}
		if strings.TrimSpace(input.Value) != "" {
			return problem.Validation(name + " stdin source must not include a value")
		}
		return nil

	default:
		return problem.Validation(fmt.Sprintf("%s uses unsupported source kind %q", name, input.Kind))
	}
}
