package output

import (
	"bytes"
	"fmt"

	"github.com/EternityPrince/hgx/internal/domain"
)

func shouldShowMeta(opts domain.OutputOptions) bool {
	return opts.IncludeMeta || opts.Verbose
}

func writeSectionTitle(out *bytes.Buffer, style styler, title string) {
	_, _ = fmt.Fprintln(out, style.label(title))
}

func writeSectionLine(out *bytes.Buffer, style styler, key string, value interface{}) {
	_, _ = fmt.Fprintf(out, "%s %v\n", style.label(key), value)
}

func writePayloadSection(out *bytes.Buffer, style styler, label string, payload []byte, hexMode bool) {
	_, _ = fmt.Fprintf(out, "%s (%d bytes)\n", style.label(label), len(payload))

	formatted := payloadForText(payload, hexMode)
	if len(formatted) == 0 {
		return
	}

	_, _ = out.Write(formatted)
	if formatted[len(formatted)-1] != '\n' {
		_, _ = fmt.Fprintln(out)
	}
}

func writeRawDumpSection(out *bytes.Buffer, style styler, title string, dump []byte) {
	if len(dump) == 0 {
		return
	}

	writeSectionTitle(out, style, title)
	_, _ = out.Write(dump)
	if dump[len(dump)-1] != '\n' {
		_, _ = fmt.Fprintln(out)
	}
}
