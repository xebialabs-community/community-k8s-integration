package namespace

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestCreateNamespace(t *testing.T) {
	ns1 := "ns1"

	client := fake.NewSimpleClientset()

	tests := []struct {
		namespace string
		output    json.RawMessage
		err       error
	}{
		{
			ns1,
			json.RawMessage(fmt.Sprintf("{\"message\":\"namespace '%s' successfully created\"}", ns1)),
			nil,
		},
		{
			ns1,
			nil,
			fmt.Errorf("namespaces \"%s\" already exists", ns1),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("CreateNamespace[namespace=%s]", ts.namespace), func(t *testing.T) {
			result, err := CreateNamespace(context.Background(), client, ts.namespace)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", string(result), string(ts.output))
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
