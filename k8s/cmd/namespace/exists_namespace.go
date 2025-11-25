package namespace

import (
	"context"
	"encoding/json"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"strings"
)

func ExistsNamespace(ctx context.Context, clientset kubernetes.Interface, namespace string) (json.RawMessage, error) {
	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	for _, ns := range namespaces.Items {
		if strings.EqualFold(ns.Name, namespace) {
			return json.Marshal(map[string]bool{"exists": true})
		}
	}

	return json.Marshal(map[string]bool{"exists": false})
}
