package resource

import (
	"context"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"gopkg.in/yaml.v3"
	"reflect"
	"testing"
)

const newVersion = "v2"

func TestPatchResource(t *testing.T) {
	dynamicResource := test.GetDynamicResource(nil, nil)
	result := test.NewUnstructured(fmt.Sprintf("%s/%s", test.Group, newVersion), test.Kind, test.Namespace, test.ResourceName)
	expectedResponse, _ := yaml.Marshal(result.Object)

	tests := []struct {
		resourceName string
		yaml         []byte
		output       string
		err          error
	}{
		{
			test.ResourceName,
			[]byte(fmt.Sprintf("apiVersion: %s/%s\n", test.Group, newVersion)),
			string(expectedResponse),
			nil,
		},
		{
			"unexistingResource",
			[]byte(""),
			"",
			fmt.Errorf("thekinds.group \"unexistingResource\" not found"),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("PatchResource %s in namespace %s", ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := PatchYaml(context.Background(), dynamicResource, ts.resourceName, ts.yaml)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), ts.err.Error()) {
					t.Fatalf("Actual: \n[%v]; Expected: \n[%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, ts.output) {
					t.Fatalf("Actual: \n[%v]; Expected: \n[%v]", result, ts.output)
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
