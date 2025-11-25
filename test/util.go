package test

import (
	"fmt"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/testing"
	clientTest "k8s.io/client-go/testing"
)

const (
	Group          = "group"
	Version        = "v1"
	Kind           = "TheKind"
	Resource       = "thekinds"
	Namespace      = "testns"
	EmptyNamespace = "emptyns"
	ResourceName   = "testres"
	Pod            = "Pod"
)

type WatchReactor struct {
	action  clientTest.Action
	Watcher watch.Interface
	err     error
}

func (w *WatchReactor) Handles(clientTest.Action) bool {
	return true
}
func (w *WatchReactor) React(clientTest.Action) (bool, watch.Interface, error) {
	return true, w.Watcher, w.err
}

func GetDynamicResource(labels map[string]string, annotations map[string]string) dynamic.ResourceInterface {
	client := getDynamicClient(Group, Version, Kind, Namespace, ResourceName, labels, annotations)
	groupVersionResource := schema.GroupVersionResource{Group: Group, Version: Version, Resource: Resource}
	return client.Resource(groupVersionResource).Namespace(Namespace)
}

func NewUnstructured(apiVersion, kind, namespace, name string) *unstructured.Unstructured {
	object := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": apiVersion,
			"kind":       kind,
			"metadata": map[string]interface{}{
				"namespace": namespace,
				"name":      name,
			},
		},
	}
	return object
}

func addLabels(object *unstructured.Unstructured, labels map[string]string) {
	object.SetLabels(labels)
}

func addAnnotations(object *unstructured.Unstructured, annotations map[string]string) {
	object.SetAnnotations(annotations)
}

func getDynamicClient(group string, version, kind string, namespace string, name string, labels map[string]string, annotations map[string]string) dynamic.Interface {
	scheme := runtime.NewScheme()
	apiVersion := fmt.Sprintf("%s/%s", group, version)
	var object = NewUnstructured(apiVersion, kind, namespace, name)
	addLabels(object, labels)
	addAnnotations(object, annotations)
	return fake.NewSimpleDynamicClient(scheme, object)
}

func GetDynamicResourceWithAnnotations(annotations map[string]string) dynamic.ResourceInterface {
	return GetDynamicResource(nil, annotations)
}

func GetDynamicResourceWithLabels(labels map[string]string) dynamic.ResourceInterface {
	return GetDynamicResource(labels, nil)
}

func GetDynamicResourceWithReactor(watchReactor testing.WatchReactor) dynamic.ResourceInterface {
	scheme := runtime.NewScheme()
	apiVersion := fmt.Sprintf("%s/%s", Group, Version)
	groupVersionResource := schema.GroupVersionResource{Group: Group, Version: Version, Resource: Resource}
	var object = NewUnstructured(apiVersion, Kind, Namespace, ResourceName)
	client := fake.NewSimpleDynamicClient(scheme, object)
	client.WatchReactionChain = []clientTest.WatchReactor{watchReactor}
	return client.Resource(groupVersionResource).Namespace(Namespace)
}

func getDynamicClientWithReactor(group string, version, kind string, namespace string, name string, watcher testing.WatchReactor) dynamic.Interface {
	scheme := runtime.NewScheme()
	apiVersion := fmt.Sprintf("%s/%s", group, version)
	var object = NewUnstructured(apiVersion, kind, namespace, name)
	client := fake.NewSimpleDynamicClient(scheme, object)
	client.WatchReactionChain = []clientTest.WatchReactor{watcher}
	return client
}
