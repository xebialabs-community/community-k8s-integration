package resource

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func DeleteResource(ctx context.Context, dynamicResource dynamic.ResourceInterface, resourceName string) (json.RawMessage, error) {
	err := dynamicResource.Delete(ctx, resourceName, metav1.DeleteOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("resource '%s' successfully deleted", resourceName)})
}
