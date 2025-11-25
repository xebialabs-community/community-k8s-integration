package configmap

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestCreateConfigMap(t *testing.T) {
	tests := []struct {
		namespace     string
		configMapName string
		data          map[string]string
		output        json.RawMessage
		err           error
	}{
		{
			"default",
			"initial-configMap",
			map[string]string{"data": "initial-data"},
			json.RawMessage(`{"message":"configMap 'initial-configMap' successfully created"}`),
			nil,
		},
	}

	client := fake.NewSimpleClientset()

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Create configMap %s in namespace %s", ts.configMapName, ts.namespace), func(t *testing.T) {
			result, err := CreateConfigMap(context.Background(), client, ts.namespace, ts.configMapName, ts.data)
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
