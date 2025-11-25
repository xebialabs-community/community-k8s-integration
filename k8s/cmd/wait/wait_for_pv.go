package wait

import (
	coreV1 "k8s.io/api/core/v1"
)

type PersistentVolumeWait struct {
	CommandParam
}

func (w *PersistentVolumeWait) resource() interface{} {
	return &coreV1.PersistentVolume{}
}

func (w *PersistentVolumeWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *PersistentVolumeWait) check(resource interface{}) (bool, error) {
	pv := resource.(*coreV1.PersistentVolume)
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
				conditionEval = true
			default:
				return false, err
			}
		}
		if conditionEval {
			eval = eval && (pv.Status.Phase == coreV1.PersistentVolumePhase(label))
		} else {
			eval = eval && (pv.Status.Phase != coreV1.PersistentVolumePhase(label))
		}
	}
	return eval, nil
}

func (w *PersistentVolumeWait) availableConditions() []string {
	return []string{
		string(coreV1.VolumePending),
		string(coreV1.VolumeAvailable),
		string(coreV1.VolumeBound),
		string(coreV1.VolumeReleased),
		string(coreV1.VolumeFailed),
	}
}
