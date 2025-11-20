package label

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func UpdateLabel(ctx context.Context, dr dynamic.ResourceInterface, name string, label string, labelValue string) (json.RawMessage, error) {
	data, err := dr.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	labels := data.GetLabels()
	if labels == nil || len(labels[label]) == 0 {
		return nil, fmt.Errorf("label '%s' doesn't exist on resource '%s'", label, name)
	} else {
		labels[label] = labelValue
	}
	data.SetLabels(labels)

	_, err = dr.Update(ctx, data, metav1.UpdateOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("label '%s' successfully updated with value '%s'", label, labelValue)})
}
