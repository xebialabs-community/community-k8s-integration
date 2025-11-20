package pod

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"reflect"
	"testing"
	"time"
)

func TestGetPodStatesByLabel(t *testing.T) {
	emptyNs := "emptyNs"
	allRunningNs := "allRunningNs"
	notAllRunningNs := "notAllRunningNs"
	labelName := "name"
	labelValue := "test"
	labelSelector := fmt.Sprintf("%s=%s", labelName, labelValue)
	pod1 := "pod1"
	pod2 := "pod2"
	pod3 := "pod3"
	startTime := &metav1.Time{Time: time.Now()}
	podRunningTime := time.Now().Sub(startTime.Time).String()

	client := fake.NewSimpleClientset()

	client.CoreV1().Namespaces().Create(context.Background(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: emptyNs},
	}, metav1.CreateOptions{})
	client.CoreV1().Namespaces().Create(context.Background(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: allRunningNs},
	}, metav1.CreateOptions{})
	client.CoreV1().Namespaces().Create(context.Background(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: notAllRunningNs},
	}, metav1.CreateOptions{})
	client.CoreV1().Pods(notAllRunningNs).Create(context.Background(), &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: pod1, Labels: map[string]string{labelName: labelValue}},
		Status: v1.PodStatus{
			Phase:             v1.PodRunning,
			StartTime:         startTime,
			ContainerStatuses: []v1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
		},
	}, metav1.CreateOptions{})
	client.CoreV1().Pods(notAllRunningNs).Create(context.Background(), &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: pod2, Labels: map[string]string{labelName: labelValue}},
		Status: v1.PodStatus{
			Phase:             v1.PodPending,
			StartTime:         startTime,
			ContainerStatuses: []v1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
		},
	}, metav1.CreateOptions{})
	client.CoreV1().Pods(allRunningNs).Create(context.Background(), &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: pod3, Labels: map[string]string{labelName: labelValue}},
		Status: v1.PodStatus{
			Phase:             v1.PodRunning,
			StartTime:         startTime,
			ContainerStatuses: []v1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
		},
	}, metav1.CreateOptions{})

	tests := []struct {
		namespace     string
		labelSelector string
		delay         int64
		retry         int64
		output        json.RawMessage
		err           error
	}{
		{
			emptyNs,
			"",
			1,
			1,
			nil,
			fmt.Errorf("no pods found in namespace '%s' ", emptyNs),
		},
		{
			emptyNs,
			labelSelector,
			1,
			1,
			nil,
			fmt.Errorf("no pods found for label selector '%s' in namespace '%s' ", labelSelector, emptyNs),
		},
		{
			allRunningNs,
			labelSelector,
			1,
			1,
			json.RawMessage(fmt.Sprintf("{\"allRunning\":true,\"podStatuses\":{\"pod3\":{\"instances\":2,\"runningTime\":\"%s\",\"status\":\"Running\"}}}", podRunningTime)),
			nil,
		},
		{
			notAllRunningNs,
			labelSelector,
			1,
			1,
			json.RawMessage(fmt.Sprintf("{\"allRunning\":false,\"podStatuses\":{\"pod1\":{\"instances\":2,\"runningTime\":\"%s\",\"status\":\"Running\"},\"pod2\":{\"instances\":2,\"runningTime\":\"%s\",\"status\":\"Pending\"}}}", podRunningTime, podRunningTime)),
			nil,
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("CheckPodStates for labelSelector %s in namespace %s", ts.labelSelector, ts.namespace), func(t *testing.T) {
			result, err := GetPodStatesByLabel(context.Background(), client, ts.namespace, ts.labelSelector, 1, 1)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				result = replaceResultRuntimeRunningTime(result, podRunningTime)
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", string(result), string(ts.output))
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}

func replaceResultRuntimeRunningTime(result json.RawMessage, podRunningTime string) json.RawMessage {
	var resultMap map[string]interface{}

	err := json.Unmarshal(result, &resultMap)
	if err != nil {
		return nil
	}

	for _, v := range resultMap[podStatuses].(map[string]interface{}) {
		v.(map[string]interface{})[runningTime] = podRunningTime
	}

	result, err = json.Marshal(resultMap)
	if err != nil {
		return nil
	}

	return result
}
