package wait

import (
	v12 "k8s.io/api/apps/v1"
)

type ReplicaSetWait struct {
	CommandParam
}

func (w *ReplicaSetWait) resource() interface{} {
	return &v12.ReplicaSet{}
}

func (w *ReplicaSetWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *ReplicaSetWait) checkForResource(resource interface{}) (bool, int32, error) {
	rs := resource.(*v12.ReplicaSet)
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
				conditionEval = rs.Status.Replicas
			default:
				return false, 0, err
			}
		}
		switch label {
		case FullyLabeledReplicas:
			eval = eval && (rs.Status.FullyLabeledReplicas == conditionEval)
		case ReadyReplicas:
			eval = eval && (rs.Status.ReadyReplicas == conditionEval)
		case AvailableReplicas:
			eval = eval && (rs.Status.AvailableReplicas == conditionEval)
		}
	}
	return eval, rs.Status.ReadyReplicas, nil
}

func (w *ReplicaSetWait) availableConditions() []string {
	return []string{FullyLabeledReplicas, ReadyReplicas, AvailableReplicas}
}
