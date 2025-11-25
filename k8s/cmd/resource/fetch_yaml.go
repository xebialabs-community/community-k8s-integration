package resource

import (
	"context"
	"gopkg.in/yaml.v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func FetchResourceAsYaml(ctx context.Context, dr dynamic.ResourceInterface, name string) (string, error) {

	resource, err := dr.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}

	resourceYaml, err := yaml.Marshal(resource.Object)
	if err != nil {
		return "", err
	}

	return string(resourceYaml), nil
}
