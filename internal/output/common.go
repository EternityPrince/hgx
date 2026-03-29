package output

import (
	"fmt"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func unsupportedOutputFormat(format domain.OutputFormat) error {
	return problem.Validation(fmt.Sprintf("unsupported output format %q", format))
}
