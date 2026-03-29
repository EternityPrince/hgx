package domain

type TLSOptions struct {
	Enabled bool
	Insecure bool
	CAFile string
	CertFile   string
	KeyFile    string
	ServerName string
	ShowTLS    bool
	MinVersion string
	MaxVersion string
}
