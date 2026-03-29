package output

import (
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type listenRenderOptions struct {
	ShowTLS  bool
	Colorize bool
	Hex      bool
}

func WriteListenResult(stdout io.Writer, result domain.ListenResult, opts domain.OutputOptions, showTLS bool) (err error) {
	target, err := openOutputTarget(stdout, opts.OutputFile)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := closeOutputTarget(target)
		if err == nil {
			err = closeErr
		}
	}()

	payload, err := formatListenResult(result, opts, listenRenderOptions{
		ShowTLS:  showTLS,
		Colorize: target.colorize,
		Hex:      opts.Hex,
	})
	if err != nil {
		return err
	}

	return writePayload(target, payload)
}

func formatListenResult(result domain.ListenResult, opts domain.OutputOptions, render listenRenderOptions) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		return formatListenText(result, opts, render), nil
	case domain.OutputFormatJSON:
		return formatListenJSON(result, opts, render)
	default:
		return nil, problem.Validation(fmt.Sprintf("unsupported output format %q", opts.Format))
	}
}
