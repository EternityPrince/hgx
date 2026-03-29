package domain

import "time"

type HTTPResult struct {
	StatusCode   int
	Status       string
	Proto        string
	Headers      []Header
	Cookies      []Cookie
	Body         []byte
	Duration     time.Duration
	FinalURL     string
	TLS          *TLSInfo
	Trace        *HTTPTrace
	RequestDump  []byte
	ResponseDump []byte
}

type TCPResult struct {
	Address  string
	Sent     []byte
	Received []byte
	Duration time.Duration
	TLS      *TLSInfo
}

type ListenResult struct {
	LocalAddress string
	Connections  []ListenEvent
	Duration     time.Duration
}

type ListenEvent struct {
	Index         int
	LocalAddress  string
	RemoteAddress string
	AcceptedAt    time.Time
	ReceivedBytes int
	Payload       []byte
	SentBytes     int
	Response      []byte
	TLS           *TLSInfo
}
