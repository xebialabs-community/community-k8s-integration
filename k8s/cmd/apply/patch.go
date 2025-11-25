package apply

import (
	"context"
	"fmt"
	core "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/jsonmergepatch"
	"k8s.io/apimachinery/pkg/util/mergepatch"
	"k8s.io/apimachinery/pkg/util/strategicpatch"
	"k8s.io/client-go/dynamic"
)

func patch(ctx context.Context, resourceInterface dynamic.ResourceInterface, serverUnstructuredObj *unstructured.Unstructured, unstructuredObj unstructured.Unstructured, modified []byte, evidence *DecodingEvidence) (*unstructured.Unstructured, error) {
	patchBytes, patchType, err := preparePatch(serverUnstructuredObj, modified, unstructuredObj.GetName(), *evidence.GroupVersionKind)
	if err != nil {
		return nil, err
	}
	return resourceInterface.Patch(ctx, unstructuredObj.GetName(), patchType, patchBytes, metaV1.PatchOptions{})
}

func preparePatch(currentUnstr *unstructured.Unstructured, modified []byte, name string, gvk schema.GroupVersionKind) ([]byte, types.PatchType, error) {
	current, err := currentUnstr.MarshalJSON()
	if err != nil {
		return nil, "", fmt.Errorf("serializing current configuration from: %v, %v", currentUnstr, err)
	}

	original, err := GetOriginalConfiguration(currentUnstr)
	if err != nil {
		return nil, "", fmt.Errorf("retrieving original configuration from: %s, %v", name, err)
	}

	var patchType types.PatchType
	var patch []byte

	versionedObject, err := Scheme.New(gvk)
	switch {
	case runtime.IsNotRegisteredError(err):
		patchType = types.MergePatchType
		preconditions := []mergepatch.PreconditionFunc{
			mergepatch.RequireKeyUnchanged("apiVersion"),
			mergepatch.RequireKeyUnchanged("kind"),
			mergepatch.RequireKeyUnchanged("name"),
		}
		patch, err = jsonmergepatch.CreateThreeWayJSONMergePatch(original, modified, current, preconditions...)
		if err != nil {
			if mergepatch.IsPreconditionFailed(err) {
				return nil, "", fmt.Errorf("at least one of apiVersion, kind and name was changed")
			}
			return nil, "", fmt.Errorf("unable to apply patch, %v", err)
		}
	case err == nil:
		patchType = types.StrategicMergePatchType
		lookupPatchMeta, err := strategicpatch.NewPatchMetaFromStruct(versionedObject)
		if err != nil {
			return nil, "", err
		}
		patch, err = strategicpatch.CreateThreeWayMergePatch(original, modified, current, lookupPatchMeta, true)
		if err != nil {
			return nil, "", err
		}
	case err != nil:
		return nil, "", fmt.Errorf("getting instance of versioned object %v for: %v", gvk, err)
	}

	return patch, patchType, nil
}

func GetOriginalConfiguration(obj runtime.Object) ([]byte, error) {
	annots, err := metadataAccessor.Annotations(obj)
	if err != nil {
		return nil, err
	}

	if annots == nil {
		return nil, nil
	}

	original, ok := annots[core.LastAppliedConfigAnnotation]
	if !ok {
		return nil, nil
	}

	return []byte(original), nil
}
