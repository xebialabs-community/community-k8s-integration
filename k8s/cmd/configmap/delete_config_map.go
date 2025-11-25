package configmap

import (
	"context"
	"encoding/json"
	"fmt"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func DeleteConfigMap(ctx context.Context, clientset kubernetes.Interface, namespace string, configMapName string) (json.RawMessage, error) {
	err := clientset.CoreV1().ConfigMaps(namespace).Delete(ctx, configMapName, v1.DeleteOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("configMap '%s' successfully deleted", configMapName)})
}
