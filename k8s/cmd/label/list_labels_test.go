package label

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestListLabels(t *testing.T) {
	unexistingResourceName := "emptyres"
	labels := map[string]string{
		"label1": "value1",
		"label2": "value2",
	}
	dynamicResource := test.GetDynamicResourceWithLabels(labels)
	expectedResponse, _ := json.Marshal(labels)

	tests := []struct {
		resourceName string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			expectedResponse,
			nil,
		},
		{
			unexistingResourceName,
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, unexistingResourceName),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListLabels for resource %s in namespace %s", ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := ListLabels(context.Background(), dynamicResource, ts.resourceName)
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
