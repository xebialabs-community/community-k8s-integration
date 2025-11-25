package pv

import (
	"context"
	"encoding/json"
	"fmt"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestCreatePersistentVolume(t *testing.T) {
	pvName := "pv1"

	client := fake.NewSimpleClientset()
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume '%s' successfully created", pvName)})

	tests := []struct {
		name        string
		labels      map[string]string
		annotations map[string]string
		spec        v1.PersistentVolumeSpec
		output      json.RawMessage
		err         error
	}{
		{
			pvName,
			map[string]string{"label1": "value1"},
			map[string]string{"annotation1": "value1"},
			v1.PersistentVolumeSpec{},
			expectedResponse,
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("CreatePersistentVolume"), func(t *testing.T) {
			result, err := CreatePersistentVolume(context.Background(), client, ts.name, ts.labels, ts.annotations, ts.spec)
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
