package test

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"
	"time"
)

func LoadServices() []runtime.Object {
	var services []corev1.Service
	byteValue, _ := ioutil.ReadFile("fixtures/services.json")
	json.Unmarshal(byteValue, &services)

	serviceRefs := make([]runtime.Object, len(services))
	for i, service := range services {
		serviceRefs[i] = service.DeepCopyObject()
	}
	return serviceRefs
}

func LoadPods() []runtime.Object {
	return []runtime.Object{
		&corev1.Pod{
			ObjectMeta: v1.ObjectMeta{
				Name:      "pod1",
				Namespace: "default",
				Labels:    map[string]string{"app": "nginx"},
			},
			Status: corev1.PodStatus{
				Phase:             corev1.PodRunning,
				StartTime:         &v1.Time{Time: time.Now()},
				ContainerStatuses: []corev1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
			},
			Spec: corev1.PodSpec{
				Containers: []corev1.Container{
					{Name: "pod1container1"},
					{Name: "pod1container2"},
				},
			},
		},
		&corev1.Pod{
			ObjectMeta: v1.ObjectMeta{
				Name:      "pod2",
				Namespace: "default",
				Labels:    map[string]string{"app": "nginx"},
			},
			Status: corev1.PodStatus{
				Phase:             corev1.PodRunning,
				StartTime:         &v1.Time{Time: time.Now()},
				ContainerStatuses: []corev1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
			},
			Spec: corev1.PodSpec{
				Containers: []corev1.Container{
					{Name: "pod1container1"},
					{Name: "pod1container2"},
				},
			},
		},
	}
}

func LoadNamespaces() []runtime.Object {
	return []runtime.Object{
		&corev1.Namespace{ObjectMeta: v1.ObjectMeta{
			Name: "the-namespace",
		}},
		&corev1.Namespace{ObjectMeta: v1.ObjectMeta{
			Name: "default",
		}},
	}
}

func LoadConfigMap() []runtime.Object {
	return []runtime.Object{
		&corev1.ConfigMap{
			TypeMeta: v1.TypeMeta{
				Kind:       "ConfigMap",
				APIVersion: "v1",
			},
			ObjectMeta: v1.ObjectMeta{
				Name:      "the-config-map",
				Namespace: "default",
			},
			Data: map[string]string{
				"the-field": "value-of-field",
			},
		},
	}
}

func LoadSecret() []runtime.Object {
	return []runtime.Object{
		&corev1.Secret{
			ObjectMeta: v1.ObjectMeta{
				Name:        "initial-secret",
				Namespace:   "default",
				Annotations: map[string]string{},
			},
			Data: map[string][]byte{
				"password": []byte("cGFzc3dvcmQ="),
			},
		},
	}
}

func LoadPersistentVolume() []runtime.Object {
	resourceList := map[corev1.ResourceName]resource.Quantity{
		corev1.ResourceStorage: {Format: "1Gi"},
	}
	volumeMode := corev1.PersistentVolumeMode("filesystem")
	accessModes := []corev1.PersistentVolumeAccessMode{
		corev1.PersistentVolumeAccessMode("ReadWriteMany"),
		corev1.PersistentVolumeAccessMode("ReadWriteOne"),
	}
	return []runtime.Object{
		&corev1.PersistentVolume{
			ObjectMeta: v1.ObjectMeta{
				Name: "the-persistent-volume",
			},
			Spec: corev1.PersistentVolumeSpec{
				Capacity: resourceList,
				PersistentVolumeSource: corev1.PersistentVolumeSource{
					HostPath: &corev1.HostPathVolumeSource{
						Path: "/tmp/pv",
					},
				},
				AccessModes:      accessModes,
				StorageClassName: "the-storage-class",
				VolumeMode:       &volumeMode,
			},
		},
	}
}

func LoadPersistentVolumeClaim() []runtime.Object {
	requests := map[corev1.ResourceName]resource.Quantity{
		corev1.ResourceStorage: {Format: "1Gi"},
	}
	accessModes := []corev1.PersistentVolumeAccessMode{
		corev1.PersistentVolumeAccessMode("ReadWriteMany"),
		corev1.PersistentVolumeAccessMode("ReadWriteOne"),
	}
	return []runtime.Object{
		&corev1.PersistentVolumeClaim{
			ObjectMeta: v1.ObjectMeta{
				Name:      "the-persistent-volume-claim",
				Namespace: "default",
			},
			Spec: corev1.PersistentVolumeClaimSpec{
				AccessModes: accessModes,
				Resources: corev1.VolumeResourceRequirements{
					Requests: requests,
				},
				VolumeName: "the-persistent-volume",
			},
		},
	}
}

func LoadApiResource() []*v1.APIResourceList {
	return []*v1.APIResourceList{
		{
			GroupVersion: fmt.Sprintf("%s/%s", "the-group", "the-version"),
			APIResources: []v1.APIResource{
				{Name: "pods", Kind: "Pod"},
				{Name: "secrets", Kind: "Secret"},
			},
		},
	}
}

func createClientset() *fake.Clientset {
	var objects []runtime.Object
	objects = append(LoadServices(), LoadNamespaces()...)
	objects = append(objects, LoadConfigMap()...)
	objects = append(objects, LoadSecret()...)
	objects = append(objects, LoadPods()...)
	objects = append(objects, LoadPersistentVolume()...)
	objects = append(objects, LoadPersistentVolumeClaim()...)
	return fake.NewSimpleClientset(
		objects...,
	)
}

func createDiscoveryClientset(clientset *fake.Clientset) *fakediscovery.FakeDiscovery {
	fakeDiscovery, _ := clientset.Discovery().(*fakediscovery.FakeDiscovery)
	fakeDiscovery.Resources = LoadApiResource()
	return fakeDiscovery
}
