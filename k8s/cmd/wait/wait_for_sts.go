package wait

import (
	v12 "k8s.io/api/apps/v1"
)

type StatefulSetWait struct {
	CommandParam
}

func (w *StatefulSetWait) resource() interface{} {
	return &v12.StatefulSet{}
}

func (w *StatefulSetWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *StatefulSetWait) checkForResource(resource interface{}) (bool, int32, error) {
	sts := resource.(*v12.StatefulSet)
	eval := true
	for label, conditionStatus := range w.Conditions {
		err := validateConditions(label, w.availableConditions())
		if err != nil {
			return false, 0, err
		}
		conditionEval, err := extractIntConditionValue(conditionStatus)
		if err != nil {
			switch err.(type) {
			case EmptyValueString:
				conditionEval = sts.Status.Replicas
			default:
				return false, 0, err
			}
		}
		switch label {
		case UpdateReplicas:
			eval = eval && (sts.Status.UpdatedReplicas == conditionEval)
		case ReadyReplicas:
			eval = eval && (sts.Status.ReadyReplicas == conditionEval)
		case AvailableReplicas:
			eval = eval && (sts.Status.AvailableReplicas == conditionEval)
		case CurrentReplicas:
			eval = eval && (sts.Status.CurrentReplicas == conditionEval)
		}
	}
	return eval, sts.Status.ReadyReplicas, nil
}

func (w *StatefulSetWait) availableConditions() []string {
	return []string{UpdateReplicas, ReadyReplicas, AvailableReplicas, CurrentReplicas}
}
