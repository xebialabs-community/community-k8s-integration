package pvc

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

func UpdatePersistentVolumeClaim(ctx context.Context, clientset kubernetes.Interface, name string, namespace string, data []byte) (json.RawMessage, error) {
	pv, err := clientset.CoreV1().PersistentVolumeClaims(namespace).Patch(ctx, name, types.StrategicMergePatchType, data, metav1.PatchOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume claim '%s' successfully updated", pv.Name)})
}
