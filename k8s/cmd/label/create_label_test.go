package label

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestCreateLabel(t *testing.T) {
	existingLabelName := "label1"
	existingLabelValue := "value1"
	newLabelName := "label2"
	newLabelValue := "value2"
	labels := map[string]string{
		existingLabelName: existingLabelValue,
	}

	dynamicResource := test.GetDynamicResourceWithLabels(labels)
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("label '%s' successfully created with value '%s'", newLabelName, newLabelValue)})

	tests := []struct {
		resourceName string
		label        string
		labelValue   string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			newLabelName,
			newLabelValue,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			existingLabelName,
			existingLabelValue,
			nil,
			fmt.Errorf("label '%s' already exist on resource '%s' with value '%s'", existingLabelName, test.ResourceName, existingLabelValue),
		},
		{
			test.EmptyNamespace,
			existingLabelName,
			"",
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, test.EmptyNamespace),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("CreateLabel %s with value %s for resource %s in namespace %s", ts.label, ts.labelValue, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := CreateLabel(context.Background(), dynamicResource, ts.resourceName, ts.label, ts.labelValue)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", string(result), string(ts.output))
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
