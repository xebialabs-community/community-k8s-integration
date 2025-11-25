package namespace

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestDeleteNamespace(t *testing.T) {
	existingNamespace := "existingNamespace"
	nonExistingNamespace := "nonExistingNamespace"

	client := fake.NewSimpleClientset()

	client.CoreV1().Namespaces().Create(context.TODO(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: existingNamespace},
	}, metav1.CreateOptions{})

	tests := []struct {
		namespace string
		output    json.RawMessage
		err       error
	}{
		{
			nonExistingNamespace,
			nil,
			fmt.Errorf("namespaces \"%s\" not found", nonExistingNamespace),
		},
		{
			existingNamespace,
			json.RawMessage(fmt.Sprintf("{\"message\":\"namespace '%s' successfully deleted\"}", existingNamespace)),
			nil,
		},
		{
			existingNamespace,
			nil,
			fmt.Errorf("namespaces \"%s\" not found", existingNamespace),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("DeleteNamespace[namespace=%s]", ts.namespace), func(t *testing.T) {
			result, err := DeleteNamespace(context.Background(), client, ts.namespace)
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
