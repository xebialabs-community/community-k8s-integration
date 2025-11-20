package pv

import (
	"context"
	"encoding/json"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ListPersistentVolumes(ctx context.Context, clientset kubernetes.Interface) (json.RawMessage, error) {
	persistenceVolumes, err := clientset.CoreV1().PersistentVolumes().List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]interface{}{"persistentVolumes": persistenceVolumes.Items})
}
