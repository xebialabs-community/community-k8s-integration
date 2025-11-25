package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestUpdateAnnotation(t *testing.T) {
	existingAnnotationName := "annotation1"
	existingAnnotationValue := "value1"
	updatedAnnotationValue := "value1-updated"
	unExistingAnnotationName := "annotation2"
	unExistingAnnotationValue := "value2"
	annotations := map[string]string{
		existingAnnotationName: existingAnnotationValue,
	}
	dynamicResource := test.GetDynamicResourceWithAnnotations(annotations)
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("annotation '%s' successfully updated with value '%s'", existingAnnotationName, updatedAnnotationValue)})

	tests := []struct {
		resourceName    string
		annotation      string
		annotationValue string
		output          json.RawMessage
		err             error
	}{
		{
			test.ResourceName,
			existingAnnotationName,
			updatedAnnotationValue,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			unExistingAnnotationName,
			unExistingAnnotationValue,
			nil,
			fmt.Errorf("annotation '%s' doesn't exist on resource '%s'", unExistingAnnotationName, test.ResourceName),
		},
		{
			test.EmptyNamespace,
			existingAnnotationName,
			"",
			nil,
			fmt.Errorf("%s.%s \"%s\" not found", test.Resource, test.Group, test.EmptyNamespace),
		},
	}

	for _, ts := range tests {
		t.Run(fmt.Sprintf("UpdateAnnotation %s with value %s for resource %s in namespace %s", ts.annotation, ts.annotationValue, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := UpdateAnnotation(context.Background(), dynamicResource, ts.resourceName, ts.annotation, ts.annotationValue)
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
