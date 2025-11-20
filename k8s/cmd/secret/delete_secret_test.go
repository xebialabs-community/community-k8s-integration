package secret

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

func TestDeleteSecret(t *testing.T) {
	tests := []struct {
		namespace  string
		secretName string
		output     json.RawMessage
		err        error
	}{
		{
			"default",
			"initial-secret",
			json.RawMessage(`{"message":"secret 'initial-secret' successfully deleted"}`),
			nil,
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
		t.Run(fmt.Sprintf("Delete secret %s in namespace %s", ts.secretName, ts.namespace), func(t *testing.T) {
			result, err := DeleteSecret(context.Background(), client, ts.namespace, ts.secretName)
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
