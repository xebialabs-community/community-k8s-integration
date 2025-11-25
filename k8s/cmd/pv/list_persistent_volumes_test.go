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

func TestListPersistentVolumes(t *testing.T) {
	persistentVolumes := []*v1.PersistentVolume{
		{ObjectMeta: metav1.ObjectMeta{Name: "pv1"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pv2"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pv3"}},
	}

	client := fake.NewSimpleClientset()

	for _, pv := range persistentVolumes {
		client.CoreV1().PersistentVolumes().Create(context.Background(), pv, metav1.CreateOptions{})
	}

	expectedResponse, _ := json.Marshal(map[string][]*v1.PersistentVolume{"persistentVolumes": {persistentVolumes[0], persistentVolumes[1], persistentVolumes[2]}})

	tests := []struct {
		output json.RawMessage
		err    error
	}{
		{
			expectedResponse,
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListPersistentVolumes"), func(t *testing.T) {
			result, err := ListPersistentVolumes(context.Background(), client)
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
