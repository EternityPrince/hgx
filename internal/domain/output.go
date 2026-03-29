package domain

type OutputFormat string

const (
	OutputFormatText OutputFormat = "text"
	OutputFormatJSON OutputFormat = "json"
)

type OutputOptions struct {
	Format       OutputFormat
	OutputFile   string
	Verbose      bool
	Pretty       bool
	Hex          bool
	IncludeMeta  bool
	Stream       bool
	Trace        bool
	DumpRequest  bool
	DumpResponse bool
}
