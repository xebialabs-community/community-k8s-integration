package pvc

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

func TestUpdatePersistentVolumeClaim(t *testing.T) {
	ns := v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "ns1"},
	}
	pvc := v1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "pvc1"},
	}

	client := fake.NewSimpleClientset()
	client.CoreV1().Namespaces().Create(context.Background(), &ns, metav1.CreateOptions{})
	client.CoreV1().PersistentVolumeClaims(ns.Name).Create(context.Background(), &pvc, metav1.CreateOptions{})
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume claim '%s' successfully updated", pvc.Name)})

	patch := make(map[string]interface{})
	patch["metadata"] = map[string]interface{}{"labels": map[string]string{"label1": "value2"}}
	data, _ := json.Marshal(patch)

	tests := []struct {
		name      string
		namespace string
		data      []byte
		output    json.RawMessage
		err       error
	}{
		{
			pvc.Name,
			ns.Name,
			data,
			expectedResponse,
			nil,
		},
		{
			"unknown",
			ns.Name,
			nil,
			nil,
			fmt.Errorf("persistentvolumeclaims \"unknown\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("UpdatePersistentVolumeClaim"), func(t *testing.T) {
			result, err := UpdatePersistentVolumeClaim(context.Background(), client, ts.name, ts.namespace, ts.data)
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
