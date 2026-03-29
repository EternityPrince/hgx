package cli

import (
	"fmt"
	"strings"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func Parse(args []string) (domain.Command, error) {
	if len(args) == 0 {
		return nil, problem.Input("usage: hgx <http|tcp|listen>")
	}

	first := strings.ToLower(strings.TrimSpace(args[0]))
	switch first {
	case "-h", "--help":
		return nil, &HelpError{Text: rootHelp()}
	case "help":
		topic := ""
		if len(args) > 1 {
			topic = args[1]
		}
		text, err := helpForTopic(topic)
		if err != nil {
			return nil, problem.Input(err.Error())
		}
		return nil, &HelpError{Text: text}
	}

	switch args[0] {
	case "http":
		return wrapParseError(parseHTTP(args[1:]))
	case "tcp":
		return wrapParseError(parseTCP(args[1:]))
	case "listen":
		return wrapParseError(parseListen(args[1:]))
	default:
		return nil, problem.Input(fmt.Sprintf("unknown subcommand: %s", args[0]))
	}
}

func wrapParseError(cmd domain.Command, err error) (domain.Command, error) {
	if err == nil {
		return cmd, nil
	}
	if IsHelp(err) {
		return nil, err
	}
	if problem.KindOf(err) != "" {
		return nil, err
	}
	return nil, problem.Input(err.Error())
}
