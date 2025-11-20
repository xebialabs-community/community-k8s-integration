package apply

import (
	"context"
	"fmt"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/klog/v2"
	"net/http"
)

func applyServerSide(ctx context.Context, resourceInterface dynamic.ResourceInterface, unstructuredObj unstructured.Unstructured, evidence *DecodingEvidence) error {
	klog.Info("Executing server-side apply.")
	if _, ok := unstructuredObj.GetAnnotations()[core.LastAppliedConfigAnnotation]; ok {
		annotations := unstructuredObj.GetAnnotations()
		delete(annotations, core.LastAppliedConfigAnnotation)
		unstructuredObj.SetAnnotations(annotations)
	}
	unstructuredObj.SetManagedFields(nil)
	klog.Warningf("Please, remove managedFields for apply command, %#v\n", unstructuredObj)

	force := true
	opts := metaV1.PatchOptions{FieldManager: "k8sutil", Force: &force}
	if _, err := resourceInterface.Patch(ctx, unstructuredObj.GetName(), types.ApplyPatchType, evidence.Json, opts); err != nil {
		if isIncompatibleServerError(err) {
			err = fmt.Errorf("server-side apply not available on the server: (%v)", err)
		}
		return err
	}
	return nil
}

func isIncompatibleServerError(err error) bool {
	if _, ok := err.(*errors.StatusError); !ok {
		return false
	}
	// server-side-apply failed
	return err.(*errors.StatusError).Status().Code == http.StatusUnsupportedMediaType
}
