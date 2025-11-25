package pvc

import (
	"context"
	"encoding/json"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func GetPersistentVolumeClaim(ctx context.Context, clientset kubernetes.Interface, name string, namespace string) (json.RawMessage, error) {
	pv, err := clientset.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(pv)
}
