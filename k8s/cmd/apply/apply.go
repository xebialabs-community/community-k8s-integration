package apply

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/k8s"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"io"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
	"net/http"
	"strings"
	"sync"
)

var metadataAccessor = meta.NewAccessor()

type ApplyContext struct {
	DynamicInterface   dynamic.Interface
	DiscoveryInterface discovery.DiscoveryInterface
	Namespace          string
	ServerSide         bool
	Auth               AuthFields
}

type AuthFields struct {
	AuthenticationMethod string
	BearerToken          string
	ClientCrt            string
	ClientKey            string
	TokenUrl             string
	OAuthClientId        string
	OAuthClientSecret    string
	Scopes               []string
	BaseOidcUrl          string
	OidcRealm            string
	ResourceUsername     string
	ResourcePassword     string
	TokenField           string
}

func NewApplyContext(dynamicInterface dynamic.Interface, discoveryInterface discovery.DiscoveryInterface) *ApplyContext {
	return &ApplyContext{
		DynamicInterface:   dynamicInterface,
		DiscoveryInterface: discoveryInterface,
	}
}

func (applyContext *ApplyContext) WithServerSideApply(serverSide bool) *ApplyContext {
	applyContext.ServerSide = serverSide
	return applyContext
}

func (applyContext *ApplyContext) WithNamespace(namespace string) *ApplyContext {
	applyContext.Namespace = namespace
	return applyContext
}

func (applyContext *ApplyContext) Apply(ctx context.Context, yamlLocation string, auth AuthFields) error {
	content, err := getContent(yamlLocation, auth)
	if err != nil {
		return err
	}
	return applyContext.ApplyYaml(ctx, content)
}

func (applyContext *ApplyContext) ApplyYaml(ctx context.Context, data []byte) error {
	unstructuredList, err := Decode(data)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	nonAppliedObjects := make([]string, 0)

	for _, unstruct := range unstructuredList {
		wg.Add(1)
		go func(ctx context.Context, unstruct unstructured.Unstructured) {
			defer wg.Done()
			klog.Infof("Apply object [%s]: %s", unstruct.GetKind(), unstruct.GetName())
			if _, err := applyContext.applyUnstructured(ctx, unstruct); err != nil {
				nonAppliedObjects = append(nonAppliedObjects, fmt.Sprintf("%s/%s", unstruct.GetKind(), unstruct.GetName()))
				klog.Errorf("%s/%s not applied: %s", strings.ToLower(unstruct.GetKind()), unstruct.GetName(), err.Error())
			} else {
				klog.Infof("%s/%s applied", strings.ToLower(unstruct.GetKind()), unstruct.GetName())
			}
		}(ctx, unstruct)
	}
	wg.Wait()

	if len(nonAppliedObjects) == 0 {
		return nil
	}
	return errors.New(fmt.Sprintf("Error happened while applying objects: %s", strings.Join(nonAppliedObjects, ", ")))
}

func (applyContext *ApplyContext) applyUnstructured(ctx context.Context, unstructuredObj unstructured.Unstructured) (*unstructured.Unstructured, error) {
	validationErr := discardGenerateNameObjects(unstructuredObj)
	if validationErr != nil {
		return nil, validationErr
	}

	decodingEvidence, err := decodingEvidence(unstructuredObj)
	if err != nil {
		return nil, err
	}

	mapping, err := restMapping(applyContext.DiscoveryInterface, decodingEvidence)
	if err != nil {
		return nil, err
	}

	resourceInterface := applyContext.resourceInterface(mapping, unstructuredObj)

	if applyContext.ServerSide {
		if err := applyServerSide(ctx, resourceInterface, unstructuredObj, decodingEvidence); err != nil {
			return nil, err
		}
		// just return
		return nil, nil
	}

	return createOrPatch(ctx, decodingEvidence, resourceInterface, unstructuredObj)
}

func (applyContext *ApplyContext) resourceInterface(restMapping *meta.RESTMapping, unstructuredObj unstructured.Unstructured) dynamic.ResourceInterface {
	if restMapping.Scope.Name() == meta.RESTScopeNameNamespace {
		if unstructuredObj.GetNamespace() == "" {
			if applyContext.Namespace != "" {
				unstructuredObj.SetNamespace(applyContext.Namespace)
			} else {
				// TODO maybe consider returning err here because we don't have namespace defined
				unstructuredObj.SetNamespace("default")
			}
		}
		return applyContext.DynamicInterface.Resource(restMapping.Resource).Namespace(unstructuredObj.GetNamespace())
	} else {
		return applyContext.DynamicInterface.Resource(restMapping.Resource)
	}
}

func getContent(url string, auth AuthFields) ([]byte, error) {
	var content []byte
	var err error
	var client = http.DefaultClient
	switch auth.AuthenticationMethod {
	case k8s.TokenAuth:
		client, err = rest.HTTPClientFor(&rest.Config{
			Host:        url,
			BearerToken: auth.BearerToken,
		})
	case k8s.ClientCertificateAuth:
		clientCrt, clientCrtErr := decodeString(auth.ClientCrt)
		clientKey, clientKeyErr := decodeString(auth.ClientKey)
		if clientCrtErr != nil {
			klog.Warningf("Could not decode ClientCrt - will set to nil, error was [%v]", clientCrtErr)
		}
		if clientKeyErr != nil {
			klog.Warningf("Could not decode ClientKey - will set to nil, error was [%v]", clientKeyErr)
		}
		client, err = rest.HTTPClientFor(&rest.Config{
			Host: url,
			TLSClientConfig: rest.TLSClientConfig{
				Insecure: true,
				CertData: clientCrt,
				KeyData:  clientKey,
			}})
	case k8s.OAuth2Auth:
		ctx := context.Background()
		oauthConfig := clientcredentials.Config{
			ClientID:     auth.OAuthClientId,
			ClientSecret: auth.OAuthClientSecret,
			TokenURL:     auth.TokenUrl,
			Scopes:       auth.Scopes,
		}
		ctx = context.WithValue(ctx, oauth2.HTTPClient, client)
		klog.Infof("Creating OAuth2 enabled client.")
		client = oauthConfig.Client(ctx)
	case k8s.OIDCFlowAuth:
		oidcUrl := fmt.Sprintf("%s/auth/realms/%s/protocol/openid-connect/", strings.TrimSuffix(auth.BaseOidcUrl, "/"), auth.OidcRealm)
		oAuth2Config := &oauth2.Config{
			ClientID:     auth.OAuthClientId,
			ClientSecret: auth.OAuthClientSecret,
			Scopes:       []string{"openid", "profile", "email"},
			Endpoint: oauth2.Endpoint{
				TokenURL: oidcUrl + "token",
				AuthURL:  oidcUrl + "auth",
			},
		}
		ctx := context.WithValue(context.Background(), oauth2.HTTPClient, client)
		token, err := oAuth2Config.PasswordCredentialsToken(ctx, auth.ResourceUsername, auth.ResourcePassword)
		if err != nil {
			return nil, err
		}
		tokenSource := oAuth2Config.TokenSource(ctx, token)
		if auth.TokenField == k8s.OidcIdToken {
			rawIDToken, ok := token.Extra("id_token").(string)
			if !ok {
				return nil, fmt.Errorf("failed to retrieve ID token from token response")
			}
			tokenSource = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: rawIDToken})
		}
		client.Transport = &oauth2.Transport{
			Base:   client.Transport,
			Source: tokenSource,
		}
	default:
		client = http.DefaultClient
	}
	if err != nil {
		return nil, err
	}
	response, err := client.Get(url)

	if err != nil {
		return nil, fmt.Errorf("Failed to fetch YAML from %s: %v", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("Authentication failed when accessing %s: HTTP 401 Unauthorized. Check your authentication credentials", url)
	}
	if response.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("Access forbidden when accessing %s: HTTP 403 Forbidden. Check your permissions", url)
	}
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("YAML file not found at %s: HTTP 404 Not Found. Check the URL", url)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed to fetch YAML from %s: HTTP %d %s", url, response.StatusCode, response.Status)
	}

	content, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response body from %s; error: %v", url, err)
	}
	return content, nil
}

func decodeString(val string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(val)
}
