package output

import (
	"fmt"
	"io"
	"os"

	"github.com/EternityPrince/hgx/internal/problem"
)

type outputTarget struct {
	writer   io.Writer
	colorize bool
	closeFn  func() error
}

func openOutputTarget(stdout io.Writer, outputFile string) (outputTarget, error) {
	if outputFile == "" {
		return outputTarget{
			writer:   stdout,
			colorize: isTerminalWriter(stdout),
		}, nil
	}

	file, err := os.Create(outputFile)
	if err != nil {
		return outputTarget{}, problem.OutputWrite(fmt.Sprintf("could not open output file %q", outputFile), err)
	}

	return outputTarget{
		writer:   file,
		colorize: false,
		closeFn:  file.Close,
	}, nil
}

func writePayload(target outputTarget, payload []byte) error {
	if _, err := target.writer.Write(payload); err != nil {
		return problem.OutputWrite("failed to write command output", err)
	}
	return nil
}

func closeOutputTarget(target outputTarget) error {
	if target.closeFn == nil {
		return nil
	}
	if err := target.closeFn(); err != nil {
		return problem.OutputWrite("failed to close output target", err)
	}
	return nil
}

func isTerminalWriter(out io.Writer) bool {
	file, ok := out.(*os.File)
	if !ok {
		return false
	}

	info, err := file.Stat()
	if err != nil {
		return false
	}

	return (info.Mode() & os.ModeCharDevice) != 0
}
