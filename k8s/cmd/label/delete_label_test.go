package label

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestDeleteLabel(t *testing.T) {
	existingLabelName := "label1"
	existingLabelValue := "value1"
	unexistingLabelName := "label2"
	labels := map[string]string{
		existingLabelName: existingLabelValue,
	}
	dynamicResource := test.GetDynamicResourceWithLabels(labels)
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("label '%s' successfully deleted", existingLabelName)})

	tests := []struct {
		resourceName string
		label        string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			existingLabelName,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			unexistingLabelName,
			nil,
			fmt.Errorf("label '%s' doesn't exist on resource '%s'", unexistingLabelName, test.ResourceName),
		},
		{
			test.EmptyNamespace,
			existingLabelName,
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, test.EmptyNamespace),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("DeleteLabel %s for resource %s in namespace %s", ts.label, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := DeleteLabel(context.Background(), dynamicResource, ts.resourceName, ts.label)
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
