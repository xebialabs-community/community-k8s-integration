package namespace

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
)

func TestListNamespaces(t *testing.T) {
	ns1 := "ns1"
	ns2 := "ns2"
	ns3 := "ns3"
	ns4 := "ns4"

	client := fake.NewSimpleClientset()

	client.CoreV1().Namespaces().Create(context.TODO(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: ns1},
	}, metav1.CreateOptions{})

	client.CoreV1().Namespaces().Create(context.TODO(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: ns2},
	}, metav1.CreateOptions{})

	client.CoreV1().Namespaces().Create(context.TODO(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: ns3},
	}, metav1.CreateOptions{})

	client.CoreV1().Namespaces().Create(context.TODO(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: ns4},
	}, metav1.CreateOptions{})

	tests := []struct {
		output json.RawMessage
		err    error
	}{
		{
			json.RawMessage("{\"namespaces\":[\"ns1\",\"ns2\",\"ns3\",\"ns4\"]}"),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListNamespaces"), func(t *testing.T) {
			result, err := ListNamespaces(context.Background(), client)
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

func TestListNamespacesEmptyCluster(t *testing.T) {
	client := fake.NewSimpleClientset()

	tests := []struct {
		output json.RawMessage
		err    error
	}{
		{
			json.RawMessage("{\"namespaces\":\"no namespaces found in cluster\"}"),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListNamespacesEmptyCluster"), func(t *testing.T) {
			result, err := ListNamespaces(context.Background(), client)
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
