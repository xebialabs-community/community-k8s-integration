package wait

import (
	"context"
	"errors"
	"fmt"
	"k8s.io/client-go/dynamic"
	"time"
)

type WaitFor interface {
	CommandParamDelegate
	check(resource interface{}) (bool, error)
}

type WaitForResource interface {
	CommandParamDelegate
	checkForResource(resource interface{}) (bool, int32, error)
}

func NewByKind(kind string, param CommandParam) (WaitFor, error) {
	switch kind {
	case Pod:
		return &PodWait{param}, nil
	case PersistentVolume:
		return &PersistentVolumeWait{param}, nil
	case PersistentVolumeClaim:
		return &PersistentVolumeClaimWait{param}, nil
	}
	return nil, errors.New("no such waitFor kind")
}

func NewGenericResource(param CommandParam) (WaitFor, error) {
	return &GenericResourceWait{CommandParam: param}, nil
}

func NewForResourceByKind(kind string, param CommandParam) (WaitForResource, error) {
	switch kind {

	case StatefulSet:
		return &StatefulSetWait{CommandParam: param}, nil
	case Job:
		return &JobWait{CommandParam: param}, nil
	case Deployment:
		return &DeploymentWait{CommandParam: param}, nil
	case ReplicaSet:
		return &ReplicaSetWait{CommandParam: param}, nil
	}
	return nil, errors.New("no such waitForResource kind")
}

func For(ctx context.Context, resourceInterface dynamic.ResourceInterface, delegate WaitFor) (bool, error) {
	watchInterface, err := getWatchInterface(ctx, resourceInterface, delegate)
	if err != nil {
		return false, err
	}
	defer watchInterface.Stop()

	var check bool
	timeout := time.Duration(delegate.parameters().Timeout) * time.Second
	resultChan := watchInterface.ResultChan()
	timeoutChan := time.After(timeout)
	for {
		select {
		case dt, ok := <-resultChan:
			if !ok {
				return false, fmt.Errorf("wait channel closed")
			}
			if dt.Object == nil {
				continue
			}
			resource, err := getResource(dt, delegate)
			if err != nil {
				return false, err
			}
			check, err = delegate.check(resource)
			if err != nil {
				return false, err
			}
			if check {
				return true, err
			}
		case <-timeoutChan:
			return false, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func ForResource(ctx context.Context, resourceInterface dynamic.ResourceInterface, delegate WaitForResource) (bool, int32, error) {
	watchInterface, err := getWatchInterface(ctx, resourceInterface, delegate)
	if err != nil {
		return false, 0, err
	}

	defer watchInterface.Stop()
	var lastResourceCount int32
	var result bool
	timeout := time.Duration(delegate.parameters().Timeout) * time.Second
	resultChan := watchInterface.ResultChan()
	timeoutChan := time.After(timeout)
	for {
		select {
		case dt, ok := <-resultChan:
			if !ok {
				return false, 0, fmt.Errorf("wait channel closed")
			}
			if dt.Object == nil {
				continue
			}
			resource, err := getResource(dt, delegate)
			if err != nil {
				return false, 0, err
			}
			result, lastResourceCount, err = delegate.checkForResource(resource)
			if err != nil {
				return false, 0, err
			}
			if result {
				return true, lastResourceCount, err
			}
		case <-timeoutChan:
			return false, lastResourceCount, nil
		case <-ctx.Done():
			return false, 0, ctx.Err()
		}
	}
}
