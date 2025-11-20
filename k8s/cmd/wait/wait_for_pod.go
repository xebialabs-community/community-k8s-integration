package wait

import (
	coreV1 "k8s.io/api/core/v1"
)

type PodWait struct {
	CommandParam
}

func (pw *PodWait) resource() interface{} {
	return &coreV1.Pod{}
}

func (pw *PodWait) parameters() CommandParam {
	return pw.CommandParam
}

func (pw *PodWait) check(resource interface{}) (bool, error) {
	pod := resource.(*coreV1.Pod)
	var eval = true
	for label, conditionStatus := range pw.Conditions {
		err := validateConditions(label, pw.availableConditions())
		if err != nil {
			return false, err
		}
		conditionEval, err := extractBoolConditionValue(conditionStatus)
		if err != nil {
			switch err := err.(type) {
			case EmptyValueString:
				// default behaviour is true
				conditionEval = true
			default:
				return false, err
			}
		}
		if conditionEval {
			eval = eval && (pod.Status.Phase == coreV1.PodPhase(label))
		} else {
			eval = eval && (pod.Status.Phase != coreV1.PodPhase(label))
		}
	}
	return eval, nil
}

func (pw *PodWait) availableConditions() []string {
	return []string{string(coreV1.PodPending), string(coreV1.PodRunning), string(coreV1.PodFailed), string(coreV1.PodSucceeded)}
}
