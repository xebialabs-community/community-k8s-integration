package test

import (
	coreV1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
)

var labels = map[string]string{
	"label1": "value1",
	"label2": "valuex",
	"label3": "valuey",
}

var annotations = map[string]string{
	"a1": "value1",
	"a2": "valuex",
	"a3": "valuey",
}

func createDynamicClient() dynamic.Interface {
	return getDynamicClient(Group, Version, Kind, Namespace, Resource, labels, annotations)
}

func createDynamicClientWithWatcher() dynamic.Interface {
	return getDynamicClientWithReactor(Group, Version, Pod, Namespace, ResourceName, &WatchReactor{Watcher: createFakeWatcher()})
}

func createFakeWatcher() watch.Interface {
	fakeWatcher := watch.NewFakeWithChanSize(1, false)
	fakeWatcher.Add(&coreV1.Pod{
		ObjectMeta: v1.ObjectMeta{
			Name:      "guestbook",
			Namespace: "default",
		},
		Status: coreV1.PodStatus{
			Phase: coreV1.PodRunning,
		},
	})
	return fakeWatcher
}
