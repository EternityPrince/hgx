package domain

import "time"

type HTTPTrace struct {
	DNSDuration          time.Duration
	ConnectDuration      time.Duration
	TLSHandshakeDuration time.Duration
	Hops                 []HTTPTraceHop
}

type HTTPTraceHop struct {
	URL               string
	Method            string
	Status            string
	Duration          time.Duration
	FirstByteDuration time.Duration
	RemoteAddr        string
	ReusedConn        bool
	WasIdleConn       bool
	IdleTime          time.Duration
	Request           []byte
	Response          []byte
}
