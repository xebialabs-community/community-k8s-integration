package configmap

import (
	"context"
	"encoding/json"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestDeleteConfigMap(t *testing.T) {
	tests := []struct {
		namespace     string
		configMapName string
		output        json.RawMessage
		err           error
	}{
		{
			"default",
			"initial-configMap",
			json.RawMessage(`{"message":"configMap 'initial-configMap' successfully deleted"}`),
			nil,
		},
		{
			"default",
			"non-existing-configMap",
			nil,
			fmt.Errorf("configmaps \"non-existing-configMap\" not found"),
		},
	}

	client := fake.NewSimpleClientset(&corev1.ConfigMap{
		TypeMeta: v1.TypeMeta{
			Kind:       "ConfigMap",
			APIVersion: "v1",
		},
		ObjectMeta: v1.ObjectMeta{
			Name:      "initial-configMap",
			Namespace: "default",
		},
	})

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Delete configMap %s in namespace %s", ts.configMapName, ts.namespace), func(t *testing.T) {
			result, err := DeleteConfigMap(context.Background(), client, ts.namespace, ts.configMapName)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", result, ts.output)
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
