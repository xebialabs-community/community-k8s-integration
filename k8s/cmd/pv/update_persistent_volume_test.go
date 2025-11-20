package pv

import (
	"context"
	"encoding/json"
	"fmt"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestUpdatePersistentVolume(t *testing.T) {
	pv := v1.PersistentVolume{
		ObjectMeta: metav1.ObjectMeta{Name: "pv1"},
	}

	client := fake.NewSimpleClientset()
	client.CoreV1().PersistentVolumes().Create(context.Background(), &pv, metav1.CreateOptions{})
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume '%s' successfully updated", pv.Name)})

	patch := make(map[string]interface{})
	patch["metadata"] = map[string]interface{}{"labels": map[string]string{"label1": "value2"}}
	data, _ := json.Marshal(patch)

	tests := []struct {
		name   string
		data   []byte
		output json.RawMessage
		err    error
	}{
		{
			pv.Name,
			data,
			expectedResponse,
			nil,
		},
		{
			"unknown",
			nil,
			nil,
			fmt.Errorf("persistentvolumes \"unknown\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("UpdatePersistentVolume"), func(t *testing.T) {
			result, err := UpdatePersistentVolume(context.Background(), client, ts.name, ts.data)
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
