package resource

import (
	"context"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"gopkg.in/yaml.v3"
	"reflect"
	"testing"
)

func TestFetchResourceAsYaml(t *testing.T) {
	dynamicResource := test.GetDynamicResource(nil, nil)
	result := test.NewUnstructured(fmt.Sprintf("%s/%s", test.Group, test.Version), test.Kind, test.Namespace, test.ResourceName)
	expectedResponse, _ := yaml.Marshal(result.Object)

	tests := []struct {
		resourceName string
		output       string
		err          error
	}{
		{
			test.ResourceName,
			string(expectedResponse),
			nil,
		},
		{
			"unexistingResource",
			"",
			fmt.Errorf("thekinds.group \"unexistingResource\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("FetchResourceAsYaml %s in namespace %s", ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := FetchResourceAsYaml(context.Background(), dynamicResource, ts.resourceName)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: \n[%v]; Expected: \n[%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: \n[%v]; Expected: \n[%v]", string(result), string(ts.output))
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
