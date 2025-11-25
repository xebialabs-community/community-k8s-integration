package wait

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2"
)

type GenericResourceWait struct {
	CommandParam
}

func (w *GenericResourceWait) resource() interface{} {
	return &unstructured.Unstructured{}
}

func (w *GenericResourceWait) parameters() CommandParam {
	return w.CommandParam
}

func (w *GenericResourceWait) check(resource interface{}) (bool, error) {
	unstructuredResource := resource.(*unstructured.Unstructured)
	eval := true

	conditions, found, err := unstructured.NestedSlice(unstructuredResource.Object, "status", "conditions")
	if err != nil || !found || len(conditions) == 0 {
		return false, err
	}

	var mostRecent map[string]interface{}
	for _, condition := range conditions {
		condMap, ok := condition.(map[string]interface{})
		if !ok {
			continue
		}
		if mostRecent == nil || condMap["lastTransitionTime"].(string) > mostRecent["lastTransitionTime"].(string) {
			mostRecent = condMap
		}
	}

	if mostRecent == nil {
		return false, nil
	}

	klog.Infof("Most recent %+v", mostRecent)

	for label, expectedValue := range w.Conditions {
		actualValue, found, err := unstructured.NestedFieldNoCopy(mostRecent, label)
		if err != nil || !found {
			return false, err
		}

		if actualValue != expectedValue {
			eval = false
			break
		}
	}

	return eval, nil
}
func (w *GenericResourceWait) availableConditions() []string {
	return []string{}
}
