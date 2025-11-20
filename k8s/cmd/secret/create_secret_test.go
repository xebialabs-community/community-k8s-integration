package secret

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestCreateSecret(t *testing.T) {
	tests := []struct {
		namespace  string
		secretName string
		secretType string
		data       map[string]string
		output     json.RawMessage
		err        error
	}{
		{
			"default",
			"initial-secret",
			"Opaque",
			map[string]string{"password": "password"},
			json.RawMessage(`{"message":"secret 'initial-secret' successfully created"}`),
			nil,
		},
	}

	client := fake.NewSimpleClientset()

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Create secret %s in namespace %s", ts.secretName, ts.namespace), func(t *testing.T) {
			result, err := CreateSecret(context.Background(), client, ts.namespace, ts.secretName, ts.secretType, ts.data)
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
