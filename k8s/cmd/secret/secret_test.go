package secret

import (
	"context"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestGetSecret(t *testing.T) {
	tests := []struct {
		namespace  string
		secretName string
		dataField  string
		output     string
		err        error
	}{
		{
			"default",
			"initial-secret",
			"password",
			"password",
			nil,
		},
		{
			"default",
			"non-existing-secret",
			"password",
			"",
			fmt.Errorf("secrets \"non-existing-secret\" not found"),
		},
	}

	client := fake.NewSimpleClientset(&corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Name:        "initial-secret",
			Namespace:   "default",
			Annotations: map[string]string{},
		},
		Data: map[string][]byte{
			"password": []byte("password"),
		},
	})

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Get dataField %s of Secret %s in namespace %s", ts.dataField, ts.secretName, ts.namespace), func(t *testing.T) {
			result, err := GetSecret(context.Background(), client, ts.namespace, ts.secretName, ts.dataField)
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
