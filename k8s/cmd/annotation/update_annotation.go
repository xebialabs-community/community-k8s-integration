package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func UpdateAnnotation(ctx context.Context, dr dynamic.ResourceInterface, name string, annotation string, annotationValue string) (json.RawMessage, error) {
	data, err := dr.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	annotations := data.GetAnnotations()
	if annotations == nil || len(annotations[annotation]) == 0 {
		return nil, fmt.Errorf("annotation '%s' doesn't exist on resource '%s'", annotation, name)
	} else {
		annotations[annotation] = annotationValue
	}
	data.SetAnnotations(annotations)

	_, err = dr.Update(ctx, data, metav1.UpdateOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("annotation '%s' successfully updated with value '%s'", annotation, annotationValue)})
}
