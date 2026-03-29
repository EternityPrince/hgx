package input

import (
	"fmt"
	"io"
	"os"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func ResolveBody(spec domain.BodyInput, stdin io.Reader) ([]byte, error) {
	switch spec.Kind {
	case domain.BodyInputNone:
		return nil, nil

	case domain.BodyInputString:
		return []byte(spec.Value), nil

	case domain.BodyInputFile:
		data, err := os.ReadFile(spec.Value)
		if err != nil {
			return nil, problem.Input(fmt.Sprintf("could not read body file %q: %v", spec.Value, err))
		}
		return data, nil

	case domain.BodyInputStdin:
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, problem.Input(fmt.Sprintf("could not read request body from stdin: %v", err))
		}
		return data, nil

	default:
		return nil, problem.Validation(fmt.Sprintf("unsupported body input kind %q", spec.Kind))
	}
}
