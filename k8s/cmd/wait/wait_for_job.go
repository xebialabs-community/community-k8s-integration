package wait

import (
	v1 "k8s.io/api/batch/v1"
)

type JobWait struct {
	CommandParam
}

func (w *JobWait) resource() interface{} {
	return &v1.Job{}
}

func (w *JobWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *JobWait) checkForResource(resource interface{}) (bool, int32, error) {
	job := resource.(*v1.Job)
	eval := true
	for label, conditionStatus := range w.Conditions {
		err := validateConditions(label, w.availableConditions())
		if err != nil {
			return false, 0, err
		}
		conditionEval, err := extractIntConditionValue(conditionStatus)
		if err != nil {
			return false, 0, err
		}
		switch label {
		case Active:
			eval = eval && (job.Status.Active == conditionEval)
		case Succeeded:
			eval = eval && (job.Status.Succeeded == conditionEval)
		case Failed:
			eval = eval && (job.Status.Failed == conditionEval)
		}
	}
	return eval, job.Status.Succeeded, nil
}

func (w *JobWait) availableConditions() []string {
	return []string{Active, Succeeded, Failed}
}
