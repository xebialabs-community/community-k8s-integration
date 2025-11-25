package server

import (
	"fmt"
	"github.com/digital-ai/release-integration-sdk-go/task"
	"github.com/digital-ai/release-integration-sdk-go/task/property"
	"k8s.io/klog/v2"
)

const (
	ServerNameField             = "server"
	ServerNameFieldRootOnLookup = "_ci"
)

type KubernetesApiServer struct {
	Host                 string `json:"url"`
	Insecure             bool   `json:"insecure"`
	CertificateAuthority string `json:"CA"`
	AuthenticationMethod string `json:"k8sAuthenticationMethod"`

	// Pure token Auth
	BearerToken string `json:"bearerToken"`

	// Client cert auth
	ClientCrt string `json:"clientCrt"`
	ClientKey string `json:"clientKey"`

	// OAuth2 Credentials Flow
	TokenUrl          string   `json:"tokenUrl"`
	OAuthClientId     string   `json:"oauthClientId"`
	OAuthClientSecret string   `json:"oauthClientSecret"`
	Scopes            []string `json:"scopes"`

	// OIDC (with clientId and clientSecret above)
	BaseOidcUrl      string `json:"baseOidcUrl"`
	OidcRealm        string `json:"oidcRealm"`
	ResourceUsername string `json:"resourceUsername"`
	ResourcePassword string `json:"resourcePassword"`
	TokenField       string `json:"tokenField"`

	// Throttling
	Burst int     `json:"burst"`
	QPS   float32 `json:"QPS"`
}

func DeserializeKubernetesServer(properties []task.PropertyDefinition) (*KubernetesApiServer, error) {
	var kubernetesApiServer KubernetesApiServer
	if err := property.ExtractType(ServerNameField, properties, &kubernetesApiServer); err != nil {
		klog.Warningf("Cannot deserialize server properties %v", err)
		if err := property.ExtractNestedType(ServerNameFieldRootOnLookup, ServerNameField, properties, &kubernetesApiServer); err != nil {
			klog.Warningf("Cannot find server properties %v - trying to recover with nested server fetch.", err)
			return nil, fmt.Errorf("cannot find a defined k8s server on a task: %w", err)
		}
	}
	return &kubernetesApiServer, nil
}
