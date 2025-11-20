package service

import (
	"context"
	"encoding/json"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ListServices(ctx context.Context, clientset kubernetes.Interface, namespace string) (json.RawMessage, error) {
	services, err := clientset.CoreV1().Services(namespace).List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]interface{}{"services": services.Items})
}
