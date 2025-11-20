package apply

import (
	"fmt"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2"
)

func discardGenerateNameObjects(unstructuredObj unstructured.Unstructured) error {
	if len(unstructuredObj.GetName()) == 0 {
		metadata, _ := meta.Accessor(unstructuredObj)
		generateName := metadata.GetGenerateName()
		if len(generateName) > 0 {
			return fmt.Errorf("from %s: cannot use generate name with apply", generateName)
		}
	}
	return nil
}

func validateLastAppliedConfig(serverUnstructuredObj *unstructured.Unstructured) {
	metadata, _ := meta.Accessor(serverUnstructuredObj)
	annotationMap := metadata.GetAnnotations()
	if _, ok := annotationMap[core.LastAppliedConfigAnnotation]; !ok {
		klog.Warningf("[%s] use apply on resource created by either kubectl create --save-config or apply.", metadata.GetName())
	}
}
