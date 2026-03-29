package app

import (
	"fmt"
	"io"

	"github.com/EternityPrince/hgx/internal/domain"
)

func Run(cmd domain.Command, out io.Writer) error {
	switch c := cmd.(type) {
	case domain.HTTPCommand:
		_, err := fmt.Fprintf(out, "http command parsed: method=%s url=%s\n", c.Method, c.URL)
		return err
	case domain.TCPCommand:
		_, err := fmt.Fprintf(out, "tcp command parsed: address=%s\n", c.Address)
		return err
	case domain.ListenCommand:
		_, err := fmt.Fprintf(out, "listen command parsed: bind=%s\n", c.BindAddress)
		return err
	default:
		return fmt.Errorf("unsupported command type %T", cmd)
	}
}
