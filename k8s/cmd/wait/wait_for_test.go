package wait

import (
	"context"
	"errors"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	appsV1 "k8s.io/api/apps/v1"
	v12 "k8s.io/api/batch/v1"
	coreV1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"reflect"
	"testing"
)

func TestNewByKind(t *testing.T) {
	param := CommandParam{}
	tests := []struct {
		kind   string
		output WaitFor
		err    error
	}{
		{
			kind:   Pod,
			output: &PodWait{param},
			err:    nil,
		},
		{
			kind:   PersistentVolume,
			output: &PersistentVolumeWait{param},
			err:    nil,
		},
		{
			kind:   PersistentVolumeClaim,
			output: &PersistentVolumeClaimWait{param},
			err:    nil,
		},
		{
			kind:   StatefulSet,
			output: nil,
			err:    errors.New("no such waitFor kind"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Create waitFor delegate of %s", ts.kind), func(t *testing.T) {
			result, err := NewByKind(ts.kind, param)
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

func TestNewForResourceByKind(t *testing.T) {
	param := CommandParam{}
	tests := []struct {
		kind   string
		output WaitForResource
		err    error
	}{
		{
			kind:   Job,
			output: &JobWait{param},
			err:    nil,
		},
		{
			kind:   Deployment,
			output: &DeploymentWait{param},
			err:    nil,
		},
		{
			kind:   ReplicaSet,
			output: &ReplicaSetWait{param},
			err:    nil,
		},
		{
			kind:   StatefulSet,
			output: &StatefulSetWait{param},
			err:    nil,
		},
		{
			kind:   PersistentVolumeClaim,
			output: nil,
			err:    errors.New("no such waitForResource kind"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Create waitForResource delegate of %s", ts.kind), func(t *testing.T) {
			result, err := NewForResourceByKind(ts.kind, param)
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

func TestWaitFor(t *testing.T) {
	labelsMap := map[string]string{"app": "this-app"}
	tests := []struct {
		testName     string
		resourceName string
		resourceType string
		timeout      int64
		conditions   map[string]string
		labels       map[string]string
		watcher      func() watch.Interface
		output       bool
		err          error
	}{
		{
			testName:     "Wait for pod running",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      5,
			watcher: func() watch.Interface {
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
			},
			conditions: map[string]string{"Running": "t"},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for pod running with default condition",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      5,
			watcher: func() watch.Interface {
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
			},
			conditions: map[string]string{"Running": ""},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for pod not running",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.Pod{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: coreV1.PodStatus{
						Phase: coreV1.PodPending,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Running": "f"},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for pod by labels",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      5,
			labels:       labelsMap,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.Pod{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
						Labels:    labelsMap,
					},
					Status: coreV1.PodStatus{
						Phase: coreV1.PodRunning,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Running": "t"},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for pod wrong condition",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.Pod{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: coreV1.PodStatus{
						Phase: coreV1.PodPending,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"something": "f"},
			output:     false,
			err:        errors.New("no 'something' condition available in [Pending Running Failed Succeeded] for used type"),
		},
		{
			testName:     "Wait for pod with timeout error",
			resourceName: "guestbook",
			resourceType: Pod,
			timeout:      1,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.Pod{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: coreV1.PodStatus{
						Phase: coreV1.PodPending,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Running": "t"},
			output:     false,
			err:        nil,
		},
		{
			testName:     "Wait for PersistentVolume bound",
			resourceName: "pv",
			resourceType: PersistentVolume,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.PersistentVolume{
					ObjectMeta: v1.ObjectMeta{
						Name:      "pv",
						Namespace: "default",
					},
					Status: coreV1.PersistentVolumeStatus{
						Phase: coreV1.VolumeBound,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Bound": "true"},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for PersistentVolume bound - default value",
			resourceName: "pv",
			resourceType: PersistentVolume,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.PersistentVolume{
					ObjectMeta: v1.ObjectMeta{
						Name:      "pv",
						Namespace: "default",
					},
					Status: coreV1.PersistentVolumeStatus{
						Phase: coreV1.VolumeBound,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Bound": ""},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for PersistentVolumeClaim bound",
			resourceName: "pvc",
			resourceType: PersistentVolumeClaim,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.PersistentVolumeClaim{
					ObjectMeta: v1.ObjectMeta{
						Name:      "pvc",
						Namespace: "default",
					},
					Status: coreV1.PersistentVolumeClaimStatus{
						Phase: coreV1.ClaimBound,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Bound": "true"},
			output:     true,
			err:        nil,
		},
		{
			testName:     "Wait for PersistentVolumeClaim bound - default value",
			resourceName: "pvc",
			resourceType: PersistentVolumeClaim,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&coreV1.PersistentVolumeClaim{
					ObjectMeta: v1.ObjectMeta{
						Name:      "pvc",
						Namespace: "default",
					},
					Status: coreV1.PersistentVolumeClaimStatus{
						Phase: coreV1.ClaimBound,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Bound": ""},
			output:     true,
			err:        nil,
		},
	}

	for _, ts := range tests {
		t.Run(ts.testName, func(t *testing.T) {
			delegate, err := NewByKind(ts.resourceType, CommandParam{ResourceName: ts.resourceName, Labels: ts.labels, Conditions: ts.conditions, Timeout: ts.timeout})
			if err != nil {
				t.Fatalf("Couldn't initialize type: [%v]", err)
			}
			result, err := For(context.Background(), getClientWithWatcher(ts.watcher()), delegate)
			if err != nil {
				t.Logf("Caught error [%v]", err)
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

func TestWaitForResource(t *testing.T) {
	labelsMap := map[string]string{"app": "this-app"}
	tests := []struct {
		testName     string
		resourceName string
		resourceType string
		timeout      int64
		conditions   map[string]string
		labels       map[string]string
		watcher      func() watch.Interface
		result       bool
		output       int32
		err          error
	}{
		{
			testName:     "Wait for deployment replicas by exact match",
			resourceName: "guestbook",
			resourceType: Deployment,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.Deployment{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: appsV1.DeploymentStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": "3"},
			result:     true,
			output:     3,
			err:        nil,
		},
		{
			testName:     "Wait for deployment replicas with defaulting to Replicas",
			resourceName: "guestbook",
			resourceType: Deployment,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.Deployment{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: appsV1.DeploymentStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": ""},
			result:     true,
			output:     3,
			err:        nil,
		},

		{
			testName:     "Wait for deployment replicas with defaulting to Replicas",
			resourceName: "guestbook",
			resourceType: Deployment,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.Deployment{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
						Labels:    labelsMap,
					},
					Status: appsV1.DeploymentStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": ""},
			result:     true,
			labels:     labelsMap,
			output:     3,
			err:        nil,
		},
		{
			testName:     "Wait for deployment replicas with timeout",
			resourceName: "guestbook",
			resourceType: Deployment,
			timeout:      1,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.Deployment{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: appsV1.DeploymentStatus{
						Replicas:      3,
						ReadyReplicas: 2,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": ""},
			result:     false,
			output:     2,
			err:        nil,
		},
		{
			testName:     "Wait for deployment replicas with wrong condition",
			resourceName: "guestbook",
			resourceType: Deployment,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.Deployment{
					ObjectMeta: v1.ObjectMeta{
						Name:      "guestbook",
						Namespace: "default",
					},
					Status: appsV1.DeploymentStatus{
						Replicas:      3,
						ReadyReplicas: 2,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"AnyReadyReplicas": ""},
			result:     false,
			output:     0,
			err:        fmt.Errorf("no 'AnyReadyReplicas' condition available in [UnavailableReplicas UpdatedReplicas ReadyReplicas AvailableReplicas] for used type"),
		},
		{
			testName:     "Wait for statefulset",
			resourceName: "sts",
			resourceType: StatefulSet,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.StatefulSet{
					ObjectMeta: v1.ObjectMeta{
						Name:      "sts",
						Namespace: "default",
					},
					Status: appsV1.StatefulSetStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": ""},
			result:     true,
			output:     3,
			err:        nil,
		},
		{
			testName:     "Wait for job",
			resourceName: "job",
			resourceType: Job,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&v12.Job{
					ObjectMeta: v1.ObjectMeta{
						Name:      "job",
						Namespace: "default",
					},
					Status: v12.JobStatus{
						Active:    0,
						Succeeded: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"Succeeded": "3"},
			result:     true,
			output:     3,
			err:        nil,
		},
		{
			testName:     "Wait for ReplicaSet",
			resourceName: "replica-set",
			resourceType: StatefulSet,
			timeout:      5,
			watcher: func() watch.Interface {
				fakeWatcher := watch.NewFakeWithChanSize(1, false)
				fakeWatcher.Add(&appsV1.ReplicaSet{
					ObjectMeta: v1.ObjectMeta{
						Name:      "replica-set",
						Namespace: "default",
					},
					Status: appsV1.ReplicaSetStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				})
				return fakeWatcher
			},
			conditions: map[string]string{"ReadyReplicas": ""},
			result:     true,
			output:     3,
			err:        nil,
		},
	}

	for _, ts := range tests {
		t.Run(ts.testName, func(t *testing.T) {
			delegate, err := NewForResourceByKind(ts.resourceType, CommandParam{ResourceName: ts.resourceName, Labels: ts.labels, Conditions: ts.conditions, Timeout: ts.timeout})
			if err != nil {
				t.Fatalf("Couldn't initialize type: [%v]", err)
			}
			result, count, err := ForResource(context.Background(), getClientWithWatcher(ts.watcher()), delegate)
			if err != nil {
				t.Logf("Caught error [%v]", err)
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.result) || !reflect.DeepEqual(count, ts.output) {
					t.Fatalf("Actual result [%v], output [%v]; Expected result: [%v], output [%v]", result, count, ts.result, ts.output)
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}

func TestGenericResourceWait_Check(t *testing.T) {
	tests := []struct {
		name       string
		resource   map[string]interface{}
		conditions map[string]string
		expected   bool
		err        error
	}{
		{
			name: "Valid condition match",
			resource: map[string]interface{}{
				"status": map[string]interface{}{
					"conditions": []interface{}{
						map[string]interface{}{
							"type":               "Ready",
							"status":             "True",
							"lastTransitionTime": "2023-10-01T12:00:00Z",
						},
					},
				},
			},
			conditions: map[string]string{"type": "Ready", "status": "True"},
			expected:   true,
			err:        nil,
		},
		{
			name: "Condition mismatch",
			resource: map[string]interface{}{
				"status": map[string]interface{}{
					"conditions": []interface{}{
						map[string]interface{}{
							"type":               "Ready",
							"status":             "False",
							"lastTransitionTime": "2023-10-01T12:00:00Z",
						},
					},
				},
			},
			conditions: map[string]string{"type": "Ready", "status": "True"},
			expected:   false,
			err:        nil,
		},
		{
			name: "No conditions found",
			resource: map[string]interface{}{
				"status": map[string]interface{}{},
			},
			conditions: map[string]string{"type": "Ready", "status": "True"},
			expected:   false,
			err:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := &unstructured.Unstructured{Object: tt.resource}
			wait := &GenericResourceWait{
				CommandParam: CommandParam{
					Conditions: tt.conditions,
				},
			}

			result, err := wait.check(resource)
			if result != tt.expected || (err != nil && tt.err == nil) || (err == nil && tt.err != nil) {
				t.Errorf("check() = %v, expected %v, err = %v", result, tt.expected, err)
			}
		})
	}
}

func getClientWithWatcher(watcher watch.Interface) dynamic.ResourceInterface {
	return test.GetDynamicResourceWithReactor(&test.WatchReactor{Watcher: watcher})
}
