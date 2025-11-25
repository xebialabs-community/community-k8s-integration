package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/release-integration-sdk-go/task"
	"github.com/digital-ai/release-integration-sdk-go/test"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"testing"
)

func TestConnectionTest(t *testing.T) {
	client := fake.NewSimpleClientset()

	type Tests struct {
		name               string
		testConnectionFunc func(ctx context.Context, clientset kubernetes.Interface) error
		returnValue        *task.Result
		expectedErr        error
	}

	Success := func() *task.Result {
		resultJson, _ := json.Marshal(map[string]interface{}{"output": "", "success": true})
		result := task.NewResult().Json(task.DefaultResponseResultField, resultJson)
		return result
	}

	Error := func() *task.Result {
		result, _ := json.Marshal(map[string]interface{}{"output": "some error", "success": false})
		return task.NewResult().Json(task.DefaultResponseResultField, result)
	}

	tests := []Tests{
		{
			name: "test connection success",
			testConnectionFunc: func(ctx context.Context, clientset kubernetes.Interface) error {
				return nil
			},
			returnValue: Success(),
			expectedErr: nil,
		},
		{
			name: "test connection fail",
			testConnectionFunc: func(ctx context.Context, clientset kubernetes.Interface) error {
				return fmt.Errorf("some error")
			},
			returnValue: Error(),
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tester := &KubernetesConnectionTester{
				Ctx:       context.Background(),
				Clientset: client,
			}
			TestConnectionRequest = tt.testConnectionFunc
			got, err := test.TestConnection(tester)
			test.AssertRequestResult(t, got, err, tt.returnValue, tt.expectedErr)
		})
	}
}
