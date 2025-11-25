package resource

import (
	"context"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/wait"
	"github.com/digital-ai/community-release-k8s-integration/test"
	appsV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"reflect"
	"testing"
)

func TestCheckReadiness(t *testing.T) {
	tests := []struct {
		resourceName string
		resourceType string
		timeout      int64
		watcher      func() watch.Interface
		output       int32
		err          error
	}{
		{
			resourceName: "guestbook",
			resourceType: "Pod",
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
			output: 1,
			err:    nil,
		},
		{
			resourceName: "guestbook",
			resourceType: wait.Deployment,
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
			output: 3,
			err:    nil,
		},
		{
			resourceName: "pv",
			resourceType: wait.PersistentVolume,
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
			output: 1,
			err:    nil,
		},
		{
			resourceName: "pvc",
			resourceType: wait.PersistentVolumeClaim,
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
			output: 1,
			err:    nil,
		},
		{
			resourceName: "sts",
			resourceType: wait.StatefulSet,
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
			output: 3,
			err:    nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("Check readiness of %s/%s in namespace %s with timeout %d", ts.resourceType, ts.resourceName, "Default", ts.timeout), func(t *testing.T) {
			result, err := CheckResourceReadiness(context.Background(), getClientWithWatcher(ts.watcher()), ts.resourceType, ts.resourceName, ts.timeout)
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

func getClientWithWatcher(watcher watch.Interface) dynamic.ResourceInterface {
	return test.GetDynamicResourceWithReactor(&test.WatchReactor{Watcher: watcher})
}
