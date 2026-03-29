package output

import (
	"fmt"
	"io"
	"sort"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type httpRenderOptions struct {
	ShowTLS  bool
	Colorize bool
}

func WriteHTTPResult(stdout io.Writer, result domain.HTTPResult, opts domain.OutputOptions, showTLS bool) (err error) {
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

	payload, err := formatHTTPResult(result, opts, httpRenderOptions{
		ShowTLS:  showTLS,
		Colorize: target.colorize,
	})
	if err != nil {
		return err
	}

	return writePayload(target, payload)
}

func formatHTTPResult(result domain.HTTPResult, opts domain.OutputOptions, render httpRenderOptions) ([]byte, error) {
	switch opts.Format {
	case domain.OutputFormatText:
		return formatHTTPText(result, opts, render), nil
	case domain.OutputFormatJSON:
		return formatHTTPJSON(result, opts, render)
	default:
		return nil, problem.Validation(fmt.Sprintf("unsupported output format %q", opts.Format))
	}
}

func sortedHeaders(headers []domain.Header) []domain.Header {
	sorted := append([]domain.Header(nil), headers...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Key == sorted[j].Key {
			return sorted[i].Value < sorted[j].Value
		}
		return sorted[i].Key < sorted[j].Key
	})
	return sorted
}
