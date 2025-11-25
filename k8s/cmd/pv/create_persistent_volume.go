package pv

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CreatePersistentVolume(ctx context.Context, clientset kubernetes.Interface, name string, labels map[string]string, annotations map[string]string, spec v1.PersistentVolumeSpec) (json.RawMessage, error) {
	pv, err := clientset.CoreV1().PersistentVolumes().Create(ctx, &v1.PersistentVolume{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Labels:      labels,
			Annotations: annotations,
		},
		Spec: spec,
	}, metav1.CreateOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume '%s' successfully created", pv.Name)})
}
