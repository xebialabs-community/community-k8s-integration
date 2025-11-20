package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/digital-ai/release-integration-sdk-go/task"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	resource2 "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/yaml"
)

func wrapJsonResult(fieldName string, result json.RawMessage, err error) (*task.Result, error) {
	if err != nil {
		task.Comment(fmt.Sprintf("Failed to execute command: %s", err))
		task.Status("Failed")
		return nil, err
	}
	task.Comment("Successfully executed command")
	task.Status("Executed")
	return task.NewResult().Json(fieldName, result), nil
}

func findGvrForResource(restMapper meta.RESTMapper, resource string) (*schema.GroupVersionResource, error) {
	gvr, err := restMapper.ResourceFor(schema.GroupVersionResource{
		Resource: resource,
	})
	if err != nil {
		return nil, err
	}
	return &gvr, nil
}

func getDynamicResourceForGvr(resourceCaller ResourceCaller, gvr schema.GroupVersionResource, namespace string) (dynamic.ResourceInterface, error) {
	gvk, err := resourceCaller.RestMapper.KindFor(gvr)
	if err != nil {
		return nil, err
	}
	return getDynamicResourceForGvk(resourceCaller, gvk, namespace)
}

func getDynamicResourceForGvk(resourceCaller ResourceCaller, gvk schema.GroupVersionKind, namespace string) (dynamic.ResourceInterface, error) {
	restMapping, err := resourceCaller.RestMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return nil, err
	}
	return getDynamicResourceFromMapper(resourceCaller, restMapping, namespace)
}

func getDynamicResourceFromMapper(resourceCaller ResourceCaller, restMapping *meta.RESTMapping, namespace string) (dynamic.ResourceInterface, error) {
	var dr dynamic.ResourceInterface
	if restMapping.Scope.Name() == meta.RESTScopeNameNamespace {
		dr = resourceCaller.DynamicInterface.Resource(restMapping.Resource).Namespace(namespace)
	} else {
		dr = resourceCaller.DynamicInterface.Resource(restMapping.Resource)
	}
	return dr, nil
}

func getPersistentVolumeSource(cmd *CreatePersistentVolumeCommand) (v1.PersistentVolumeSource, error) {
	pvs := v1.PersistentVolumeSource{}
	switch cmd.PersistentVolumeSource {
	case "GCEPersistentDisk":
		pvs.GCEPersistentDisk = &v1.GCEPersistentDiskVolumeSource{
			PDName:    cmd.PDName,
			FSType:    cmd.FSType,
			Partition: cmd.Partition,
			ReadOnly:  cmd.ReadOnly,
		}
	case "AWSElasticBlockStore":
		pvs.AWSElasticBlockStore = &v1.AWSElasticBlockStoreVolumeSource{
			VolumeID:  cmd.VolumeID,
			FSType:    cmd.FSType,
			Partition: cmd.Partition,
			ReadOnly:  cmd.ReadOnly,
		}
	case "Glusterfs":
		pvs.Glusterfs = &v1.GlusterfsPersistentVolumeSource{
			EndpointsName:      cmd.EndpointsName,
			Path:               cmd.Path,
			ReadOnly:           cmd.ReadOnly,
			EndpointsNamespace: &cmd.EndpointsNamespace,
		}
	case "NFS":
		pvs.NFS = &v1.NFSVolumeSource{
			Server:   cmd.Server,
			Path:     cmd.Path,
			ReadOnly: cmd.ReadOnly,
		}
	case "RBD":
		var secretRef v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.RBD = &v1.RBDPersistentVolumeSource{
			CephMonitors: cmd.CephMonitors,
			RBDImage:     cmd.RBDImage,
			FSType:       cmd.FSType,
			RBDPool:      cmd.RBDPool,
			RadosUser:    cmd.RadosUser,
			Keyring:      cmd.Keyring,
			SecretRef:    &secretRef,
			ReadOnly:     cmd.ReadOnly,
		}
	case "ISCSI":
		var secretRef v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.ISCSI = &v1.ISCSIPersistentVolumeSource{
			TargetPortal:      cmd.TargetPortal,
			IQN:               cmd.IQN,
			Lun:               cmd.Lun,
			ISCSIInterface:    cmd.ISCSIInterface,
			FSType:            cmd.FSType,
			ReadOnly:          cmd.ReadOnly,
			Portals:           cmd.Portals,
			DiscoveryCHAPAuth: cmd.DiscoveryCHAPAuth,
			SessionCHAPAuth:   cmd.SessionCHAPAuth,
			SecretRef:         &secretRef,
			InitiatorName:     &cmd.InitiatorName,
		}
	case "Cinder":
		var secretRef v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.Cinder = &v1.CinderPersistentVolumeSource{
			VolumeID:  cmd.VolumeID,
			FSType:    cmd.FSType,
			ReadOnly:  cmd.ReadOnly,
			SecretRef: &secretRef,
		}
	case "CephFS":
		var secretRef v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.CephFS = &v1.CephFSPersistentVolumeSource{
			Monitors:   cmd.Monitors,
			Path:       cmd.Path,
			User:       cmd.User,
			SecretFile: cmd.SecretFile,
			SecretRef:  &secretRef,
			ReadOnly:   cmd.ReadOnly,
		}
	case "FC":
		pvs.FC = &v1.FCVolumeSource{
			TargetWWNs: cmd.TargetWWNs,
			Lun:        &cmd.Lun,
			FSType:     cmd.Type,
			ReadOnly:   cmd.ReadOnly,
			WWIDs:      cmd.WWIDs,
		}
	case "Flocker":
		pvs.Flocker = &v1.FlockerVolumeSource{
			DatasetName: cmd.DatasetName,
			DatasetUUID: cmd.DatasetUUID,
		}
	case "FlexVolume":
		var secretRef v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.FlexVolume = &v1.FlexPersistentVolumeSource{
			Driver:    cmd.Driver,
			FSType:    cmd.FSType,
			SecretRef: &secretRef,
			ReadOnly:  cmd.ReadOnly,
			Options:   cmd.Options,
		}
	case "AzureFile":
		pvs.AzureFile = &v1.AzureFilePersistentVolumeSource{
			SecretName:      cmd.SecretName,
			ShareName:       cmd.ShareName,
			ReadOnly:        cmd.ReadOnly,
			SecretNamespace: &cmd.SecretNamespace,
		}
	case "VsphereVolume":
		pvs.VsphereVolume = &v1.VsphereVirtualDiskVolumeSource{
			VolumePath:        cmd.VolumePath,
			FSType:            cmd.FSType,
			StoragePolicyName: cmd.StoragePolicyName,
			StoragePolicyID:   cmd.StoragePolicyID,
		}
	case "Quobyte":
		pvs.Quobyte = &v1.QuobyteVolumeSource{
			Registry: cmd.Registry,
			Volume:   cmd.Volume,
			ReadOnly: cmd.ReadOnly,
			User:     cmd.User,
			Group:    cmd.Group,
			Tenant:   cmd.Tenant,
		}
	case "AzureDisk":
		cachingMode := v1.AzureDataDiskCachingMode(cmd.CachingMode)
		kind := v1.AzureDataDiskKind(cmd.Kind)
		pvs.AzureDisk = &v1.AzureDiskVolumeSource{
			DiskName:    cmd.DiskName,
			DataDiskURI: cmd.DataDiskURI,
			CachingMode: &cachingMode,
			FSType:      &cmd.FSType,
			ReadOnly:    &cmd.ReadOnly,
			Kind:        &kind,
		}
	case "PhotonPersistentDisk":
		pvs.PhotonPersistentDisk = &v1.PhotonPersistentDiskVolumeSource{
			PdID:   cmd.PdID,
			FSType: cmd.FSType,
		}
	case "PortworxVolume":
		pvs.PortworxVolume = &v1.PortworxVolumeSource{
			VolumeID: cmd.VolumeID,
			FSType:   cmd.FSType,
			ReadOnly: cmd.ReadOnly,
		}
	case "ScaleIO":
		var secretRef *v1.SecretReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.ScaleIO = &v1.ScaleIOPersistentVolumeSource{
			Gateway:          cmd.Gateway,
			System:           cmd.System,
			SecretRef:        secretRef,
			SSLEnabled:       cmd.SSLEnabled,
			ProtectionDomain: cmd.ProtectionDomain,
			StoragePool:      cmd.StoragePool,
			StorageMode:      cmd.StorageMode,
			VolumeName:       cmd.VolumeName,
			FSType:           cmd.FSType,
			ReadOnly:         cmd.ReadOnly,
		}
	case "StorageOS":
		var secretRef *v1.ObjectReference
		if cmd.SecretRefName != "" && cmd.SecretRefNamespace != "" {
			secretRef = &v1.ObjectReference{
				Kind:      "Secret",
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.StorageOS = &v1.StorageOSPersistentVolumeSource{
			VolumeName:      cmd.VolumeName,
			VolumeNamespace: cmd.VolumeNamespace,
			FSType:          cmd.FSType,
			ReadOnly:        cmd.ReadOnly,
			SecretRef:       secretRef,
		}
	case "CSI":
		var controllerPublishSecretRef *v1.SecretReference
		if cmd.ControllerPublishSecretRefName != "" && cmd.ControllerPublishSecretRefNamespace != "" {
			controllerPublishSecretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		var nodeStageSecretRef *v1.SecretReference
		if cmd.NodeStageSecretRefName != "" && cmd.NodeStageSecretRefNamespace != "" {
			nodeStageSecretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		var nodePublishSecretRef *v1.SecretReference
		if cmd.NodePublishSecretRefName != "" && cmd.NodePublishSecretRefNamespace != "" {
			nodePublishSecretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		var controllerExpandSecretRef *v1.SecretReference
		if cmd.ControllerExpandSecretRefName != "" && cmd.ControllerExpandSecretRefNamespace != "" {
			controllerExpandSecretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		var nodeExpandSecretRef *v1.SecretReference
		if cmd.NodeExpandSecretRefName != "" && cmd.NodeExpandSecretRefNamespace != "" {
			nodeExpandSecretRef = &v1.SecretReference{
				Name:      cmd.SecretRefName,
				Namespace: cmd.SecretRefNamespace,
			}
		}
		pvs.CSI = &v1.CSIPersistentVolumeSource{
			Driver:                     cmd.Driver,
			VolumeHandle:               cmd.VolumeHandle,
			ReadOnly:                   cmd.ReadOnly,
			FSType:                     cmd.FSType,
			VolumeAttributes:           cmd.VolumeAttributes,
			ControllerPublishSecretRef: controllerPublishSecretRef,
			NodeStageSecretRef:         nodeStageSecretRef,
			NodePublishSecretRef:       nodePublishSecretRef,
			ControllerExpandSecretRef:  controllerExpandSecretRef,
			NodeExpandSecretRef:        nodeExpandSecretRef,
		}
	case "HostPath":
		hostPathType := v1.HostPathType(cmd.Type)
		pvs.HostPath = &v1.HostPathVolumeSource{
			Path: cmd.Path,
			Type: &hostPathType,
		}
	case "Local":
		pvs.Local = &v1.LocalVolumeSource{
			Path:   cmd.Path,
			FSType: &cmd.Type,
		}
	default:
		return v1.PersistentVolumeSource{}, fmt.Errorf("unrecognized volume source: %s", cmd.PersistentVolumeSource)
	}
	return pvs, nil
}

func getPersistentVolumePatchData(cmd *UpdatePersistentVolumeCommand) ([]byte, error) {
	patch := make(map[string]interface{})

	if len(cmd.Labels) > 0 {
		patch["metadata"] = map[string]interface{}{"labels": cmd.Labels}
	}
	if len(cmd.Annotations) > 0 {
		if _, ok := patch["metadata"]; !ok {
			patch["metadata"] = make(map[string]interface{})
		}
		patch["metadata"].(map[string]interface{})["annotations"] = cmd.Annotations
	}

	specPatch := make(map[string]interface{})
	if len(cmd.Capacity) > 0 {
		specPatch["capacity"] = cmd.Capacity
	}
	if len(cmd.AccessModes) > 0 {
		specPatch["accessModes"] = cmd.AccessModes
	}
	if cmd.PersistentVolumeReclaimPolicy != "" {
		specPatch["persistentVolumeReclaimPolicy"] = cmd.PersistentVolumeReclaimPolicy
	}
	if len(cmd.MountOptions) > 0 {
		specPatch["mountOptions"] = cmd.MountOptions
	}

	if len(specPatch) > 0 {
		patch["spec"] = specPatch
	}

	data, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal update data: %v", err)
	}

	return data, nil
}

func getPersistentVolumeClaimPatchData(cmd *UpdatePersistentVolumeClaimCommand) ([]byte, error) {
	patch := make(map[string]interface{})

	if len(cmd.Labels) > 0 {
		patch["metadata"] = map[string]interface{}{"labels": cmd.Labels}
	}
	if len(cmd.Annotations) > 0 {
		if _, ok := patch["metadata"]; !ok {
			patch["metadata"] = make(map[string]interface{})
		}
		patch["metadata"].(map[string]interface{})["annotations"] = cmd.Annotations
	}

	specPatch := make(map[string]interface{})
	if len(cmd.ResourceRequirementsRequests) > 0 {
		resourcesPatch := make(map[string]interface{})
		resourcesPatch["requests"] = cmd.ResourceRequirementsRequests
		specPatch["resources"] = resourcesPatch
	}

	if len(specPatch) > 0 {
		patch["spec"] = specPatch
	}

	data, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal update data: %v", err)
	}

	return data, nil
}

func nodeAffinityYamlToObject(nodeAffinityYaml string) (*v1.VolumeNodeAffinity, error) {
	var volumeNodeAffinity *v1.VolumeNodeAffinity
	pvsNa := &v1.PersistentVolumeSpec{}
	nfJson, err := yaml.YAMLToJSON([]byte(nodeAffinityYaml))
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(nfJson, pvsNa)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling YAML: %v", err)
	}
	if pvsNa.NodeAffinity == nil {
		return nil, fmt.Errorf("failed to unmarshal node affinity from: %s", nodeAffinityYaml)
	}
	volumeNodeAffinity = pvsNa.NodeAffinity
	return volumeNodeAffinity, nil
}

func labelSelectorYamlToObject(labelSelectorYaml string) (*metav1.LabelSelector, error) {
	var labelSelector *metav1.LabelSelector
	pvcLs := &v1.PersistentVolumeClaimSpec{}
	lsJson, err := yaml.YAMLToJSON([]byte(labelSelectorYaml))
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(lsJson, pvcLs)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling YAML: %v", err)
	}
	if pvcLs.Selector == nil {
		return nil, fmt.Errorf("failed to unmarshal label selector from: %s", labelSelectorYaml)
	}
	labelSelector = pvcLs.Selector
	return labelSelector, nil
}

func mapToResourceList(m map[string]string) (map[v1.ResourceName]resource2.Quantity, error) {
	var resourceList = make(map[v1.ResourceName]resource2.Quantity)
	for resourceName, quantity := range m {
		quantity, err := resource2.ParseQuantity(quantity)
		if err != nil {
			return nil, err
		}
		resourceList[v1.ResourceName(resourceName)] = quantity
	}
	return resourceList, nil
}

func extractInputField(ci map[string]interface{}, valueToExtract string) string {
	if properties, success := ci["properties"].([]interface{}); success {
		for _, prop := range properties {
			if propMap, success := prop.(map[string]interface{}); success {
				if name, success := propMap["name"].(string); success {
					if name == valueToExtract {
						if value, success := propMap["value"].(string); success {
							return value
						}
					}
				}
			}
		}
	}
	return ""
}
