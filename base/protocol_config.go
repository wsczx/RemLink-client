package base

import "crypto/tls"

var (
	Cfg            = &ClientConfig{AgentName: "remlink-client", AgentVersion: "0.1.1"}
	LocalInterface = &Interface{}
	VerifyPeerCert func(host string, rawCerts [][]byte) error
	ClientCert     func() *tls.Certificate
)

func SetVerifyPeerCert(fn func(host string, rawCerts [][]byte) error) {
	VerifyPeerCert = fn
}

func SetClientCert(fn func() *tls.Certificate) {
	ClientCert = fn
}

type ClientConfig struct {
	LogLevel           string `json:"log_level"`
	LogPath            string `json:"log_path"`
	InsecureSkipVerify bool   `json:"skip_verify"`
	NoDTLS             bool   `json:"no_dtls"`
	AgentName          string `json:"agent_name"`
	AgentVersion       string `json:"agent_version"`
}

type Interface struct {
	Name    string `json:"name"`
	Ip4     string `json:"ip4"`
	Mac     string `json:"mac"`
	Gateway string `json:"gateway"`
}
