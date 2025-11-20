package service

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

func TestListServices(t *testing.T) {
	namespace := "testns"
	namespace2 := "testns2"

	namespaces := []*v1.Namespace{
		{ObjectMeta: metav1.ObjectMeta{Name: namespace}},
		{ObjectMeta: metav1.ObjectMeta{Name: namespace2}},
	}

	services := []*v1.Service{
		{ObjectMeta: metav1.ObjectMeta{Name: "service1", Namespace: namespace}},
		{ObjectMeta: metav1.ObjectMeta{Name: "service2", Namespace: namespace}},
		{ObjectMeta: metav1.ObjectMeta{Name: "service3", Namespace: namespace2}},
	}

	client := fake.NewSimpleClientset()

	for _, ns := range namespaces {
		client.CoreV1().Namespaces().Create(context.Background(), ns, metav1.CreateOptions{})
	}

	for _, svc := range services {
		client.CoreV1().Services(svc.Namespace).Create(context.Background(), svc, metav1.CreateOptions{})
	}

	expectedResponse, _ := json.Marshal(map[string][]*v1.Service{"services": {services[0], services[1]}})
	expectedResponseAll, _ := json.Marshal(map[string][]*v1.Service{"services": services})
	expectedEmptyResponse, _ := json.Marshal(map[string][]*v1.Service{"services": nil})

	tests := []struct {
		namespace string
		output    json.RawMessage
		err       error
	}{
		{
			namespace,
			expectedResponse,
			nil,
		},
		{
			"",
			expectedResponseAll,
			nil,
		},
		{
			"none",
			expectedEmptyResponse,
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListServices in namespace %s", ts.namespace), func(t *testing.T) {
			result, err := ListServices(context.Background(), client, ts.namespace)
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
