package configmap

import (
	"context"
	"encoding/json"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func GetConfigMap(ctx context.Context, clientSet kubernetes.Interface, namespace string, configMapName string, dataField string) (json.RawMessage, error) {
	configMap, err := clientSet.CoreV1().ConfigMaps(namespace).Get(ctx, configMapName, v1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]interface{}{dataField: configMap.Data[dataField]})
}
