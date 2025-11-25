package label

import (
	"context"
	"encoding/json"
	"fmt"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
)

func CreateLabel(ctx context.Context, dr dynamic.ResourceInterface, name string, label string, labelValue string) (json.RawMessage, error) {
	data, err := dr.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	labels := data.GetLabels()
	if labels == nil {
		labels = map[string]string{label: labelValue}
	} else if len(labels[label]) > 0 {
		return nil, fmt.Errorf("label '%s' already exist on resource '%s' with value '%s'", label, name, labels[label])
	} else {
		labels[label] = labelValue
	}
	data.SetLabels(labels)

	_, err = dr.Update(ctx, data, metav1.UpdateOptions{})
	if err != nil {
		return nil, err
	}

	return json.Marshal(map[string]string{"message": fmt.Sprintf("label '%s' successfully created with value '%s'", label, labelValue)})
}
