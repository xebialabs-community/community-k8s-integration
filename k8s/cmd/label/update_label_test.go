package label

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestUpdateLabel(t *testing.T) {
	existingLabelName := "label1"
	existingLabelValue := "value1"
	updatedLabelValue := "value1-updated"
	unexistingLabelName := "label2"
	unexistingLabelValue := "value2"
	labels := map[string]string{
		existingLabelName: existingLabelValue,
	}

	dynamicResource := test.GetDynamicResourceWithLabels(labels)
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("label '%s' successfully updated with value '%s'", existingLabelName, updatedLabelValue)})

	tests := []struct {
		resourceName string
		label        string
		labelValue   string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			existingLabelName,
			updatedLabelValue,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			unexistingLabelName,
			unexistingLabelValue,
			nil,
			fmt.Errorf("label '%s' doesn't exist on resource '%s'", unexistingLabelName, test.ResourceName),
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
		t.Run(fmt.Sprintf("UpdateLabel %s with value %s for resource %s in namespace %s", ts.label, ts.labelValue, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := UpdateLabel(context.Background(), dynamicResource, ts.resourceName, ts.label, ts.labelValue)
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
