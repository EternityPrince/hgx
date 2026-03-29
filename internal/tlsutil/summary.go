package tlsutil

import (
	"crypto/tls"

	"github.com/EternityPrince/hgx/internal/domain"
)

func SummaryFromConnectionState(state *tls.ConnectionState, fallbackServerName string) *domain.TLSInfo {
	if state == nil {
		return nil
	}

	info := &domain.TLSInfo{
		Version:     tls.VersionName(state.Version),
		CipherSuite: tls.CipherSuiteName(state.CipherSuite),
		ServerName:  state.ServerName,
	}

	if info.ServerName == "" {
		info.ServerName = fallbackServerName
	}

	if len(state.PeerCertificates) == 0 {
		return info
	}

	peerCert := state.PeerCertificates[0]
	info.PeerSubject = peerCert.Subject.String()
	info.PeerIssuer = peerCert.Issuer.String()
	info.ValidFrom = peerCert.NotBefore
	info.ValidUntil = peerCert.NotAfter

	return info
}
