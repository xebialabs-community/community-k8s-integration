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

func TestCreatePersistentVolumeClaim(t *testing.T) {
	ns := v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "ns1"},
	}
	pvcName := "pvc1"

	client := fake.NewSimpleClientset()
	client.CoreV1().Namespaces().Create(context.Background(), &ns, metav1.CreateOptions{})
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("persistent volume claim '%s' successfully created", pvcName)})

	tests := []struct {
		name        string
		namespace   string
		labels      map[string]string
		annotations map[string]string
		spec        v1.PersistentVolumeClaimSpec
		output      json.RawMessage
		err         error
	}{
		{
			pvcName,
			ns.Name,
			map[string]string{"label1": "value1"},
			map[string]string{"annotation1": "value1"},
			v1.PersistentVolumeClaimSpec{},
			expectedResponse,
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("CreatePersistentVolumeClaim"), func(t *testing.T) {
			result, err := CreatePersistentVolumeClaim(context.Background(), client, ts.name, ts.namespace, ts.labels, ts.annotations, ts.spec)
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
