package resource

import (
	"context"
	"github.com/digital-ai/release-integration-sdk-go/util"
	"gopkg.in/yaml.v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
)

func Patch(ctx context.Context, dr dynamic.ResourceInterface, name string, yamlLocation string) (string, error) {
	content, err := util.GetContentFromUrl(yamlLocation)
	if err != nil {
		return "", err
	}
	return PatchYaml(ctx, dr, name, content)
}

func PatchYaml(ctx context.Context, dr dynamic.ResourceInterface, name string, data []byte) (string, error) {
	jsonData, _ := util.YamlToJson(data)

	resource, err := dr.Patch(ctx, name, types.MergePatchType, jsonData, metav1.PatchOptions{})
	if err != nil {
		return "", err
	}

	resourceYaml, err := yaml.Marshal(resource.Object)
	if err != nil {
		return "", err
	}

	return string(resourceYaml), nil
}
