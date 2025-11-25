package annotation

import (
	"context"
	"encoding/json"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func ListAnnotations(ctx context.Context, dr dynamic.ResourceInterface, resourceName string) (json.RawMessage, error) {
	data, err := dr.Get(ctx, resourceName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(data.GetAnnotations())
}
