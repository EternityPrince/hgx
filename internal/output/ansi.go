package output

type styler struct {
	enabled bool
}

func newStyler(pretty bool, colorize bool) styler {
	return styler{
		enabled: pretty && colorize,
	}
}

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiRed     = "\033[31m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiBlue    = "\033[34m"
	ansiMagenta = "\033[35m"
	ansiCyan    = "\033[36m"
)

func (s styler) wrap(code, text string) string {
	if !s.enabled {
		return text
	}
	return code + text + ansiReset
}

func (s styler) statusLine(statusCode int, text string) string {
	switch statusCode / 100 {
	case 2, 3:
		return s.wrap(ansiBold+ansiGreen, text)
	case 4:
		return s.wrap(ansiBold+ansiYellow, text)
	case 5:
		return s.wrap(ansiBold+ansiRed, text)
	default:
		return s.wrap(ansiBold, text)
	}
}

func (s styler) label(text string) string {
	return s.wrap(ansiBold+ansiMagenta, text)
}

func (s styler) headerName(text string) string {
	return s.wrap(ansiBold+ansiBlue, text)
}

func (s styler) htmlTag(text string) string {
	return s.wrap(ansiCyan, text)
}

func (s styler) comment(text string) string {
	return s.wrap(ansiDim, text)
}
