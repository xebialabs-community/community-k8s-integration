package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func GetAnnotation(ctx context.Context, dr dynamic.ResourceInterface, name string, annotation string) (json.RawMessage, error) {
	data, err := dr.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	annotations := data.GetAnnotations()
	if annotations == nil || len(annotations[annotation]) == 0 {
		return nil, fmt.Errorf("annotation '%s' doesn't exist on resource '%s'", annotation, name)
	} else {
		return json.Marshal(map[string]string{annotation: annotations[annotation]})
	}
}
