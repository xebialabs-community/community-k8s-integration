package resource

import (
	"context"
	"encoding/json"
	"github.com/digital-ai/community-release-k8s-integration/test"
	"testing"
)

func TestDeleteResource(t *testing.T) {
	dynamicResource := test.GetDynamicResource(nil, nil)

	tests := []struct {
		name      string
		kind      string
		namespace string
		output    json.RawMessage
		err       error
	}{
		{
			name:      test.ResourceName,
			kind:      test.Kind,
			namespace: test.Namespace,
			output:    json.RawMessage(`{"message":"resource 'testres' successfully deleted"}`),
			err:       nil,
		},
	}

	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			result, err := DeleteResource(context.Background(), dynamicResource, ts.name)
			if err != nil {
				if err.Error() != ts.err.Error() {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, ts.err)
				} else {
					t.Logf("Success!")
				}
			} else {
				if string(result) != string(ts.output) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", string(result), string(ts.output))
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}
