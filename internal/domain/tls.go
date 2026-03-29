package domain

import "time"

type TLSOptions struct {
	Enabled    bool
	Insecure   bool
	CAFile     string
	CertFile   string
	KeyFile    string
	ServerName string
	ShowTLS    bool
	MinVersion string
	MaxVersion string
}

type TLSInfo struct {
	Version     string
	CipherSuite string
	ServerName  string
	PeerSubject string
	PeerIssuer  string
	ValidFrom   time.Time
	ValidUntil  time.Time
}
