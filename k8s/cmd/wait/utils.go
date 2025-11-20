package wait

import (
	"context"
	"errors"
	"fmt"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"strconv"
)

const (
	Pod                   = "Pod"
	Job                   = "Job"
	Deployment            = "Deployment"
	PersistentVolume      = "PersistentVolume"
	PersistentVolumeClaim = "PersistentVolumeClaim"
	StatefulSet           = "StatefulSet"
	ReplicaSet            = "ReplicaSet"
)

const (
	UpdateReplicas       = "UpdatedReplicas"
	ReadyReplicas        = "ReadyReplicas"
	AvailableReplicas    = "AvailableReplicas"
	UnavailableReplicas  = "UnavailableReplicas"
	CurrentReplicas      = "CurrentReplicas"
	FullyLabeledReplicas = "FullyLabeledReplicas"

	Active    = "Active"
	Succeeded = "Succeeded"
	Failed    = "Failed"
)

type CommandParamDelegate interface {
	resource() interface{}
	parameters() CommandParam
	availableConditions() []string
}

type CommandParam struct {
	ResourceName string
	Labels       map[string]string
	Conditions   map[string]string
	Timeout      int64
}

func getResource(dt watch.Event, delegate CommandParamDelegate) (interface{}, error) {
	unstructuredObj, _ := runtime.DefaultUnstructuredConverter.ToUnstructured(dt.Object)
	resource := delegate.resource()
	err := runtime.DefaultUnstructuredConverter.FromUnstructured(unstructuredObj, resource)
	if err != nil {
		return nil, err
	}
	return resource, nil
}

func listOptions(delegate CommandParamDelegate) (*v1.ListOptions, error) {
	opts := v1.ListOptions{}
	err := validate(delegate.parameters().ResourceName, delegate.parameters().Labels)
	if err != nil {
		return nil, err
	}

	if len(delegate.parameters().ResourceName) != 0 {
		opts.FieldSelector = fields.OneTermEqualSelector("metadata.name", delegate.parameters().ResourceName).String()
	}

	if delegate.parameters().Labels != nil {
		opts.LabelSelector = labels.Set(delegate.parameters().Labels).String()
	}
	return &opts, nil
}

func getWatchInterface(ctx context.Context, resourceInterface dynamic.ResourceInterface, delegate CommandParamDelegate) (watch.Interface, error) {
	options, err := listOptions(delegate)
	if err != nil {
		return nil, err
	}
	watchInterface, err := resourceInterface.Watch(ctx, *options)
	if err != nil {
		return nil, err
	}
	return watchInterface, nil
}

func validate(resourceName string, labels map[string]string) error {
	if len(resourceName) == 0 && (labels == nil || len(labels) == 0) {
		return errors.New("at least one of, resourceName or labels should not be empty")
	}
	return nil
}

func validateConditions(condition string, availableConditions []string) error {
	for _, availableCondition := range availableConditions {
		if availableCondition == condition {
			return nil
		}
	}
	return fmt.Errorf("no '%s' condition available in %v for used type", condition, availableConditions)
}

func extractBoolConditionValue(conditionStatus string) (bool, error) {
	if len(conditionStatus) != 0 {
		conditionEval, err := strconv.ParseBool(conditionStatus)
		if err != nil {
			return false, err
		}
		return conditionEval, nil
	} else {
		return true, EmptyValueString{}
	}
}

func extractIntConditionValue(conditionStatus string) (int32, error) {
	if len(conditionStatus) != 0 {
		conditionEval, err := strconv.ParseInt(conditionStatus, 10, 32)
		if err != nil {
			return 0, err
		}
		return int32(conditionEval), nil
	} else {
		return 0, EmptyValueString{}
	}
}

type EmptyValueString struct{}

func (e EmptyValueString) Error() string {
	return "value was empty, cannot have empty value for this condition, no default behaviour was in place"
}
