package annotation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"reflect"
	"testing"
)

func TestCreateAnnotation(t *testing.T) {
	existingAnnotationName := "annotation1"
	existingAnnotationValue := "value1"
	newAnnotationName := "annotation2"
	newAnnotationValue := "value2"
	annotations := map[string]string{
		existingAnnotationName: existingAnnotationValue,
	}
	dynamicResource := test.GetDynamicResourceWithAnnotations(annotations)
	expectedResponse, _ := json.Marshal(map[string]string{"message": fmt.Sprintf("annotation '%s' successfully created with value '%s'", newAnnotationName, newAnnotationValue)})

	tests := []struct {
		resourceName    string
		annotation      string
		annotationValue string
		output          json.RawMessage
		err             error
	}{
		{
			test.ResourceName,
			newAnnotationName,
			newAnnotationValue,
			expectedResponse,
			nil,
		},
		{
			test.ResourceName,
			existingAnnotationName,
			existingAnnotationValue,
			nil,
			fmt.Errorf("annotation '%s' already exist on resource '%s' with value '%s'", existingAnnotationName, test.ResourceName, existingAnnotationValue),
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
		t.Run(fmt.Sprintf("CreateAnnotation %s with value %s for resource %s in namespace %s", ts.annotation, ts.annotationValue, ts.resourceName, test.Namespace), func(t *testing.T) {
			result, err := CreateAnnotation(context.Background(), dynamicResource, ts.resourceName, ts.annotation, ts.annotationValue)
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
