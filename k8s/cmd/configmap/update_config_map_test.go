package configmap

import (
	"context"
	"encoding/json"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestUpdateConfigMap(t *testing.T) {
	tests := []struct {
		client        kubernetes.Interface
		namespace     string
		configMapName string
		data          map[string]string
		output        json.RawMessage
		err           error
	}{
		{
			fake.NewSimpleClientset(&corev1.ConfigMap{
				TypeMeta: v1.TypeMeta{
					Kind:       "ConfigMap",
					APIVersion: "v1",
				},
				ObjectMeta: v1.ObjectMeta{
					Name:      "initial-configMap",
					Namespace: "default",
				},
				Data: map[string]string{"data": "data-initial"},
			}),
			"default",
			"initial-configMap",
			map[string]string{"data": "data-initial"},
			json.RawMessage(`{"message":"configMap 'initial-configMap' successfully updated"}`),
			nil,
		},
		{
			fake.NewSimpleClientset(&corev1.ConfigMap{
				TypeMeta: v1.TypeMeta{
					Kind:       "ConfigMap",
					APIVersion: "v1",
				},
				ObjectMeta: v1.ObjectMeta{
					Name:      "initial-configMap",
					Namespace: "default",
				},
			}),
			"default",
			"non-existing-configMap",
			map[string]string{"data": "data-initial"},
			nil,
			fmt.Errorf("configmaps \"non-existing-configMap\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Update configMap %s in namespace %s", ts.configMapName, ts.namespace), func(t *testing.T) {
			result, err := UpdateConfigMap(context.Background(), ts.client, ts.namespace, ts.configMapName, ts.data)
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
