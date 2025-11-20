package configmap

import (
	"context"
	"encoding/json"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

func PatchConfigMap(ctx context.Context, clientset kubernetes.Interface, namespace string, configMapName string, data map[string]string) (json.RawMessage, error) {
	updConfigMap := corev1.ConfigMap{
		Data: data,
	}
	payloadBytes, err := json.Marshal(updConfigMap)
	if err != nil {
		return nil, err
	}
	configMap, err := clientset.CoreV1().ConfigMaps(namespace).Patch(ctx, configMapName, types.MergePatchType, payloadBytes, v1.PatchOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("configMap '%s' successfully patched", configMap.Name)})
}
