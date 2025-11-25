package apply

import (
	"context"
	"fmt"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic"
	"k8s.io/klog/v2"
)

func createOrPatch(ctx context.Context, decodingEvidence *DecodingEvidence, resourceInterface dynamic.ResourceInterface, unstructuredObj unstructured.Unstructured) (*unstructured.Unstructured, error) {
	klog.Infof("Create or patch %s resource interface", unstructuredObj.GetName())

	modified, err := getModifiedConfiguration(decodingEvidence.DecodingSerializer, true, unstructured.UnstructuredJSONScheme)
	if err != nil {
		return nil, fmt.Errorf("retrieving modified configuration from:\n%s\nfor:%v", unstructuredObj.GetName(), err)
	}

	serverUnstructuredObj, err := resourceInterface.Get(ctx, unstructuredObj.GetName(), metaV1.GetOptions{})
	if err != nil {
		if !errors.IsNotFound(err) {
			return nil, fmt.Errorf("retrieving current configuration of:\n%s\nfrom server for:%v", unstructuredObj.GetName(), err)
		}

		klog.Infof("The resource [%s] is creating: %s", unstructuredObj.GetKind(), unstructuredObj.GetName())
		// Create the resource if it doesn't exist
		// First, update the annotation such as kubectl apply
		if err := createApplyAnnotation(&unstructuredObj, unstructured.UnstructuredJSONScheme); err != nil {
			return nil, fmt.Errorf("creating %s error: %v", unstructuredObj.GetName(), err)
		}

		return resourceInterface.Create(ctx, &unstructuredObj, metaV1.CreateOptions{})
	}

	klog.Infof("The resource [%s] is creating: %s", unstructuredObj.GetKind(), unstructuredObj.GetName())
	validateLastAppliedConfig(serverUnstructuredObj)

	return patch(ctx, resourceInterface, serverUnstructuredObj, unstructuredObj, modified, decodingEvidence)
}

func createApplyAnnotation(obj runtime.Object, codec runtime.Encoder) error {
	modified, err := getModifiedConfiguration(obj, false, codec)
	if err != nil {
		return err
	}
	return setOriginalConfiguration(obj, modified)
}

func getModifiedConfiguration(obj runtime.Object, annotate bool, codec runtime.Encoder) ([]byte, error) {
	annotations, err := metadataAccessor.Annotations(obj)
	if err != nil {
		return nil, err
	}

	if annotations == nil {
		annotations = map[string]string{}
	}

	original := annotations[core.LastAppliedConfigAnnotation]
	delete(annotations, core.LastAppliedConfigAnnotation)
	if err := metadataAccessor.SetAnnotations(obj, annotations); err != nil {
		return nil, err
	}

	var modified []byte
	modified, err = runtime.Encode(codec, obj)
	if err != nil {
		return nil, err
	}

	if annotate {
		annotations[core.LastAppliedConfigAnnotation] = string(modified)
		if err := metadataAccessor.SetAnnotations(obj, annotations); err != nil {
			return nil, err
		}

		modified, err = runtime.Encode(codec, obj)
		if err != nil {
			return nil, err
		}
	}

	// Restore the object to its original condition.
	annotations[core.LastAppliedConfigAnnotation] = original
	if err := metadataAccessor.SetAnnotations(obj, annotations); err != nil {
		return nil, err
	}

	return modified, nil
}

// SetOriginalConfiguration sets the original configuration of the object
// as the annotation on the object for later use in computing a three way patch.
func setOriginalConfiguration(obj runtime.Object, original []byte) error {
	if len(original) < 1 {
		return nil
	}

	annots, err := metadataAccessor.Annotations(obj)
	if err != nil {
		return err
	}

	if annots == nil {
		annots = map[string]string{}
	}

	annots[core.LastAppliedConfigAnnotation] = string(original)
	return metadataAccessor.SetAnnotations(obj, annots)
}
