package domain

import "time"

type Command interface {
	isCommand()
}

type HTTPCommand struct {
	Method          string
	URL             string
	Headers         []Header
	QueryParams     []QueryParam
	Body            BodyInput
	Timeout         time.Duration
	FollowRedirects bool
	BasicAuth       string
	BearerToken     string
	TLS             TLSOptions
	Output          OutputOptions
}

func (HTTPCommand) isCommand() {}

type TCPCommand struct {
	Address        string
	Input          BodyInput
	ConnectTimeout time.Duration
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	Interactive    bool
	LineMode       bool
	HalfClose      bool
	KeepOpen       bool
	TLS            TLSOptions
	Output         OutputOptions
}

func (TCPCommand) isCommand() {}

type ListenCommand struct {
	BindAddress string
	Once        bool
	MaxConns    int
	ReadTimeout time.Duration
	Response    BodyInput
	Output      OutputOptions
}

func (ListenCommand) isCommand() {}

type Header struct {
	Key   string
	Value string
}

type QueryParam struct {
	Key   string
	Value string
}

type BodyInput struct {
	Kind  BodyInputKind
	Value string
}

type BodyInputKind string

const (
	BodyInputNone   BodyInputKind = "none"
	BodyInputString BodyInputKind = "string"
	BodyInputFile   BodyInputKind = "file"
	BodyInputStdin  BodyInputKind = "stdin"
)
