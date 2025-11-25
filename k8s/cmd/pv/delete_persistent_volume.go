package pv

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func DeletePersistentVolume(ctx context.Context, clientset kubernetes.Interface, persistentVolume string) (json.RawMessage, error) {
	err := clientset.CoreV1().PersistentVolumes().Delete(ctx, persistentVolume, metav1.DeleteOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume '%s' successfully deleted", persistentVolume)})
}
