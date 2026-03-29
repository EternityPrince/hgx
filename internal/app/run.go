package app

import (
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/output"
	"github.com/EternityPrince/hgx/internal/problem"
	"github.com/EternityPrince/hgx/internal/transport/httpclient"
	"github.com/EternityPrince/hgx/internal/transport/listenx"
	"github.com/EternityPrince/hgx/internal/transport/tcpx"
	"github.com/EternityPrince/hgx/internal/validate"
)

func Run(cmd domain.Command, stdin io.Reader, out io.Writer) error {
	if err := validate.Command(cmd); err != nil {
		return err
	}

	switch c := cmd.(type) {
	case domain.HTTPCommand:
		result, err := httpclient.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteHTTPResult(out, result, c.Output, c.TLS.ShowTLS)

	case domain.TCPCommand:
		result, err := tcpx.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteTCPResult(out, result, c.Output, c.TLS.ShowTLS)

	case domain.ListenCommand:
		result, err := listenx.Execute(c, stdin)
		if err != nil {
			return err
		}
		return output.WriteListenResult(out, result, c.Output)

	default:
		return problem.Validation(fmt.Sprintf("unsupported command type %T", cmd))
	}
}
