package cmd

import (
	"context"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/k8s"
	"github.com/digital-ai/community-release-k8s-integration/task/server"
	"github.com/digital-ai/release-integration-sdk-go/task"
	cmd "github.com/digital-ai/release-integration-sdk-go/task/command"
	"github.com/pkg/errors"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/klog/v2"
	"net/http"
	"strings"
)

const (
	apply                       = "community-kubernetes.Apply"
	listServices                = "community-kubernetes.ListServices"
	listNamespaces              = "community-kubernetes.ListNamespaces"
	existsNamespace             = "community-kubernetes.ExistsNamespace"
	createNamespace             = "community-kubernetes.CreateNamespace"
	deleteNamespace             = "community-kubernetes.DeleteNamespace"
	checkPodStatus              = "community-kubernetes.CheckPodStatus"
	getSecret                   = "community-kubernetes.GetSecret"
	createSecret                = "community-kubernetes.CreateSecret"
	updateSecret                = "community-kubernetes.UpdateSecret"
	patchSecret                 = "community-kubernetes.PatchSecret"
	deleteSecret                = "community-kubernetes.DeleteSecret"
	listLabels                  = "community-kubernetes.ListLabels"
	getLabel                    = "community-kubernetes.GetLabel"
	createLabel                 = "community-kubernetes.CreateLabel"
	updateLabel                 = "community-kubernetes.UpdateLabel"
	deleteLabel                 = "community-kubernetes.DeleteLabel"
	listAnnotations             = "community-kubernetes.ListAnnotations"
	getAnnotation               = "community-kubernetes.GetAnnotation"
	createAnnotation            = "community-kubernetes.CreateAnnotation"
	updateAnnotation            = "community-kubernetes.UpdateAnnotation"
	deleteAnnotation            = "community-kubernetes.DeleteAnnotation"
	getConfigMap                = "community-kubernetes.GetConfigMap"
	createConfigMap             = "community-kubernetes.CreateConfigMap"
	updateConfigMap             = "community-kubernetes.UpdateConfigMap"
	patchConfigMap              = "community-kubernetes.PatchConfigMap"
	deleteConfigMap             = "community-kubernetes.DeleteConfigMap"
	checkResourceReadiness      = "community-kubernetes.CheckResourceReadiness"
	waitFor                     = "community-kubernetes.WaitFor"
	waitForCustomResource       = "community-kubernetes.WaitForCustomResource"
	fetchResourceAsYaml         = "community-kubernetes.FetchResourceAsYaml"
	patchResource               = "community-kubernetes.PatchResource"
	testConnection              = "community-kubernetes.TestConnection"
	execCommand                 = "community-kubernetes.ExecCommand"
	namespaceLookup             = "community-kubernetes.NamespaceLookup"
	secretLookup                = "community-kubernetes.SecretLookup"
	configMapLookup             = "community-kubernetes.ConfigMapLookup"
	podLookup                   = "community-kubernetes.PodLookup"
	podContainerLookup          = "community-kubernetes.PodContainerLookup"
	groupLookup                 = "community-kubernetes.GroupLookup"
	versionLookup               = "community-kubernetes.VersionLookup"
	kindLookup                  = "community-kubernetes.KindLookup"
	kindResourceLookup          = "community-kubernetes.KindResourceLookup"
	gVKResourceLookup           = "community-kubernetes.GVKResourceLookup"
	listPersistentVolumes       = "community-kubernetes.ListPersistentVolumes"
	getPersistentVolume         = "community-kubernetes.GetPersistentVolume"
	createPersistentVolume      = "community-kubernetes.CreatePersistentVolume"
	updatePersistentVolume      = "community-kubernetes.UpdatePersistentVolume"
	deletePersistentVolume      = "community-kubernetes.DeletePersistentVolume"
	listPersistentVolumeClaims  = "community-kubernetes.ListPersistentVolumeClaims"
	getPersistentVolumeClaim    = "community-kubernetes.GetPersistentVolumeClaim"
	createPersistentVolumeClaim = "community-kubernetes.CreatePersistentVolumeClaim"
	updatePersistentVolumeClaim = "community-kubernetes.UpdatePersistentVolumeClaim"
	deletePersistentVolumeClaim = "community-kubernetes.DeletePersistentVolumeClaim"
	persistentVolumeLookup      = "community-kubernetes.PersistentVolumeLookup"
	persistentVolumeClaimLookup = "community-kubernetes.PersistentVolumeClaimLookup"
	deleteResource              = "community-kubernetes.DeleteResource"
)

type ResourceCaller struct {
	DynamicInterface   dynamic.Interface
	DiscoveryInterface discovery.DiscoveryInterface
	RestMapper         meta.RESTMapper
}

type ClientsetCaller struct {
	Clientset kubernetes.Interface
}

type K8sCommandFactory struct {
	ResourceCaller
	ClientsetCaller
	Config            *rest.Config
	ResultField       string
	SecureResultField string
}

func NewK8sCommandFactory(k8sServer server.KubernetesApiServer, resultField string, secureResultField string) (*K8sCommandFactory, error) {
	config := k8s.NewConfigBuilder().
		UsingApiServer(k8sServer).
		Build()
	client, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, err
	}
	if k8sServer.AuthenticationMethod == k8s.OAuth2Auth {
		client = getOAuth2EnabledClient(k8sServer, client)
	} else if k8sServer.AuthenticationMethod == k8s.OIDCFlowAuth {
		client, err = getOidcEnabledClient(k8sServer, client)
		if err != nil {
			return nil, err
		}
	}
	clientset, err := kubernetes.NewForConfigAndClient(config, client)
	if err != nil {
		return nil, err
	}
	_, err = clientset.CoreV1().RESTClient().Get().DoRaw(context.Background())
	if err != nil {
		return nil, errors.Errorf("cannot instantiate k8s client: %s", err)
	}
	dynamicClient, err := dynamic.NewForConfigAndClient(config, client)
	if err != nil {
		return nil, err
	}
	discoveryClient, err := discovery.NewDiscoveryClientForConfigAndClient(config, client)
	if err != nil {
		return nil, err
	}

	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(discoveryClient))

	return &K8sCommandFactory{
		ClientsetCaller: ClientsetCaller{
			Clientset: clientset,
		},
		ResourceCaller: ResourceCaller{
			DynamicInterface:   dynamicClient,
			DiscoveryInterface: discoveryClient,
			RestMapper:         mapper,
		},
		ResultField:       resultField,
		SecureResultField: secureResultField,
		Config:            config,
	}, nil
}

func getOidcEnabledClient(k8sServer server.KubernetesApiServer, client *http.Client) (*http.Client, error) {
	oidcUrl := fmt.Sprintf("%s/auth/realms/%s/protocol/openid-connect/", strings.TrimSuffix(k8sServer.BaseOidcUrl, "/"), k8sServer.OidcRealm)
	oAuth2Config := &oauth2.Config{
		ClientID:     k8sServer.OAuthClientId,
		ClientSecret: k8sServer.OAuthClientSecret,
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint: oauth2.Endpoint{
			TokenURL: oidcUrl + "token",
			AuthURL:  oidcUrl + "auth",
		},
	}

	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, client)
	token, err := oAuth2Config.PasswordCredentialsToken(ctx, k8sServer.ResourceUsername, k8sServer.ResourcePassword)
	if err != nil {
		return nil, err
	}

	tokenSource := oAuth2Config.TokenSource(ctx, token)
	if k8sServer.TokenField == k8s.OidcIdToken {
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
	return client, nil
}

func getOAuth2EnabledClient(k8sServer server.KubernetesApiServer, client *http.Client) *http.Client {
	ctx := context.Background()
	oAuth2Config := &clientcredentials.Config{
		ClientID:     k8sServer.OAuthClientId,
		ClientSecret: k8sServer.OAuthClientSecret,
		Scopes:       k8sServer.Scopes,
		TokenURL:     k8sServer.TokenUrl,
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, client)
	klog.Infof("Creating OAuth2 enabled client.")
	client = oAuth2Config.Client(ctx)
	return client
}

func (factory *K8sCommandFactory) InitCommand(commandType cmd.CommandType) (cmd.CommandExecutor, error) {
	if spawnCommand, present := commandHatchery[commandType]; present {
		task.Comment(fmt.Sprintf("Preparing execution of [%s]", commandType))
		task.Status("Executing")
		return spawnCommand(factory), nil
	} else {
		task.Comment(fmt.Sprintf("Cannot create command of a type [%s]", commandType))
		return nil, fmt.Errorf("unknown command type [%s]", commandType)
	}
}

var commandHatchery = map[cmd.CommandType]func(*K8sCommandFactory) cmd.CommandExecutor{
	apply: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ApplyCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
			},
			FieldName: factory.ResultField,
		}
	},
	listNamespaces: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListNamespaces{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	existsNamespace: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ExistsNamespace{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	createNamespace: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreateNamespace{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	deleteNamespace: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteNamespace{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	listServices: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListServices{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	checkPodStatus: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CheckPodStatus{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	getSecret: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetSecretCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.SecureResultField,
		}
	},
	createSecret: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreateSecretCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	updateSecret: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdateSecretCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	patchSecret: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PatchSecretCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	deleteSecret: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteSecretCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	listLabels: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListLabelsCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	getLabel: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetLabelCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	createLabel: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreateLabelCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	updateLabel: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdateLabelCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	deleteLabel: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteLabelCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	listAnnotations: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListAnnotationsCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	getAnnotation: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetAnnotationCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	createAnnotation: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreateAnnotationCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	updateAnnotation: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdateAnnotationCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	deleteAnnotation: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteAnnotationCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	getConfigMap: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetConfigMapCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	createConfigMap: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreateConfigMapCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	updateConfigMap: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdateConfigMapCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	patchConfigMap: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PatchConfigMapCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	deleteConfigMap: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteConfigMapCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	checkResourceReadiness: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CheckResourceReadinessCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	waitFor: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &WaitForCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	waitForCustomResource: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &WaitForCustomResourceCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	fetchResourceAsYaml: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &FetchResourceAsYamlCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	patchResource: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PatchResourceCommand{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
			FieldName: factory.ResultField,
		}
	},
	testConnection: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &TestConnectionCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	execCommand: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ExecCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
			Config:    factory.Config,
		}
	},
	namespaceLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &NamespaceLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	secretLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &SecretLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	configMapLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ConfigMapLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	podLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PodLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	podContainerLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PodContainerLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	groupLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GroupLookup{
			ResourceCaller: ResourceCaller{DiscoveryInterface: factory.DiscoveryInterface},
		}
	},
	versionLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &VersionLookup{
			ResourceCaller: ResourceCaller{DiscoveryInterface: factory.DiscoveryInterface},
		}
	},
	kindLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &KindLookup{
			ResourceCaller: ResourceCaller{DiscoveryInterface: factory.DiscoveryInterface},
		}
	},
	kindResourceLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &KindResourceLookup{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
		}
	},
	gVKResourceLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GVKResourceLookup{
			ResourceCaller: ResourceCaller{
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
				RestMapper:         factory.RestMapper,
			},
		}
	},
	listPersistentVolumes: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListPersistentVolumesCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	getPersistentVolume: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetPersistentVolumeCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	createPersistentVolume: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreatePersistentVolumeCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	updatePersistentVolume: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdatePersistentVolumeCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	deletePersistentVolume: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeletePersistentVolumeCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	listPersistentVolumeClaims: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &ListPersistentVolumeClaimsCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	getPersistentVolumeClaim: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &GetPersistentVolumeClaimCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	createPersistentVolumeClaim: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &CreatePersistentVolumeClaimCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	updatePersistentVolumeClaim: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &UpdatePersistentVolumeClaimCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	deletePersistentVolumeClaim: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeletePersistentVolumeClaimCommand{
			ClientsetCaller: ClientsetCaller{
				Clientset: factory.Clientset,
			},
			FieldName: factory.ResultField,
		}
	},
	persistentVolumeLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PersistentVolumeLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},
	persistentVolumeClaimLookup: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &PersistentVolumeClaimLookup{
			ClientsetCaller: ClientsetCaller{Clientset: factory.Clientset},
		}
	},

	deleteResource: func(factory *K8sCommandFactory) cmd.CommandExecutor {
		return &DeleteResourceCommand{
			ResourceCaller: ResourceCaller{
				RestMapper:         factory.RestMapper,
				DynamicInterface:   factory.DynamicInterface,
				DiscoveryInterface: factory.DiscoveryInterface,
			},
			FieldName: factory.ResultField,
		}
	},
}
