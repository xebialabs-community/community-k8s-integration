package label

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestGetLabel(t *testing.T) {
	unexistingResourceName := "emptyres"
	labelName := "label1"
	labelValue := "value1"
	unexistinglabel := "unexistingLabel"
	labels := map[string]string{
		labelName: labelValue,
	}
	dynamicResource := test.GetDynamicResourceWithLabels(labels)
	expectedResponse, _ := json.Marshal(map[string]string{labelName: labels[labelName]})

	tests := []struct {
		resourceName string
		label        string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			labelName,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			unexistinglabel,
			nil,
			fmt.Errorf("label '%s' doesn't exist on resource '%s'", unexistinglabel, test.ResourceName),
		},
		{
			unexistingResourceName,
			labelName,
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, unexistingResourceName),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("GetLabel %s for resource %s in namespace %s", ts.label, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := GetLabel(context.Background(), dynamicResource, ts.resourceName, ts.label)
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
