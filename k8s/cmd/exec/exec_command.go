package exec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/digital-ai/release-integration-sdk-go/task"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
	"k8s.io/klog/v2"
	"strings"
	"unicode"
)

func ExecuteCommand(ctx context.Context, client kubernetes.Interface, config *rest.Config, namespace string, podName string, container string, command string, returnResult bool) (json.RawMessage, error) {

	pod, err := client.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod %s in namespace %s: %v", pod.Name, namespace, err)
	}

	klog.Infof("Executing command: %s", command)

	cmd := strings.Fields(command)

	option := &v1.PodExecOptions{
		Container: container,
		Command:   cmd,
		Stdin:     true,
		Stdout:    true,
		Stderr:    true,
		TTY:       false,
	}

	exec, err := executor(client, config, namespace, podName, option)
	if err != nil {
		return nil, fmt.Errorf("failed to create executor: %v", err)
	}

	commandOutput, err := output(ctx, exec)
	if err != nil {
		return nil, err
	}

	klog.Infof("Command output:\n%s", commandOutput)
	task.Comment("Command execution completed. Check logs for the command result.")

	if !returnResult {
		emptyJSON, _ := json.Marshal(map[string]string{})
		return emptyJSON, nil
	}

	return json.Marshal(map[string]string{"result": commandOutput})
}

var executor = func(client kubernetes.Interface, config *rest.Config, namespace string, podName string, option *v1.PodExecOptions) (remotecommand.Executor, error) {
	req := client.CoreV1().RESTClient().Post().Resource("pods").Name(podName).
		Namespace(namespace).SubResource("exec").VersionedParams(option, scheme.ParameterCodec)

	return remotecommand.NewSPDYExecutor(config, "POST", req.URL())
}

var output = func(ctx context.Context, executor remotecommand.Executor) (string, error) {
	var stdin, stdout, stderr bytes.Buffer

	err := executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  &stdin,
		Stdout: &stdout,
		Stderr: &stderr,
		Tty:    false,
	})

	if err != nil {
		return "", fmt.Errorf("command execution error: %s", stderr.String())
	}

	return filterPrintableChars(stdout.String()), nil
}

func filterPrintableChars(input string) string {

	var result []rune
	for _, r := range input {
		if unicode.IsPrint(r) {
			result = append(result, r)
		} else {
			result = append(result, ' ')
		}
	}

	return strings.TrimSpace(string(result))
}
