package secret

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

func TestUpdateSecret(t *testing.T) {
	tests := []struct {
		client     kubernetes.Interface
		namespace  string
		secretName string
		secretType string
		data       map[string]string
		output     json.RawMessage
		err        error
	}{
		{
			fake.NewSimpleClientset(&corev1.Secret{
				ObjectMeta: v1.ObjectMeta{
					Name:        "initial-secret",
					Namespace:   "default",
					Annotations: map[string]string{},
				},
				Data: map[string][]byte{
					"password": []byte("password"),
				},
			}),
			"default",
			"initial-secret",
			"Opaque",
			map[string]string{"password": "password"},
			json.RawMessage(`{"message":"secret 'initial-secret' successfully updated"}`),
			nil,
		},
		{
			fake.NewSimpleClientset(&corev1.Secret{
				ObjectMeta: v1.ObjectMeta{
					Name:        "non-existing-secret",
					Namespace:   "default",
					Annotations: map[string]string{},
				},
				Data: map[string][]byte{
					"password": []byte("password"),
				},
			}),
			"default",
			"initial-secret",
			"Opaque",
			map[string]string{"password": "password"},
			nil,
			fmt.Errorf("secrets \"initial-secret\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Update secret %s in namespace %s", ts.secretName, ts.namespace), func(t *testing.T) {
			result, err := UpdateSecret(context.Background(), ts.client, ts.namespace, ts.secretName, ts.secretType, ts.data)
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
