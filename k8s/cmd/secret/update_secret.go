package secret

import (
	"context"
	"encoding/json"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func UpdateSecret(ctx context.Context, clientset kubernetes.Interface, namespace string, secretName string, secretType string, data map[string]string) (json.RawMessage, error) {
	secret, err := clientset.CoreV1().Secrets(namespace).Update(ctx, &corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
		Type:       corev1.SecretType(secretType),
		StringData: data,
	}, v1.UpdateOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("secret '%s' successfully updated", secret.Name)})
}
