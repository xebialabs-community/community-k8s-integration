package wait

import (
	coreV1 "k8s.io/api/core/v1"
)

type PersistentVolumeClaimWait struct {
	CommandParam
}

func (w *PersistentVolumeClaimWait) resource() interface{} {
	return &coreV1.PersistentVolumeClaim{}
}

func (w *PersistentVolumeClaimWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *PersistentVolumeClaimWait) check(resource interface{}) (bool, error) {
	pvc := resource.(*coreV1.PersistentVolumeClaim)
	var eval = true
	for label, conditionStatus := range w.Conditions {
		err := validateConditions(label, w.availableConditions())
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
			eval = eval && (pvc.Status.Phase == coreV1.PersistentVolumeClaimPhase(label))
		} else {
			eval = eval && (pvc.Status.Phase != coreV1.PersistentVolumeClaimPhase(label))
		}
	}
	return eval, nil
}

func (w *PersistentVolumeClaimWait) availableConditions() []string {
	return []string{
		string(coreV1.ClaimPending),
		string(coreV1.ClaimBound),
		string(coreV1.ClaimLost),
	}
}
