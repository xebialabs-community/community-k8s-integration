package cmd

import "k8s.io/client-go/rest"

type ApplyCommand struct {
	ResourceCaller
	FieldName            string
	Namespace            string `json:"namespace"`
	Yaml                 string `json:"yamlContent"`
	YamlLocation         string `json:"yamlLocation"`
	AuthenticationMethod string `json:"yamlAuthenticationMethod"`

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
}

type ListNamespaces struct {
	ClientsetCaller
	FieldName string
}

type ExistsNamespace struct {
	ClientsetCaller
	FieldName string
	Namespace string `json:"namespace"`
}

type CreateNamespace struct {
	ClientsetCaller
	FieldName string
	Namespace string `json:"namespace"`
}

type DeleteNamespace struct {
	ClientsetCaller
	FieldName string
	Namespace string `json:"namespace"`
}

type ListServices struct {
	ClientsetCaller
	FieldName string
	Namespace string `json:"namespace"`
}

type CheckPodStatus struct {
	ClientsetCaller
	FieldName     string
	Namespace     string `json:"namespace"`
	LabelSelector string `json:"labelSelector"`
	Retry         int64  `json:"retry"`
	Delay         int64  `json:"delay"`
}

type GetSecretCommand struct {
	ClientsetCaller
	FieldName  string
	Namespace  string `json:"namespace"`
	SecretName string `json:"secretName"`
	DataField  string `json:"dataField"`
}

type CreateSecretCommand struct {
	ClientsetCaller
	FieldName  string
	Namespace  string            `json:"namespace"`
	SecretName string            `json:"secretName"`
	SecretType string            `json:"secretType"`
	Data       map[string]string `json:"data"`
}

type UpdateSecretCommand struct {
	ClientsetCaller
	FieldName  string
	Namespace  string            `json:"namespace"`
	SecretName string            `json:"secretName"`
	SecretType string            `json:"secretType"`
	Data       map[string]string `json:"data"`
}

type PatchSecretCommand struct {
	ClientsetCaller
	FieldName  string
	Namespace  string            `json:"namespace"`
	SecretName string            `json:"secretName"`
	Data       map[string]string `json:"data"`
}

type DeleteSecretCommand struct {
	ClientsetCaller
	FieldName  string
	Namespace  string `json:"namespace"`
	SecretName string `json:"secretName"`
}

type ListLabelsCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
}

type GetLabelCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Label        string `json:"label"`
}

type CreateLabelCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Label        string `json:"label"`
	LabelValue   string `json:"labelValue"`
}

type UpdateLabelCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Label        string `json:"label"`
	LabelValue   string `json:"labelValue"`
}

type DeleteLabelCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Label        string `json:"label"`
}

type ListAnnotationsCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
}

type GetAnnotationCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Annotation   string `json:"annotation"`
}

type CreateAnnotationCommand struct {
	ResourceCaller
	FieldName       string
	Group           string `json:"group"`
	Version         string `json:"version"`
	Kind            string `json:"kind"`
	ResourceName    string `json:"resourceName"`
	Namespace       string `json:"namespace"`
	Annotation      string `json:"annotation"`
	AnnotationValue string `json:"annotationValue"`
}

type UpdateAnnotationCommand struct {
	ResourceCaller
	FieldName       string
	Group           string `json:"group"`
	Version         string `json:"version"`
	Kind            string `json:"kind"`
	ResourceName    string `json:"resourceName"`
	Namespace       string `json:"namespace"`
	Annotation      string `json:"annotation"`
	AnnotationValue string `json:"annotationValue"`
}

type DeleteAnnotationCommand struct {
	ResourceCaller
	FieldName    string
	Group        string `json:"group"`
	Version      string `json:"version"`
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Annotation   string `json:"annotation"`
}

type GetConfigMapCommand struct {
	ClientsetCaller
	FieldName     string
	Namespace     string `json:"namespace"`
	ConfigMapName string `json:"configMapName"`
	DataField     string `json:"dataField"`
}

type CreateConfigMapCommand struct {
	ClientsetCaller
	FieldName     string
	Namespace     string            `json:"namespace"`
	ConfigMapName string            `json:"configMapName"`
	Data          map[string]string `json:"data"`
}

type UpdateConfigMapCommand struct {
	ClientsetCaller
	FieldName     string
	Namespace     string            `json:"namespace"`
	ConfigMapName string            `json:"configMapName"`
	Data          map[string]string `json:"data"`
}

type PatchConfigMapCommand struct {
	ClientsetCaller
	FieldName     string
	Namespace     string            `json:"namespace"`
	ConfigMapName string            `json:"configMapName"`
	Data          map[string]string `json:"data"`
}

type DeleteConfigMapCommand struct {
	ClientsetCaller
	FieldName     string
	Namespace     string `json:"namespace"`
	ConfigMapName string `json:"configMapName"`
}

type CheckResourceReadinessCommand struct {
	ResourceCaller
	FieldName    string
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Timeout      int64  `json:"timeout"`
}

type WaitForCommand struct {
	ResourceCaller
	FieldName    string
	Kind         string            `json:"kind"`
	ResourceName string            `json:"resourceName"`
	Namespace    string            `json:"namespace"`
	Timeout      int64             `json:"timeout"`
	Conditions   map[string]string `json:"conditions"`
	Labels       map[string]string `json:"labels"`
}

type WaitForCustomResourceCommand struct {
	ResourceCaller
	FieldName    string
	Kind         string            `json:"kind"`
	ResourceName string            `json:"resourceName"`
	Namespace    string            `json:"namespace"`
	Timeout      int64             `json:"timeout"`
	Conditions   map[string]string `json:"conditions"`
	Labels       map[string]string `json:"labels"`
}

type FetchResourceAsYamlCommand struct {
	ResourceCaller
	FieldName    string
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
}

type PatchResourceCommand struct {
	ResourceCaller
	FieldName    string
	Kind         string `json:"kind"`
	ResourceName string `json:"resourceName"`
	Namespace    string `json:"namespace"`
	Yaml         string `json:"yamlContent"`
	YamlLocation string `json:"yamlLocation"`
}

type TestConnectionCommand struct {
	ClientsetCaller
	FieldName string
}

type ListPersistentVolumesCommand struct {
	ClientsetCaller
	FieldName string
}

type GetPersistentVolumeCommand struct {
	ClientsetCaller
	FieldName string
	Name      string `json:"pvName"`
}

type CreatePersistentVolumeCommand struct {
	ClientsetCaller
	FieldName                           string
	Name                                string            `json:"pvName"`
	Labels                              map[string]string `json:"labels"`
	Annotations                         map[string]string `json:"annotations"`
	Capacity                            map[string]string `json:"capacity"`
	AccessModes                         []string          `json:"accessModes"`
	PersistentVolumeReclaimPolicy       string            `json:"persistentVolumeReclaimPolicy"`
	StorageClassName                    string            `json:"storageClassName"`
	MountOptions                        []string          `json:"mountOptions"`
	VolumeMode                          string            `json:"volumeMode"`
	PersistentVolumeSource              string            `json:"persistentVolumeSource"`
	Path                                string            `json:"pvsPath"`
	Type                                string            `json:"pvsType"`
	FSType                              string            `json:"pvsFsType"`
	PDName                              string            `json:"pvsPdName"`
	Partition                           int32             `json:"pvsPartition"`
	ReadOnly                            bool              `json:"pvsReadOnly"`
	VolumeID                            string            `json:"pvsVolumeID"`
	EndpointsName                       string            `json:"pvsEndpointsName"`
	EndpointsNamespace                  string            `json:"pvsEndpointsNamespace"`
	Server                              string            `json:"pvsServer"`
	CephMonitors                        []string          `json:"pvsCephMonitors"`
	RBDImage                            string            `json:"pvsRBDImage"`
	RBDPool                             string            `json:"pvsRBDPool"`
	RadosUser                           string            `json:"pvsRadosUser"`
	Keyring                             string            `json:"pvsKeyring"`
	TargetPortal                        string            `json:"pvsTargetPortal"`
	IQN                                 string            `json:"pvsIQN"`
	Lun                                 int32             `json:"pvsLun"`
	ISCSIInterface                      string            `json:"pvsISCSIInterface"`
	Portals                             []string          `json:"pvsPortals"`
	DiscoveryCHAPAuth                   bool              `json:"pvsDiscoveryCHAPAuth"`
	SessionCHAPAuth                     bool              `json:"pvsSessionCHAPAuth"`
	InitiatorName                       string            `json:"pvsInitiatorName"`
	Monitors                            []string          `json:"pvsMonitors"`
	User                                string            `json:"pvsUser"`
	SecretFile                          string            `json:"pvsSecretFile"`
	TargetWWNs                          []string          `json:"pvsTargetWWNs"`
	WWIDs                               []string          `json:"pvsWWIDs"`
	DatasetName                         string            `json:"pvsDatasetName"`
	DatasetUUID                         string            `json:"pvsDatasetUUID"`
	Driver                              string            `json:"pvsDriver"`
	Options                             map[string]string `json:"pvsOptions"`
	SecretName                          string            `json:"pvsSecretName"`
	ShareName                           string            `json:"pvsShareName"`
	SecretNamespace                     string            `json:"pvsSecretNamespace"`
	VolumePath                          string            `json:"pvsVolumePath"`
	StoragePolicyName                   string            `json:"pvsStoragePolicyName"`
	StoragePolicyID                     string            `json:"pvsStoragePolicyID"`
	Registry                            string            `json:"pvsRegistry"`
	Volume                              string            `json:"pvsVolume"`
	Group                               string            `json:"pvsGroup"`
	Tenant                              string            `json:"pvsTenant"`
	DiskName                            string            `json:"pvsDiskName"`
	DataDiskURI                         string            `json:"pvsDataDiskURI"`
	CachingMode                         string            `json:"pvsCachingMode"`
	Kind                                string            `json:"pvsKind"`
	PdID                                string            `json:"pvsPdID"`
	Gateway                             string            `json:"pvsGateway"`
	System                              string            `json:"pvsSystem"`
	SSLEnabled                          bool              `json:"pvsSSLEnabled"`
	ProtectionDomain                    string            `json:"pvsProtectionDomain"`
	StoragePool                         string            `json:"pvsStoragePool"`
	StorageMode                         string            `json:"pvsStorageMode"`
	VolumeName                          string            `json:"pvsVolumeName"`
	VolumeNamespace                     string            `json:"pvsVolumeNamespace"`
	VolumeHandle                        string            `json:"pvsVolumeHandle"`
	VolumeAttributes                    map[string]string `json:"pvsVolumeAttributes"`
	SecretRefName                       string            `json:"pvsSecretRefName"`
	SecretRefNamespace                  string            `json:"pvsSecretRefNamespace"`
	ControllerPublishSecretRefName      string            `json:"pvsControllerPublishSecretRefName"`
	ControllerPublishSecretRefNamespace string            `json:"pvsControllerPublishSecretRefNamespace"`
	NodeStageSecretRefName              string            `json:"pvsNodeStageSecretRefName"`
	NodeStageSecretRefNamespace         string            `json:"pvsNodeStageSecretRefNamespace"`
	NodePublishSecretRefName            string            `json:"pvsNodePublishSecretRefName"`
	NodePublishSecretRefNamespace       string            `json:"pvsNodePublishSecretRefNamespace"`
	ControllerExpandSecretRefName       string            `json:"pvsControllerExpandSecretRefName"`
	ControllerExpandSecretRefNamespace  string            `json:"pvsControllerExpandSecretRefNamespace"`
	NodeExpandSecretRefName             string            `json:"pvsNodeExpandSecretRefName"`
	NodeExpandSecretRefNamespace        string            `json:"pvsNodeExpandSecretRefNamespace"`
	NodeAffinity                        string            `json:"nodeAffinity"`
}

type UpdatePersistentVolumeCommand struct {
	ClientsetCaller
	FieldName                     string
	Name                          string            `json:"pvName"`
	Labels                        map[string]string `json:"labels"`
	Annotations                   map[string]string `json:"annotations"`
	Capacity                      map[string]string `json:"capacity"`
	AccessModes                   []string          `json:"accessModes"`
	PersistentVolumeReclaimPolicy string            `json:"persistentVolumeReclaimPolicy"`
	MountOptions                  []string          `json:"mountOptions"`
}

type DeletePersistentVolumeCommand struct {
	ClientsetCaller
	FieldName string
	Name      string `json:"pvName"`
}

type ListPersistentVolumeClaimsCommand struct {
	ClientsetCaller
	FieldName string
	Namespace string `json:"namespace"`
}

type GetPersistentVolumeClaimCommand struct {
	ClientsetCaller
	FieldName string
	Name      string `json:"pvcName"`
	Namespace string `json:"namespace"`
}

type CreatePersistentVolumeClaimCommand struct {
	ClientsetCaller
	FieldName                    string
	Name                         string            `json:"pvcName"`
	Namespace                    string            `json:"namespace"`
	Labels                       map[string]string `json:"labels"`
	Annotations                  map[string]string `json:"annotations"`
	AccessModes                  []string          `json:"accessModes"`
	ResourceRequirementsLimits   map[string]string `json:"resourceRequirementsLimits"`
	ResourceRequirementsRequests map[string]string `json:"resourceRequirementsRequests"`
	ResourceRequirementsClaims   []string          `json:"resourceRequirementsClaims"`
	LabelSelector                string            `json:"labelSelector"`
	VolumeName                   string            `json:"volumeName"`
	VolumeMode                   string            `json:"volumeMode"`
	StorageClassName             string            `json:"storageClassName"`
	DataSourceApiGroup           string            `json:"dataSourceApiGroup"`
	DataSourceKind               string            `json:"dataSourceKind"`
	DataSourceName               string            `json:"dataSourceName"`
	DataSourceRefApiGroup        string            `json:"dataSourceRefApiGroup"`
	DataSourceRefKind            string            `json:"dataSourceRefKind"`
	DataSourceRefName            string            `json:"dataSourceRefName"`
	DataSourceRefNamespace       string            `json:"dataSourceRefNamespace"`
}

type UpdatePersistentVolumeClaimCommand struct {
	ClientsetCaller
	FieldName                    string
	Name                         string            `json:"pvcName"`
	Namespace                    string            `json:"namespace"`
	Labels                       map[string]string `json:"labels"`
	Annotations                  map[string]string `json:"annotations"`
	ResourceRequirementsRequests map[string]string `json:"resourceRequirementsRequests"`
}

type DeletePersistentVolumeClaimCommand struct {
	ClientsetCaller
	FieldName string
	Name      string `json:"pvcName"`
	Namespace string `json:"namespace"`
}

type DeleteResourceCommand struct {
	ResourceCaller
	FieldName string
	Name      string `json:"resourceName"`
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
}

type ExecCommand struct {
	ClientsetCaller
	FieldName    string
	Config       *rest.Config
	Namespace    string `json:"namespace"`
	PodName      string `json:"podName"`
	Container    string `json:"containerName"`
	Command      string `json:"command"`
	ReturnResult bool   `json:"returnResult"`
}

type NamespaceLookup struct {
	ClientsetCaller
}

type SecretLookup struct {
	ClientsetCaller
	CI map[string]interface{} `json:"_ci"`
}

type ConfigMapLookup struct {
	ClientsetCaller
	CI map[string]interface{} `json:"_ci"`
}

type PodLookup struct {
	ClientsetCaller
	CI map[string]interface{} `json:"_ci"`
}

type PodContainerLookup struct {
	ClientsetCaller
	CI map[string]interface{} `json:"_ci"`
}

type GroupLookup struct {
	ResourceCaller
}

type VersionLookup struct {
	ResourceCaller
}

type KindLookup struct {
	ResourceCaller
}

type KindResourceLookup struct {
	ResourceCaller
	CI map[string]interface{} `json:"_ci"`
}

type GVKResourceLookup struct {
	ResourceCaller
	CI map[string]interface{} `json:"_ci"`
}

type PersistentVolumeLookup struct {
	ClientsetCaller
}

type PersistentVolumeClaimLookup struct {
	ClientsetCaller
	CI map[string]interface{} `json:"_ci"`
}
