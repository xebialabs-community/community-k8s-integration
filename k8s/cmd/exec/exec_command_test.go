package exec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
	"reflect"
	"testing"
	"time"
)

func TestExecCommand(t *testing.T) {
	client := fake.NewSimpleClientset()
	config := &rest.Config{}

	client.CoreV1().Namespaces().Create(context.Background(), &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
	}, metav1.CreateOptions{})

	client.CoreV1().Pods("default").Create(context.Background(), &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "test-pod", Labels: map[string]string{"name": "test"}},
		Status: v1.PodStatus{
			Phase:             v1.PodRunning,
			StartTime:         &metav1.Time{Time: time.Now()},
			ContainerStatuses: []v1.ContainerStatus{{Name: "containerStatus1"}, {Name: "containerStatus2"}},
		},
	}, metav1.CreateOptions{})

	type Tests struct {
		name         string
		namespace    string
		podName      string
		container    string
		command      string
		returnResult bool
		executor     func(client kubernetes.Interface, config *rest.Config, namespace string, podName string, option *v1.PodExecOptions) (remotecommand.Executor, error)
		result       func(ctx context.Context, executor remotecommand.Executor) (string, error)
		returnValue  json.RawMessage
		expectedErr  error
	}

	Success := func() json.RawMessage {
		value, _ := json.Marshal(map[string]string{"result": "12345"})
		return value
	}

	Error := func() error {
		return fmt.Errorf("failed to create executor: error occurred")
	}

	tests := []Tests{
		{
			name:         "command execution success",
			namespace:    "default",
			podName:      "test-pod",
			container:    "test-container",
			command:      "echo 12345",
			returnResult: true,
			executor: func(client kubernetes.Interface, config *rest.Config, namespace string, podName string, option *v1.PodExecOptions) (remotecommand.Executor, error) {
				return UseMockExecutor(&bytes.Buffer{}, &bytes.Buffer{}, &bytes.Buffer{})
			},
			result: func(ctx context.Context, executor remotecommand.Executor) (string, error) {
				return "12345", nil
			},
			returnValue: Success(),
			expectedErr: nil,
		},
		{
			name:         "command execution failed",
			namespace:    "default",
			podName:      "test-pod",
			container:    "test-container",
			command:      "echo 12345",
			returnResult: true,
			executor: func(client kubernetes.Interface, config *rest.Config, namespace string, podName string, option *v1.PodExecOptions) (remotecommand.Executor, error) {
				return nil, fmt.Errorf("error occurred")
			},
			result: func(ctx context.Context, executor remotecommand.Executor) (string, error) {
				return "", nil
			},
			returnValue: nil,
			expectedErr: Error(),
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Executing command %s", tt.command), func(t *testing.T) {
			executor = tt.executor
			output = tt.result
			result, err := ExecuteCommand(context.Background(), client, config, tt.namespace, tt.podName, tt.container, tt.command, tt.returnResult)
			if err != nil {
				if !reflect.DeepEqual(err.Error(), tt.expectedErr.Error()) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", err, tt.expectedErr)
				} else {
					t.Logf("Success!")
				}
			} else {
				if !reflect.DeepEqual(result, tt.returnValue) {
					t.Fatalf("Actual: [%v]; Expected: [%v]", result, tt.returnValue)
				} else {
					t.Logf("Success!")
				}
			}
		})
	}
}

type MockExecutor struct {
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	StreamFunc func(context.Context, remotecommand.StreamOptions) error
}

func (m *MockExecutor) Stream(options remotecommand.StreamOptions) error {
	return nil
}

func (m *MockExecutor) StreamWithContext(ctx context.Context, options remotecommand.StreamOptions) error {
	if m.StreamFunc != nil {
		return m.StreamFunc(ctx, options)
	}

	_, err := io.Copy(m.Stdout, m.Stdin)

	return err
}

func UseMockExecutor(stdin io.Reader, stdout io.Writer, stderr io.Writer) (*MockExecutor, error) {
	return &MockExecutor{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
	}, nil
}
