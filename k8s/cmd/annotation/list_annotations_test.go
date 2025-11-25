package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestListAnnotations(t *testing.T) {
	unExistingResourceName := "emptyres"
	resourceName := "testres"
	annotations := map[string]string{
		"annotation1": "value1",
		"annotation2": "value2",
	}
	dynamicResource := test.GetDynamicResourceWithAnnotations(annotations)
	expectedResponse, _ := json.Marshal(annotations)

	tests := []struct {
		resourceName string
		output       json.RawMessage
		err          error
	}{
		{
			resourceName,
			expectedResponse,
			nil,
		},
		{
			unExistingResourceName,
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, unExistingResourceName),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("ListAnnotations for resource %s in namespace %s", ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := ListAnnotations(context.Background(), dynamicResource, ts.resourceName)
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
