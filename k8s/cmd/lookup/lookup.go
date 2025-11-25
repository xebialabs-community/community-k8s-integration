package lookup

import (
	"context"
	"github.com/digital-ai/release-integration-sdk-go/task"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"sort"
)

func Namespaces(ctx context.Context, clientset kubernetes.Interface) (*task.Result, error) {
	result, err := clientset.CoreV1().Namespaces().List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement](task.LookupResultElement{Label: "-", Value: ""})
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Secrets(ctx context.Context, clientset kubernetes.Interface, namespace string) (*task.Result, error) {
	result, err := clientset.CoreV1().Secrets(namespace).List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func ConfigMaps(ctx context.Context, clientset kubernetes.Interface, namespace string) (*task.Result, error) {
	result, err := clientset.CoreV1().ConfigMaps(namespace).List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Pods(ctx context.Context, clientset kubernetes.Interface, namespace string) (*task.Result, error) {
	result, err := clientset.CoreV1().Pods(namespace).List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func PodContainers(ctx context.Context, clientset kubernetes.Interface, namespace string, podName string) (*task.Result, error) {
	result, err := clientset.CoreV1().Pods(namespace).Get(ctx, podName, v1.GetOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Spec.Containers {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Kinds(_ context.Context, clientset discovery.DiscoveryInterface) (*task.Result, error) {
	_, apiResources, err := clientset.ServerGroupsAndResources()
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, resourceList := range apiResources {
		for _, item := range resourceList.APIResources {
			lookupResult.Insert(task.LookupResultElement{Label: item.Kind, Value: item.Kind})
		}
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Groups(_ context.Context, clientset discovery.DiscoveryInterface) (*task.Result, error) {
	result, err := clientset.ServerGroups()
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Groups {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Versions(_ context.Context, clientset discovery.DiscoveryInterface) (*task.Result, error) {
	apiGroups, err := clientset.ServerGroups()
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, group := range apiGroups.Groups {
		for _, version := range group.Versions {
			lookupResult.Insert(task.LookupResultElement{Label: version.Version, Value: version.Version})
		}
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func Resources(ctx context.Context, dr dynamic.ResourceInterface) (*task.Result, error) {
	result, err := dr.List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.GetName(), Value: item.GetName()})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func PersistentVolumes(ctx context.Context, clientset kubernetes.Interface) (*task.Result, error) {
	result, err := clientset.CoreV1().PersistentVolumes().List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func PersistentVolumeClaims(ctx context.Context, clientset kubernetes.Interface, namespace string) (*task.Result, error) {
	result, err := clientset.CoreV1().PersistentVolumeClaims(namespace).List(ctx, v1.ListOptions{})
	if err != nil {
		return nil, err
	}

	lookupResult := sets.New[task.LookupResultElement]()
	for _, item := range result.Items {
		lookupResult.Insert(task.LookupResultElement{Label: item.Name, Value: item.Name})
	}
	return task.NewResult().LookupResultElements(task.DefaultResponseResultField, sortByLabel(lookupResult.UnsortedList())), nil
}

func sortByLabel(elements []task.LookupResultElement) []task.LookupResultElement {
	sort.Slice(elements, func(i, j int) bool {
		return elements[i].Label < elements[j].Label
	})
	return elements
}
