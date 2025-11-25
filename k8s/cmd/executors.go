package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/annotation"
	executeApply "github.com/digital-ai/community-release-k8s-integration/k8s/cmd/apply"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/configmap"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/connection"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/exec"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/label"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/lookup"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/namespace"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/pod"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/pv"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/pvc"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/resource"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/secret"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/service"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/wait"
	"github.com/digital-ai/release-integration-sdk-go/task"
	"github.com/digital-ai/release-integration-sdk-go/test"
	"github.com/pkg/errors"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/klog/v2"
	"strings"
	"time"
)

func (applyCommand *ApplyCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	applyContext := executeApply.NewApplyContext(applyCommand.DynamicInterface, applyCommand.DiscoveryInterface).
		WithNamespace(applyCommand.Namespace)

	start := time.Now()
	var msg string
	if len(strings.TrimSpace(applyCommand.Yaml)) != 0 {
		task.Comment("Going to apply attached YAML")
		task.Status("Applying")
		if err := applyContext.ApplyYaml(ctx, []byte(applyCommand.Yaml)); err != nil {
			task.Comment(fmt.Sprintf("Apply command execution error: %v", err))
			task.Status("Apply failed")
			return nil, err
		}
		msg = "Successfully applied YAML"
	} else {
		task.Comment(fmt.Sprintf("Going to apply YAML from location %s", applyCommand.YamlLocation))
		authFields := executeApply.AuthFields{
			AuthenticationMethod: applyCommand.AuthenticationMethod,
			BearerToken:          applyCommand.BearerToken,
			ClientCrt:            applyCommand.ClientCrt,
			ClientKey:            applyCommand.ClientKey,
			TokenUrl:             applyCommand.TokenUrl,
			OAuthClientId:        applyCommand.OAuthClientId,
			OAuthClientSecret:    applyCommand.OAuthClientSecret,
			Scopes:               applyCommand.Scopes,
			BaseOidcUrl:          applyCommand.BaseOidcUrl,
			OidcRealm:            applyCommand.OidcRealm,
			ResourceUsername:     applyCommand.ResourceUsername,
			ResourcePassword:     applyCommand.ResourcePassword,
			TokenField:           applyCommand.TokenField,
		}
		task.Status("Applying")
		if err := applyContext.Apply(ctx, applyCommand.YamlLocation, authFields); err != nil {
			task.Comment(fmt.Sprintf("Check if yaml location points to raw file. Apply command execution error: %v", err))
			task.Status("Apply failed")
			return nil, err
		}
		msg = fmt.Sprintf("Successfully applied [%s]", applyCommand.YamlLocation)
	}
	elapsed := time.Since(start).String()
	task.Status("Applied")
	task.Comment(fmt.Sprintf("%s, time elapsed: %s", msg, elapsed))
	response, err := json.Marshal(map[string]string{
		"message":     msg,
		"timeElapsed": elapsed,
	})
	if err != nil {
		return nil, err
	}

	return task.NewResult().Json(applyCommand.FieldName, response), nil
}

func (listNamespaces *ListNamespaces) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := namespace.ListNamespaces(ctx, listNamespaces.Clientset)
	return wrapJsonResult(listNamespaces.FieldName, result, err)
}

func (existsNamespace *ExistsNamespace) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := namespace.ExistsNamespace(ctx, existsNamespace.Clientset, existsNamespace.Namespace)
	return wrapJsonResult(existsNamespace.FieldName, result, err)
}

func (createNamespace *CreateNamespace) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := namespace.CreateNamespace(ctx, createNamespace.Clientset, createNamespace.Namespace)
	return wrapJsonResult(createNamespace.FieldName, result, err)
}

func (deleteNamespace *DeleteNamespace) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := namespace.DeleteNamespace(ctx, deleteNamespace.Clientset, deleteNamespace.Namespace)
	return wrapJsonResult(deleteNamespace.FieldName, result, err)
}

func (listServices *ListServices) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := service.ListServices(ctx, listServices.Clientset, listServices.Namespace)
	return wrapJsonResult(listServices.FieldName, result, err)
}

func (listPods *CheckPodStatus) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pod.GetPodStatesByLabel(ctx, listPods.Clientset, listPods.Namespace, listPods.LabelSelector, listPods.Retry, listPods.Delay)
	return wrapJsonResult(listPods.FieldName, result, err)
}

func (getSecret *GetSecretCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := secret.GetSecret(ctx, getSecret.Clientset, getSecret.Namespace, getSecret.SecretName, getSecret.DataField)
	if err != nil {
		task.Status("Get failed")
		return nil, err
	}
	return task.NewResult().String(getSecret.FieldName, result), nil
}

func (createSecret *CreateSecretCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := secret.CreateSecret(ctx, createSecret.Clientset, createSecret.Namespace, createSecret.SecretName, createSecret.SecretType, createSecret.Data)
	return wrapJsonResult(createSecret.FieldName, result, err)
}

func (updateSecret *UpdateSecretCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := secret.UpdateSecret(ctx, updateSecret.Clientset, updateSecret.Namespace, updateSecret.SecretName, updateSecret.SecretType, updateSecret.Data)
	return wrapJsonResult(updateSecret.FieldName, result, err)
}

func (patchSecret *PatchSecretCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := secret.PatchSecret(ctx, patchSecret.Clientset, patchSecret.Namespace, patchSecret.SecretName, patchSecret.Data)
	return wrapJsonResult(patchSecret.FieldName, result, err)
}

func (deleteSecret *DeleteSecretCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := secret.DeleteSecret(ctx, deleteSecret.Clientset, deleteSecret.Namespace, deleteSecret.SecretName)
	return wrapJsonResult(deleteSecret.FieldName, result, err)
}

func (listLabels *ListLabelsCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(listLabels.ResourceCaller, schema.GroupVersionKind{Group: listLabels.Group, Version: listLabels.Version, Kind: listLabels.Kind}, listLabels.Namespace)
	if err != nil {
		task.Status("List failed")
		return nil, err
	}
	result, err := label.ListLabels(ctx, dynamicResource, listLabels.ResourceName)
	return wrapJsonResult(listLabels.FieldName, result, err)
}

func (getLabel *GetLabelCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(getLabel.ResourceCaller, schema.GroupVersionKind{Group: getLabel.Group, Version: getLabel.Version, Kind: getLabel.Kind}, getLabel.Namespace)
	if err != nil {
		task.Status("Get failed")
		return nil, err
	}

	result, err := label.GetLabel(ctx, dynamicResource, getLabel.ResourceName, getLabel.Label)
	return wrapJsonResult(getLabel.FieldName, result, err)
}

func (createLabel *CreateLabelCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(createLabel.ResourceCaller, schema.GroupVersionKind{Group: createLabel.Group, Version: createLabel.Version, Kind: createLabel.Kind}, createLabel.Namespace)
	if err != nil {
		task.Status("Create failed")
		return nil, err
	}

	result, err := label.CreateLabel(ctx, dynamicResource, createLabel.ResourceName, createLabel.Label, createLabel.LabelValue)
	return wrapJsonResult(createLabel.FieldName, result, err)
}

func (updateLabel *UpdateLabelCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(updateLabel.ResourceCaller, schema.GroupVersionKind{Group: updateLabel.Group, Version: updateLabel.Version, Kind: updateLabel.Kind}, updateLabel.Namespace)
	if err != nil {
		task.Status("Update failed")
		return nil, err
	}

	result, err := label.UpdateLabel(ctx, dynamicResource, updateLabel.ResourceName, updateLabel.Label, updateLabel.LabelValue)
	return wrapJsonResult(updateLabel.FieldName, result, err)
}

func (deleteLabel *DeleteLabelCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(deleteLabel.ResourceCaller, schema.GroupVersionKind{Group: deleteLabel.Group, Version: deleteLabel.Version, Kind: deleteLabel.Kind}, deleteLabel.Namespace)
	if err != nil {
		task.Status("Delete failed")
		return nil, err
	}

	result, err := label.DeleteLabel(ctx, dynamicResource, deleteLabel.ResourceName, deleteLabel.Label)
	return wrapJsonResult(deleteLabel.FieldName, result, err)
}

func (listAnnotations *ListAnnotationsCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(listAnnotations.ResourceCaller, schema.GroupVersionKind{Group: listAnnotations.Group, Version: listAnnotations.Version, Kind: listAnnotations.Kind}, listAnnotations.Namespace)
	if err != nil {
		task.Status("List failed")
		return nil, err
	}

	result, err := annotation.ListAnnotations(ctx, dynamicResource, listAnnotations.ResourceName)
	return wrapJsonResult(listAnnotations.FieldName, result, err)
}

func (getAnnotation *GetAnnotationCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(getAnnotation.ResourceCaller, schema.GroupVersionKind{Group: getAnnotation.Group, Version: getAnnotation.Version, Kind: getAnnotation.Kind}, getAnnotation.Namespace)
	if err != nil {
		task.Status("Get failed")
		return nil, err
	}

	result, err := annotation.GetAnnotation(ctx, dynamicResource, getAnnotation.ResourceName, getAnnotation.Annotation)
	return wrapJsonResult(getAnnotation.FieldName, result, err)
}

func (createAnnotation *CreateAnnotationCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(createAnnotation.ResourceCaller, schema.GroupVersionKind{Group: createAnnotation.Group, Version: createAnnotation.Version, Kind: createAnnotation.Kind}, createAnnotation.Namespace)
	if err != nil {
		task.Status("Create failed")
		return nil, err
	}

	result, err := annotation.CreateAnnotation(ctx, dynamicResource, createAnnotation.ResourceName, createAnnotation.Annotation, createAnnotation.AnnotationValue)
	return wrapJsonResult(createAnnotation.FieldName, result, err)
}

func (updateAnnotation *UpdateAnnotationCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(updateAnnotation.ResourceCaller, schema.GroupVersionKind{Group: updateAnnotation.Group, Version: updateAnnotation.Version, Kind: updateAnnotation.Kind}, updateAnnotation.Namespace)
	if err != nil {
		task.Status("Update failed")
		return nil, err
	}

	result, err := annotation.UpdateAnnotation(ctx, dynamicResource, updateAnnotation.ResourceName, updateAnnotation.Annotation, updateAnnotation.AnnotationValue)
	return wrapJsonResult(updateAnnotation.FieldName, result, err)
}

func (deleteAnnotation *DeleteAnnotationCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	dynamicResource, err := getDynamicResourceForGvk(deleteAnnotation.ResourceCaller, schema.GroupVersionKind{Group: deleteAnnotation.Group, Version: deleteAnnotation.Version, Kind: deleteAnnotation.Kind}, deleteAnnotation.Namespace)
	if err != nil {
		task.Status("Delete failed")
		return nil, err
	}

	result, err := annotation.DeleteAnnotation(ctx, dynamicResource, deleteAnnotation.ResourceName, deleteAnnotation.Annotation)
	return wrapJsonResult(deleteAnnotation.FieldName, result, err)
}

func (getConfigMap *GetConfigMapCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := configmap.GetConfigMap(ctx, getConfigMap.Clientset, getConfigMap.Namespace, getConfigMap.ConfigMapName, getConfigMap.DataField)
	return wrapJsonResult(getConfigMap.FieldName, result, err)
}

func (createConfigMap *CreateConfigMapCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := configmap.CreateConfigMap(ctx, createConfigMap.Clientset, createConfigMap.Namespace, createConfigMap.ConfigMapName, createConfigMap.Data)
	return wrapJsonResult(createConfigMap.FieldName, result, err)
}

func (updateConfigMap *UpdateConfigMapCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := configmap.UpdateConfigMap(ctx, updateConfigMap.Clientset, updateConfigMap.Namespace, updateConfigMap.ConfigMapName, updateConfigMap.Data)
	return wrapJsonResult(updateConfigMap.FieldName, result, err)
}

func (patchConfigMap *PatchConfigMapCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := configmap.PatchConfigMap(ctx, patchConfigMap.Clientset, patchConfigMap.Namespace, patchConfigMap.ConfigMapName, patchConfigMap.Data)
	return wrapJsonResult(patchConfigMap.FieldName, result, err)
}

func (deleteConfigMap *DeleteConfigMapCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := configmap.DeleteConfigMap(ctx, deleteConfigMap.Clientset, deleteConfigMap.Namespace, deleteConfigMap.ConfigMapName)
	return wrapJsonResult(deleteConfigMap.FieldName, result, err)
}

func (checkResourceReadiness *CheckResourceReadinessCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(checkResourceReadiness.RestMapper, checkResourceReadiness.Kind)
	dynamicResource, err := getDynamicResourceForGvr(checkResourceReadiness.ResourceCaller, *gvr, checkResourceReadiness.Namespace)
	if err != nil {
		task.Status("Check failed")
		return nil, err
	}
	task.Comment(fmt.Sprintf("Checking %s readiness for '%s'", checkResourceReadiness.Kind, checkResourceReadiness.ResourceName))
	task.Status("Checking")
	start := time.Now()
	result, err := resource.CheckResourceReadiness(ctx, dynamicResource, checkResourceReadiness.Kind, checkResourceReadiness.ResourceName, checkResourceReadiness.Timeout)
	if err != nil {
		task.Comment(fmt.Sprintf("Check resource readiness command execution error: %v", err))
		task.Status("Check failed")
		return nil, err
	}
	elapsed := time.Since(start).String()
	msg := fmt.Sprintf("%d resource(s) ready", result)
	task.Status("Check done")
	task.Comment(fmt.Sprintf("%d resource(s) ready", result))
	response, err := json.Marshal(map[string]string{
		"message":     msg,
		"timeElapsed": elapsed,
	})
	return wrapJsonResult(checkResourceReadiness.FieldName, response, err)
}

func (waitFor *WaitForCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(waitFor.RestMapper, waitFor.Kind)
	dynamicResource, err := getDynamicResourceForGvr(waitFor.ResourceCaller, *gvr, waitFor.Namespace)
	if err != nil {
		task.Status("Wait failed")
		return nil, err
	}
	task.Comment(fmt.Sprintf("Wait for %s/%s", waitFor.Kind, waitFor.ResourceName))
	task.Status("Wait for conditions")
	start := time.Now()

	param := wait.CommandParam{
		ResourceName: waitFor.ResourceName,
		Labels:       waitFor.Labels,
		Conditions:   waitFor.Conditions,
		Timeout:      waitFor.Timeout,
	}

	delegate, err := wait.NewByKind(waitFor.Kind, param)
	var msg string
	if err == nil {
		result, err := wait.For(ctx, dynamicResource, delegate)
		if err != nil {
			task.Comment(fmt.Sprintf("Wait for resource execution error: %v", err))
			task.Status("Wait failed")
			return nil, err
		}
		if result {
			msg = fmt.Sprintf("Wait finished successfully")
		} else {
			task.Comment("Wait for resource timed-out")
			task.Status("Wait failed")
			return nil, errors.Errorf("Wait for %s ended in timeout after %s", waitFor.Kind, time.Since(start).String())
		}
	} else {
		delegate, err := wait.NewForResourceByKind(waitFor.Kind, param)
		result, resourcesCount, err := wait.ForResource(ctx, dynamicResource, delegate)
		if err != nil {
			task.Comment(fmt.Sprintf("Wait for resource execution error: %v", err))
			task.Status("Wait failed")
			return nil, err
		}
		if result {
			msg = fmt.Sprintf("%d resource(s) ready", resourcesCount)
		} else {
			task.Comment("Wait for resource timed-out")
			task.Status("Wait failed")
			return nil, errors.Errorf("Wait for %s ended in timeout after %s", waitFor.Kind, time.Since(start).String())
		}
	}
	elapsed := time.Since(start).String()
	task.Status("Wait finished")
	task.Comment(fmt.Sprintf("Conditions were met"))
	response, err := json.Marshal(map[string]string{
		"message":     msg,
		"timeElapsed": elapsed,
	})
	return wrapJsonResult(waitFor.FieldName, response, err)
}

func (waitFor *WaitForCustomResourceCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(waitFor.RestMapper, waitFor.Kind)
	dynamicResource, err := getDynamicResourceForGvr(waitFor.ResourceCaller, *gvr, waitFor.Namespace)
	if err != nil {
		task.Status("Wait failed")
		return nil, err
	}
	task.Comment(fmt.Sprintf("Wait for %s/%s", waitFor.Kind, waitFor.ResourceName))
	task.Status("Wait for conditions")
	start := time.Now()

	param := wait.CommandParam{
		ResourceName: waitFor.ResourceName,
		Labels:       waitFor.Labels,
		Conditions:   waitFor.Conditions,
		Timeout:      waitFor.Timeout,
	}

	var msg string
	delegate, err := wait.NewGenericResource(param)
	result, err := wait.For(ctx, dynamicResource, delegate)
	if err != nil {
		task.Comment(fmt.Sprintf("Wait for resource execution error: %v", err))
		task.Status("Wait failed")
		return nil, err
	}
	if result {
		msg = fmt.Sprintf("Wait finished successfully")
	} else {
		task.Comment("Wait for resource timed-out")
		task.Status("Wait failed")
		return nil, errors.Errorf("Wait for %s ended in timeout after %s", waitFor.Kind, time.Since(start).String())
	}

	elapsed := time.Since(start).String()
	task.Status("Wait finished")
	task.Comment(fmt.Sprintf("Conditions were met"))
	response, err := json.Marshal(map[string]string{
		"message":     msg,
		"timeElapsed": elapsed,
	})
	return wrapJsonResult(waitFor.FieldName, response, err)
}

func (fetchResourceAsYamlCommand *FetchResourceAsYamlCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(fetchResourceAsYamlCommand.RestMapper, fetchResourceAsYamlCommand.Kind)
	if err != nil {
		klog.Errorf("Failed to find resource: %v", err)
		task.Status("Fetch failed")
		return nil, err
	}

	dynamicResource, err := getDynamicResourceForGvr(fetchResourceAsYamlCommand.ResourceCaller, *gvr, fetchResourceAsYamlCommand.Namespace)
	if err != nil {
		klog.Errorf("Failed to get dynamic resource: %v", err)
		task.Status("Fetch failed")
		return nil, err
	}

	result, err := resource.FetchResourceAsYaml(ctx, dynamicResource, fetchResourceAsYamlCommand.ResourceName)
	if err != nil {
		klog.Errorf("Failed to fetch resource as yaml: %v", err)
		task.Status("Fetch failed")
		return nil, err
	}

	return task.NewResult().String(fetchResourceAsYamlCommand.FieldName, result), nil
}

func (patchResourceCommand *PatchResourceCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(patchResourceCommand.RestMapper, patchResourceCommand.Kind)
	if err != nil {
		klog.Errorf("Failed to find resource: %v", err)
		task.Status("Patch failed")
		return nil, err
	}

	dynamicResource, err := getDynamicResourceForGvr(patchResourceCommand.ResourceCaller, *gvr, patchResourceCommand.Namespace)
	if err != nil {
		klog.Errorf("Failed to get dynamic resource: %v", err)
		task.Status("Patch failed")
		return nil, err
	}
	var msg string
	var resourceYaml string
	start := time.Now()
	if len(strings.TrimSpace(patchResourceCommand.Yaml)) != 0 {
		task.Comment("Going to patch attached YAML")
		task.Status("Patching")
		res, err := resource.PatchYaml(ctx, dynamicResource, patchResourceCommand.ResourceName, []byte(patchResourceCommand.Yaml))
		if err != nil {
			task.Comment(fmt.Sprintf("Patch command execution error: %v", err))
			task.Status("Patch failed")
			return nil, err
		}
		msg = "Successfully patched YAML"
		resourceYaml = res
	} else {
		task.Comment(fmt.Sprintf("Going to patch YAML from location %s", patchResourceCommand.YamlLocation))
		task.Status("Patching")
		res, err := resource.Patch(ctx, dynamicResource, patchResourceCommand.ResourceName, patchResourceCommand.YamlLocation)
		if err != nil {
			task.Comment(fmt.Sprintf("Patch command execution error: %v", err))
			task.Status("Patch failed")
			return nil, err
		}
		msg = fmt.Sprintf("Successfully patched [%s]", patchResourceCommand.YamlLocation)
		resourceYaml = res
	}

	elapsed := time.Since(start).String()
	task.Status("Patched")
	task.Comment(fmt.Sprintf("%s, time elapsed: %s", msg, elapsed))
	response, err := json.Marshal(map[string]string{
		"message":  msg,
		"resource": resourceYaml,
	})

	return wrapJsonResult(patchResourceCommand.FieldName, response, err)
}

func (listPersistentVolumesCommand *ListPersistentVolumesCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pv.ListPersistentVolumes(ctx, listPersistentVolumesCommand.Clientset)
	return wrapJsonResult(listPersistentVolumesCommand.FieldName, result, err)
}

func (getPersistentVolumeCommand *GetPersistentVolumeCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pv.GetPersistentVolume(ctx, getPersistentVolumeCommand.Clientset, getPersistentVolumeCommand.Name)
	return wrapJsonResult(getPersistentVolumeCommand.FieldName, result, err)
}

func (createPVCommand *CreatePersistentVolumeCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	capacity, err := mapToResourceList(createPVCommand.Capacity)
	if err != nil {
		return nil, err
	}

	var accessModes []v1.PersistentVolumeAccessMode
	for _, accessMode := range createPVCommand.AccessModes {
		accessModes = append(accessModes, v1.PersistentVolumeAccessMode(accessMode))
	}

	volumeMode := v1.PersistentVolumeMode(createPVCommand.VolumeMode)

	pvs, err := getPersistentVolumeSource(createPVCommand)
	if err != nil {
		return nil, err
	}

	var volumeNodeAffinity *v1.VolumeNodeAffinity
	if createPVCommand.NodeAffinity != "" {
		volumeNodeAffinity, err = nodeAffinityYamlToObject(createPVCommand.NodeAffinity)
		if err != nil {
			return nil, err
		}
	}

	persistentVolumeSpec := v1.PersistentVolumeSpec{
		Capacity:                      capacity,
		PersistentVolumeSource:        pvs,
		AccessModes:                   accessModes,
		PersistentVolumeReclaimPolicy: v1.PersistentVolumeReclaimPolicy(createPVCommand.PersistentVolumeReclaimPolicy),
		StorageClassName:              createPVCommand.StorageClassName,
		MountOptions:                  createPVCommand.MountOptions,
		VolumeMode:                    &volumeMode,
		NodeAffinity:                  volumeNodeAffinity,
	}

	result, err := pv.CreatePersistentVolume(ctx, createPVCommand.Clientset, createPVCommand.Name, createPVCommand.Labels, createPVCommand.Annotations, persistentVolumeSpec)
	return wrapJsonResult(createPVCommand.FieldName, result, err)
}

func (updatePVCommand *UpdatePersistentVolumeCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	data, err := getPersistentVolumePatchData(updatePVCommand)
	if err != nil {
		return nil, err
	}

	result, err := pv.UpdatePersistentVolume(ctx, updatePVCommand.Clientset, updatePVCommand.Name, data)
	return wrapJsonResult(updatePVCommand.FieldName, result, err)
}

func (deletePersistentVolumeCommand *DeletePersistentVolumeCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pv.DeletePersistentVolume(ctx, deletePersistentVolumeCommand.Clientset, deletePersistentVolumeCommand.Name)
	return wrapJsonResult(deletePersistentVolumeCommand.FieldName, result, err)
}

func (listPersistentVolumeClaimsCommand *ListPersistentVolumeClaimsCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pvc.ListPersistentVolumeClaims(ctx, listPersistentVolumeClaimsCommand.Clientset, listPersistentVolumeClaimsCommand.Namespace)
	return wrapJsonResult(listPersistentVolumeClaimsCommand.FieldName, result, err)
}

func (getPersistentVolumeClaimCommand *GetPersistentVolumeClaimCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pvc.GetPersistentVolumeClaim(ctx, getPersistentVolumeClaimCommand.Clientset, getPersistentVolumeClaimCommand.Name, getPersistentVolumeClaimCommand.Namespace)
	return wrapJsonResult(getPersistentVolumeClaimCommand.FieldName, result, err)
}

func (createPVCCommand *CreatePersistentVolumeClaimCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	var accessModes []v1.PersistentVolumeAccessMode
	for _, accessMode := range createPVCCommand.AccessModes {
		accessModes = append(accessModes, v1.PersistentVolumeAccessMode(accessMode))
	}

	var err error
	var labelSelector *metav1.LabelSelector
	if createPVCCommand.LabelSelector != "" {
		labelSelector, err = labelSelectorYamlToObject(createPVCCommand.LabelSelector)
		if err != nil {
			return nil, err
		}
	}

	volumeMode := v1.PersistentVolumeMode(createPVCCommand.VolumeMode)

	var dataSource *v1.TypedLocalObjectReference
	if createPVCCommand.DataSourceKind != "" && createPVCCommand.DataSourceName != "" {
		dataSource = &v1.TypedLocalObjectReference{
			APIGroup: &createPVCCommand.DataSourceApiGroup,
			Kind:     createPVCCommand.DataSourceKind,
			Name:     createPVCCommand.DataSourceName,
		}
	}

	var dataSourceRef *v1.TypedObjectReference
	if createPVCCommand.DataSourceRefKind != "" && createPVCCommand.DataSourceRefName != "" {
		dataSourceRef = &v1.TypedObjectReference{
			APIGroup:  &createPVCCommand.DataSourceRefApiGroup,
			Kind:      createPVCCommand.DataSourceRefKind,
			Name:      createPVCCommand.DataSourceRefName,
			Namespace: &createPVCCommand.DataSourceRefNamespace,
		}
	}

	resourceRequirementsLimits, err := mapToResourceList(createPVCCommand.ResourceRequirementsLimits)
	if err != nil {
		return nil, err
	}

	resourceRequirementsRequests, err := mapToResourceList(createPVCCommand.ResourceRequirementsRequests)
	if err != nil {
		return nil, err
	}

	persistentVolumeClaimSpec := v1.PersistentVolumeClaimSpec{
		AccessModes: accessModes,
		Selector:    labelSelector,
		Resources: v1.VolumeResourceRequirements{
			Limits:   resourceRequirementsLimits,
			Requests: resourceRequirementsRequests,
		},
		VolumeName:       createPVCCommand.VolumeName,
		StorageClassName: &createPVCCommand.StorageClassName,
		VolumeMode:       &volumeMode,
		DataSource:       dataSource,
		DataSourceRef:    dataSourceRef,
	}
	result, err := pvc.CreatePersistentVolumeClaim(ctx, createPVCCommand.Clientset, createPVCCommand.Name, createPVCCommand.Namespace, createPVCCommand.Labels, createPVCCommand.Annotations, persistentVolumeClaimSpec)
	return wrapJsonResult(createPVCCommand.FieldName, result, err)
}

func (updatePVCCommand *UpdatePersistentVolumeClaimCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	data, err := getPersistentVolumeClaimPatchData(updatePVCCommand)
	if err != nil {
		return nil, err
	}

	result, err := pvc.UpdatePersistentVolumeClaim(ctx, updatePVCCommand.Clientset, updatePVCCommand.Name, updatePVCCommand.Namespace, data)
	return wrapJsonResult(updatePVCCommand.FieldName, result, err)
}

func (deletePersistentVolumeClaimCommand *DeletePersistentVolumeClaimCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := pvc.DeletePersistentVolumeClaim(ctx, deletePersistentVolumeClaimCommand.Clientset, deletePersistentVolumeClaimCommand.Name, deletePersistentVolumeClaimCommand.Namespace)
	return wrapJsonResult(deletePersistentVolumeClaimCommand.FieldName, result, err)
}

func (command *TestConnectionCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	tester := &connection.KubernetesConnectionTester{
		Ctx:       ctx,
		Clientset: command.Clientset,
	}
	return test.TestConnection(tester)
}

func (command *ExecCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	result, err := exec.ExecuteCommand(ctx, command.Clientset, command.Config, command.Namespace, command.PodName, command.Container, command.Command, command.ReturnResult)
	return wrapJsonResult(command.FieldName, result, err)
}

func (command *NamespaceLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	return lookup.Namespaces(ctx, command.Clientset)
}

func (command *SecretLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	return lookup.Secrets(ctx, command.Clientset, ns)
}

func (command *ConfigMapLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	return lookup.ConfigMaps(ctx, command.Clientset, ns)
}

func (command *PodLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	return lookup.Pods(ctx, command.Clientset, ns)
}

func (command *PodContainerLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	pn := extractInputField(command.CI, "podName")
	return lookup.PodContainers(ctx, command.Clientset, ns, pn)
}

func (command *GroupLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	return lookup.Groups(ctx, command.DiscoveryInterface)
}

func (command *VersionLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	return lookup.Versions(ctx, command.DiscoveryInterface)
}

func (command *KindLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	return lookup.Kinds(ctx, command.DiscoveryInterface)
}

func (command *KindResourceLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	kind := extractInputField(command.CI, "kind")
	gvr, err := findGvrForResource(command.RestMapper, kind)
	if err != nil {
		klog.Errorf("Failed to find resource: %v", err)
		task.Status("Fetch failed")
		return nil, err
	}

	ns := extractInputField(command.CI, "namespace")
	dynamicResource, err := getDynamicResourceForGvr(command.ResourceCaller, *gvr, ns)
	if err != nil {
		klog.Errorf("Failed to get dynamic resource: %v", err)
		task.Status("Fetch failed")
		return nil, err
	}

	return lookup.Resources(ctx, dynamicResource)
}

func (command *GVKResourceLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	group := extractInputField(command.CI, "group")
	version := extractInputField(command.CI, "version")
	kind := extractInputField(command.CI, "kind")
	dynamicResource, err := getDynamicResourceForGvk(command.ResourceCaller, schema.GroupVersionKind{Group: group, Version: version, Kind: kind}, ns)
	if err != nil {
		task.Status("List failed")
		return nil, err
	}

	return lookup.Resources(ctx, dynamicResource)
}

func (command *PersistentVolumeLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	return lookup.PersistentVolumes(ctx, command.Clientset)
}

func (command *PersistentVolumeClaimLookup) FetchResult(ctx context.Context) (*task.Result, error) {
	ns := extractInputField(command.CI, "namespace")
	return lookup.PersistentVolumeClaims(ctx, command.Clientset, ns)
}

func (command *DeleteResourceCommand) FetchResult(ctx context.Context) (*task.Result, error) {
	gvr, err := findGvrForResource(command.RestMapper, command.Kind)
	if err != nil {
		klog.Errorf("Failed to find resource: %v", err)
		task.Status("Deleting resource failed")
		return nil, err
	}

	dynamicResource, err := getDynamicResourceForGvr(command.ResourceCaller, *gvr, command.Namespace)
	if err != nil {
		klog.Errorf("Failed to get dynamic resource: %v", err)
		task.Status("Deleting resource failed")
		return nil, err
	}

	result, err := resource.DeleteResource(ctx, dynamicResource, command.Name)
	return wrapJsonResult(command.FieldName, result, err)
}
