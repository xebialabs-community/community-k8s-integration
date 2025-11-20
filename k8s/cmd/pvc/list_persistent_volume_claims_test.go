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

func TestListPersistentVolumeClaims(t *testing.T) {
	ns := v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "ns1"},
	}

	persistentVolumeClaims := []*v1.PersistentVolumeClaim{
		{ObjectMeta: metav1.ObjectMeta{Name: "pvc1", Namespace: ns.Name}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pvc2", Namespace: ns.Name}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pvc3", Namespace: ns.Name}},
	}

	client := fake.NewSimpleClientset()

	client.CoreV1().Namespaces().Create(context.Background(), &ns, metav1.CreateOptions{})

	for _, pvc := range persistentVolumeClaims {
		client.CoreV1().PersistentVolumeClaims(ns.Name).Create(context.Background(), pvc, metav1.CreateOptions{})
	}

	expectedResponse, _ := json.Marshal(map[string][]*v1.PersistentVolumeClaim{"persistentVolumeClaims": {persistentVolumeClaims[0], persistentVolumeClaims[1], persistentVolumeClaims[2]}})
	expectedEmptyResponse, _ := json.Marshal(map[string][]*v1.PersistentVolumeClaim{"persistentVolumeClaims": nil})

	tests := []struct {
		namespace string
		output    json.RawMessage
		err       error
	}{
		{
			ns.Name,
			expectedResponse,
			nil,
		},
		{
			"unknown",
			expectedEmptyResponse,
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListPersistentVolumeClaims"), func(t *testing.T) {
			result, err := ListPersistentVolumeClaims(context.Background(), client, ts.namespace)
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
