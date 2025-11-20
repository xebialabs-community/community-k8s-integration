package wait

import (
	v12 "k8s.io/api/apps/v1"
)

type DeploymentWait struct {
	CommandParam
}

func (w *DeploymentWait) resource() interface{} {
	return &v12.Deployment{}
}

func (w *DeploymentWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *DeploymentWait) checkForResource(resource interface{}) (bool, int32, error) {
	deployment := resource.(*v12.Deployment)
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
				conditionEval = deployment.Status.Replicas
			default:
				return false, 0, err
			}
		}
		switch label {
		case UpdateReplicas:
			eval = eval && (deployment.Status.UpdatedReplicas == conditionEval)
		case ReadyReplicas:
			eval = eval && (deployment.Status.ReadyReplicas == conditionEval)
		case AvailableReplicas:
			eval = eval && (deployment.Status.AvailableReplicas == conditionEval)
		case UnavailableReplicas:
			eval = eval && (deployment.Status.UnavailableReplicas == conditionEval)
		}
	}
	return eval, deployment.Status.ReadyReplicas, nil
}

func (w *DeploymentWait) availableConditions() []string {
	return []string{UnavailableReplicas, UpdateReplicas, ReadyReplicas, AvailableReplicas}
}
