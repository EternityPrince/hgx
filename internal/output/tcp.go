package output

import (
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type tcpRenderOptions struct {
	ShowTLS  bool
	Colorize bool
	Hex      bool
}

func WriteTCPResult(stdout io.Writer, result domain.TCPResult, opts domain.OutputOptions, showTLS bool) (err error) {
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

	payload, err := formatTCPResult(result, opts, tcpRenderOptions{
		ShowTLS:  showTLS,
		Colorize: target.colorize,
		Hex:      opts.Hex,
	})
	if err != nil {
		return err
	}

	return writePayload(target, payload)
}

func formatTCPResult(result domain.TCPResult, opts domain.OutputOptions, render tcpRenderOptions) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		return formatTCPText(result, opts, render), nil
	case domain.OutputFormatJSON:
		return formatTCPJSON(result, opts, render)
	default:
		return nil, problem.Validation(fmt.Sprintf("unsupported output format %q", opts.Format))
	}
}
