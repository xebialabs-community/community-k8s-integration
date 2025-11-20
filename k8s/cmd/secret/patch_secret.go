package secret

import (
	"context"
	"encoding/json"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
)

func PatchSecret(ctx context.Context, clientset kubernetes.Interface, namespace string, secretName string, data map[string]string) (json.RawMessage, error) {
	updSec := corev1.Secret{
		StringData: data,
	}
	payloadBytes, err := json.Marshal(updSec)
	if err != nil {
		return nil, err
	}
	secret, err := clientset.CoreV1().Secrets(namespace).Patch(ctx, secretName, types.MergePatchType, payloadBytes, v1.PatchOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("secret '%s' successfully patched", secret.Name)})
}
