package validate

import (
	"testing"
	"time"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func TestCommandValidation(t *testing.T) {
	tests := []struct {
		name     string
		cmd      domain.Command
		wantErr  string
		wantKind problem.Kind
	}{
		{
			name: "valid http command",
			cmd: domain.HTTPCommand{
				Method:  "GET",
				URL:     "https://example.com",
				Timeout: time.Second,
				Body:    domain.BodyInput{Kind: domain.BodyInputNone},
			},
		},
		{
			name: "valid tcp command",
			cmd: domain.TCPCommand{
				Address: "localhost:9000",
				Input:   domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
			},
		},
		{
			name: "valid listen command",
			cmd: domain.ListenCommand{
				BindAddress: ":8080",
				MaxConns:    2,
				Response:    domain.BodyInput{Kind: domain.BodyInputString, Value: "ok"},
			},
		},
		{
			name: "http empty url",
			cmd: domain.HTTPCommand{
				Method: "GET",
				Body:   domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: http URL must not be empty",
			wantKind: problem.KindValidation,
		},
		{
			name: "http empty method",
			cmd: domain.HTTPCommand{
				URL:  "https://example.com",
				Body: domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: http method must not be empty",
			wantKind: problem.KindValidation,
		},
		{
			name: "http auth conflict",
			cmd: domain.HTTPCommand{
				Method:      "GET",
				URL:         "https://example.com",
				BasicAuth:   "user:pass",
				BearerToken: "token",
				Body:        domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: basic and bearer auth cannot be used together",
			wantKind: problem.KindValidation,
		},
		{
			name: "http invalid basic auth",
			cmd: domain.HTTPCommand{
				Method:    "GET",
				URL:       "https://example.com",
				BasicAuth: "broken",
				Body:      domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: basic auth must be in user:pass form",
			wantKind: problem.KindValidation,
		},
		{
			name: "tcp empty address",
			cmd: domain.TCPCommand{
				Input: domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: tcp address must not be empty",
			wantKind: problem.KindValidation,
		},
		{
			name: "tcp interactive input conflict",
			cmd: domain.TCPCommand{
				Address:     "localhost:9000",
				Interactive: true,
				Input:       domain.BodyInput{Kind: domain.BodyInputString, Value: "ping"},
			},
			wantErr:  "validation error: interactive tcp mode cannot be combined with --send, --send-file, or --stdin",
			wantKind: problem.KindValidation,
		},
		{
			name: "tcp interactive not implemented",
			cmd: domain.TCPCommand{
				Address:     "localhost:9000",
				Interactive: true,
				Input:       domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "not implemented: tcp interactive mode is not implemented yet",
			wantKind: problem.KindNotImplemented,
		},
		{
			name: "tcp line mode not implemented",
			cmd: domain.TCPCommand{
				Address:  "localhost:9000",
				LineMode: true,
				Input:    domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "not implemented: tcp line mode is not implemented yet",
			wantKind: problem.KindNotImplemented,
		},
		{
			name: "tcp keep-open not implemented",
			cmd: domain.TCPCommand{
				Address:  "localhost:9000",
				KeepOpen: true,
				Input:    domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "not implemented: tcp keep-open mode is not implemented yet",
			wantKind: problem.KindNotImplemented,
		},
		{
			name: "tcp tls options require tls flag",
			cmd: domain.TCPCommand{
				Address: "localhost:9000",
				Input:   domain.BodyInput{Kind: domain.BodyInputNone},
				TLS: domain.TLSOptions{
					ShowTLS: true,
				},
			},
			wantErr:  "validation error: tcp TLS options require --tls",
			wantKind: problem.KindValidation,
		},
		{
			name: "tcp tls half-close not implemented",
			cmd: domain.TCPCommand{
				Address:   "localhost:9000",
				HalfClose: true,
				Input:     domain.BodyInput{Kind: domain.BodyInputNone},
				TLS: domain.TLSOptions{
					Enabled: true,
				},
			},
			wantErr:  "not implemented: tcp half-close is not implemented for TLS connections yet",
			wantKind: problem.KindNotImplemented,
		},
		{
			name: "listen empty bind address",
			cmd: domain.ListenCommand{
				MaxConns: 1,
				Response: domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: listen bind address must not be empty",
			wantKind: problem.KindValidation,
		},
		{
			name: "listen invalid max conns",
			cmd: domain.ListenCommand{
				BindAddress: ":8080",
				MaxConns:    0,
				Response:    domain.BodyInput{Kind: domain.BodyInputNone},
			},
			wantErr:  "validation error: listen max-conns must be >= 1",
			wantKind: problem.KindValidation,
		},
		{
			name: "listen stdin response unsupported",
			cmd: domain.ListenCommand{
				BindAddress: ":8080",
				MaxConns:    1,
				Response:    domain.BodyInput{Kind: domain.BodyInputStdin},
			},
			wantErr:  "validation error: listen response does not support stdin",
			wantKind: problem.KindValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Command(tt.cmd)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Command returned error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatal("Command succeeded, want error")
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantErr)
			}
			if problem.KindOf(err) != tt.wantKind {
				t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), tt.wantKind)
			}
		})
	}
}
