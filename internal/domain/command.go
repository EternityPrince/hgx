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
	Cookies         []Cookie
	CookieJarFile   string
	SessionFile     string
	Body            BodyInput
	Form            HTTPForm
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
	TLS         TLSOptions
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

type Cookie struct {
	Name     string
	Value    string
	Domain   string
	Path     string
	Expires  time.Time
	Secure   bool
	HTTPOnly bool
	HostOnly bool
}

type HTTPForm struct {
	Enabled bool
	Fields  []HTTPFormField
	Files   []HTTPFormFile
}

type HTTPFormField struct {
	Name  string
	Value string
}

type HTTPFormFile struct {
	Name string
	Path string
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
