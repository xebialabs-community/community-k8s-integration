package k8s

import (
	"encoding/base64"
	"github.com/digital-ai/community-release-k8s-integration/task/server"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

type ConfigBuilder struct {
	config *rest.Config
}

const (
	TokenAuth             = "Token"
	ClientCertificateAuth = "Client Certificate"
	OAuth2Auth            = "OAuth2 Client Credentials"
	OIDCFlowAuth          = "OIDC Flow"

	OidcIdToken     = "id_token"
	OidcAccessToken = "access_token"
)

func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{config: &rest.Config{
		TLSClientConfig: rest.TLSClientConfig{},
	}}
}

func (b *ConfigBuilder) WithInsecure(insecure bool) *ConfigBuilder {
	b.config.Insecure = insecure
	return b
}

func (b *ConfigBuilder) WithHost(host string) *ConfigBuilder {
	b.config.Host = host
	return b
}

func (b *ConfigBuilder) WithCaData(caData []byte) *ConfigBuilder {
	b.config.TLSClientConfig.CAData = caData
	return b
}

func (b *ConfigBuilder) WithUserCrt(userCrt []byte) *ConfigBuilder {
	b.config.TLSClientConfig.CertData = userCrt
	return b
}

func (b *ConfigBuilder) WithUserKey(userKey []byte) *ConfigBuilder {
	b.config.TLSClientConfig.KeyData = userKey
	return b
}

func (b *ConfigBuilder) WithToken(token string) *ConfigBuilder {
	b.config.BearerToken = token
	return b
}

func (b *ConfigBuilder) WithQPS(qps float32) *ConfigBuilder {
	b.config.QPS = qps
	return b
}

func (b *ConfigBuilder) WithBurst(burst int) *ConfigBuilder {
	b.config.Burst = burst
	return b
}

func (b *ConfigBuilder) Build() *rest.Config {
	return b.config
}

func (b *ConfigBuilder) UsingAuthMap(server server.KubernetesApiServer) *ConfigBuilder {

	authType := server.AuthenticationMethod

	switch authType {
	case ClientCertificateAuth:
		klog.Infoln("Using certificate auth")
		clientCrt, clientCrtErr := decodeString(server.ClientCrt)
		clientKey, clientKeyErr := decodeString(server.ClientKey)
		if clientCrtErr != nil {
			klog.Warningf("Could not decode ClientCrt - will set to nil, error was [%v]", clientCrtErr)
		}
		if clientKeyErr != nil {
			klog.Warningf("Could not decode ClientKey - will set to nil, error was [%v]", clientKeyErr)
		}

		b.
			WithUserCrt(clientCrt).
			WithUserKey(clientKey)
	case TokenAuth:
		klog.Infoln("Using token auth")
		token := server.BearerToken
		b.WithToken(token)
	case OAuth2Auth, OIDCFlowAuth:
		klog.Infoln("Using OAuth2/OIDC Credentials Flow auth")
	default:
		klog.Warningf("Authentication '%s' type wasn't matched", authType)
	}

	return b
}

func (b *ConfigBuilder) UsingApiServer(server server.KubernetesApiServer) *ConfigBuilder {
	b.
		WithHost(server.Host)

	insecure := server.Insecure
	if insecure != true {
		ca, caErr := decodeString(server.CertificateAuthority)
		if caErr != nil {
			klog.Warningf("Could not decode CA - will set to nil, using Insecure, error was [%v]", caErr)
			b.WithInsecure(true)
		}

		b.
			WithCaData(ca)
	} else {
		b.WithInsecure(true)
		klog.Warningln("Not using secure connection - configuration set with no CA")
	}
	if server.AuthenticationMethod != "" {
		b.UsingAuthMap(server)
	}
	b.WithBurst(server.Burst)
	b.WithQPS(server.QPS)

	return b
}

func decodeString(val string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(val)
}
