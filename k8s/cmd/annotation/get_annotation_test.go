package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestGetAnnotation(t *testing.T) {
	unExistingResourceName := "emptyres"
	annotationName := "annotation1"
	annotationValue := "value1"
	unExistingAnnotation := "unExistingAnnotation"
	annotations := map[string]string{
		annotationName: annotationValue,
	}
	dynamicResource := test.GetDynamicResourceWithAnnotations(annotations)
	expectedResponse, _ := json.Marshal(map[string]string{annotationName: annotations[annotationName]})

	tests := []struct {
		resourceName string
		annotation   string
		output       json.RawMessage
		err          error
	}{
		{
			test.ResourceName,
			annotationName,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			unExistingAnnotation,
			nil,
			fmt.Errorf("annotation '%s' doesn't exist on resource '%s'", unExistingAnnotation, test.ResourceName),
		},
		{
			unExistingResourceName,
			annotationName,
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, unExistingResourceName),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("GetAnnotation %s for resource %s in namespace %s", ts.annotation, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := GetAnnotation(context.Background(), dynamicResource, ts.resourceName, ts.annotation)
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
