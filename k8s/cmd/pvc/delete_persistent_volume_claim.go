package pvc

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func DeletePersistentVolumeClaim(ctx context.Context, clientset kubernetes.Interface, persistentVolume string, namespace string) (json.RawMessage, error) {
	err := clientset.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, persistentVolume, metav1.DeleteOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume claim '%s' successfully deleted", persistentVolume)})
}
