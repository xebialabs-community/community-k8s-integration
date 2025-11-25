package lookup

import (
	"context"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"github.com/digital-ai/release-integration-sdk-go/task"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/klog/v2"
	"reflect"
	"strconv"
	"testing"
)

func TestNamespaceLookup(t *testing.T) {
	namespace1 := "ns1"
	namespace2 := "ns2"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace1},
		},
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace2},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: "-", Value: ""},
			{Label: namespace1, Value: namespace1},
			{Label: namespace2, Value: namespace2},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Namespaces"), func(t *testing.T) {
			result, err := Namespaces(context.Background(), client)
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

func TestSecretLookup(t *testing.T) {
	namespace := "ns1"
	secret := "secret1"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		},
		&v1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      secret,
				Namespace: namespace,
			},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: secret, Value: secret},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		namespace string
		output    *task.Result
		err       error
	}{
		{
			namespace,
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Secrets"), func(t *testing.T) {
			result, err := Secrets(context.Background(), client, ts.namespace)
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

func TestConfigMapLookup(t *testing.T) {
	namespace := "ns1"
	cm := "cm1"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		},
		&v1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      cm,
				Namespace: namespace,
			},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: cm, Value: cm},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		namespace string
		output    *task.Result
		err       error
	}{
		{
			namespace,
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ConfigMaps"), func(t *testing.T) {
			result, err := ConfigMaps(context.Background(), client, ts.namespace)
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

func TestPodsLookup(t *testing.T) {
	namespace := "ns1"
	pod := "pod1"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		},
		&v1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pod,
				Namespace: namespace,
			},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: pod, Value: pod},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		namespace string
		output    *task.Result
		err       error
	}{
		{
			namespace,
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Pods"), func(t *testing.T) {
			result, err := Pods(context.Background(), client, ts.namespace)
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

func TestPodContainersLookup(t *testing.T) {
	namespace := "ns1"
	pod := "pod1"
	container1 := "container1"
	container2 := "container2"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		},
		&v1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pod,
				Namespace: namespace,
			},
			Spec: v1.PodSpec{
				Containers: []v1.Container{
					{Name: container1},
					{Name: container2},
				},
			},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: container1, Value: container1},
			{Label: container2, Value: container2},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		namespace string
		pod       string
		output    *task.Result
		err       error
	}{
		{
			namespace,
			pod,
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("PodContainers"), func(t *testing.T) {
			result, err := PodContainers(context.Background(), client, ts.namespace, ts.pod)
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

func TestKindsLookup(t *testing.T) {
	client := fake.NewSimpleClientset()
	fakeDiscovery, _ := client.Discovery().(*fakediscovery.FakeDiscovery)

	apiResources := []*metav1.APIResourceList{
		{
			APIResources: []metav1.APIResource{
				{Name: "pods", Kind: "Pod"},
				{Name: "services", Kind: "Service"},
			},
		},
	}
	fakeDiscovery.Resources = apiResources

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: "Pod", Value: "Pod"},
			{Label: "Service", Value: "Service"},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Kinds"), func(t *testing.T) {
			result, err := Kinds(context.Background(), fakeDiscovery)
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

func TestGroupsLookup(t *testing.T) {
	group1 := "group1"
	version1 := "version1"

	client := fake.NewSimpleClientset()
	fakeDiscovery, _ := client.Discovery().(*fakediscovery.FakeDiscovery)
	apiResources := []*metav1.APIResourceList{
		{GroupVersion: fmt.Sprintf("%s/%s", group1, version1)},
	}
	fakeDiscovery.Resources = apiResources

	groups, err := fakeDiscovery.ServerGroups()
	klog.Infof(strconv.Itoa(len(groups.Groups)), err)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: group1, Value: group1},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Groups"), func(t *testing.T) {
			result, err := Groups(context.Background(), fakeDiscovery)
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

func TestVersionsLookup(t *testing.T) {
	group1 := "group1"
	version1 := "version1"

	client := fake.NewSimpleClientset()
	fakeDiscovery, _ := client.Discovery().(*fakediscovery.FakeDiscovery)
	apiResources := []*metav1.APIResourceList{
		{GroupVersion: fmt.Sprintf("%s/%s", group1, version1)},
	}
	fakeDiscovery.Resources = apiResources

	groups, err := fakeDiscovery.ServerGroups()
	klog.Infof(strconv.Itoa(len(groups.Groups)), err)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: version1, Value: version1},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Versions"), func(t *testing.T) {
			result, err := Versions(context.Background(), fakeDiscovery)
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

func TestResourceLookup(t *testing.T) {
	dynamicResource := test.GetDynamicResource(nil, nil)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: test.ResourceName, Value: test.ResourceName},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Resources"), func(t *testing.T) {
			result, err := Resources(context.Background(), dynamicResource)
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

func TestPersistentVolumeLookup(t *testing.T) {
	pv1 := "pv1"
	pv2 := "pv2"
	client := fake.NewSimpleClientset(
		&v1.PersistentVolume{
			ObjectMeta: metav1.ObjectMeta{Name: pv1},
		},
		&v1.PersistentVolume{
			ObjectMeta: metav1.ObjectMeta{Name: pv2},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: pv1, Value: pv1},
			{Label: pv2, Value: pv2},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		output *task.Result
		err    error
	}{
		{
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("PersistentVolumes"), func(t *testing.T) {
			result, err := PersistentVolumes(context.Background(), client)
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

func TestPersistentVolumeClaimLookup(t *testing.T) {
	namespace := "ns1"
	pvc := "pvc"
	client := fake.NewSimpleClientset(
		&v1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		},
		&v1.PersistentVolumeClaim{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pvc,
				Namespace: namespace,
			},
		},
	)

	GetReturnValue := func() *task.Result {
		lookupResult := []task.LookupResultElement{
			{Label: pvc, Value: pvc},
		}
		return task.NewResult().LookupResultElements(task.DefaultResponseResultField, lookupResult)
	}

	tests := []struct {
		namespace string
		output    *task.Result
		err       error
	}{
		{
			namespace,
			GetReturnValue(),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("PersistentVolumeClaims"), func(t *testing.T) {
			result, err := PersistentVolumeClaims(context.Background(), client, ts.namespace)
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
