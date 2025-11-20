package namespace

import (
	"context"
	"encoding/json"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ListNamespaces(ctx context.Context, clientset kubernetes.Interface) (json.RawMessage, error) {
	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var namespaceList []string
	for _, namespace := range namespaces.Items {
		namespaceList = append(namespaceList, namespace.Name)
	}

	if namespaceList == nil {
		return json.Marshal(map[string]string{"namespaces": "no namespaces found in cluster"})
	}
	return json.Marshal(map[string][]string{"namespaces": namespaceList})
}
