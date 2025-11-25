package pod

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sethvargo/go-retry"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
	"time"
)

const (
	allRunning  = "allRunning"
	podStatuses = "podStatuses"
)

const (
	status      = "status"
	instances   = "instances"
	runningTime = "runningTime"
)

func GetPodStatesByLabel(ctx context.Context, client kubernetes.Interface, namespace string, labelSelector string, retries int64, delay int64) (json.RawMessage, error) {
	backOff := retry.NewConstant(time.Duration(delay) * time.Second)

	var execResult bool
	var taskError error
	var result json.RawMessage
	if err := retry.Do(ctx, retry.WithMaxRetries(uint64(retries), backOff), func(ctx context.Context) error {
		resp, err := execute(ctx, client, namespace, labelSelector)
		if resp != nil {
			marshaledResp, marshalErr := json.Marshal(resp)
			if marshalErr != nil {
				execResult = false
				taskError = marshalErr
			} else {
				execResult = true
				result = marshaledResp
			}
		}
		if err != nil {
			klog.Infof("Fetch failed with error:\t%v", err)
			klog.Infoln("Retrying...")

			//RetryableError triggers retry
			return retry.RetryableError(err)
		}

		return nil
	}); err != nil {
		// handle error
		if execResult != true {
			taskError = err
		}
	}

	if taskError != nil {
		return nil, taskError
	}
	return result, nil
}

func execute(ctx context.Context, client kubernetes.Interface, namespace string, labelSelector string) (map[string]interface{}, error) {
	var statusCheckErr error = nil

	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, err
	}

	if len(pods.Items) == 0 {
		if len(labelSelector) > 0 {
			return nil, errors.New(fmt.Sprintf("no pods found for label selector '%s' in namespace '%s' ", labelSelector, namespace))
		} else {
			return nil, errors.New(fmt.Sprintf("no pods found in namespace '%s' ", namespace))
		}
	}

	podStatusMap := make(map[string]interface{})
	for _, pod := range pods.Items {
		podStatus := pod.Status.Phase
		podInstances := len(pod.Status.ContainerStatuses)
		podRunningTime := time.Now().Sub(pod.Status.StartTime.Time).String()

		if podStatus != (v1.PodRunning) {
			statusCheckErr = errors.New("found pod that is not in 'Running' state")
		}

		podStatusMap[pod.Name] = map[string]interface{}{
			status:      podStatus,
			instances:   podInstances,
			runningTime: podRunningTime,
		}
	}

	allPodsRunning := true
	if statusCheckErr != nil {
		allPodsRunning = false
	}

	resultMap := map[string]interface{}{
		allRunning:  allPodsRunning,
		podStatuses: podStatusMap,
	}

	return resultMap, statusCheckErr
}
