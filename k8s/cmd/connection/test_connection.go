package connection

import (
	"context"
	"k8s.io/client-go/kubernetes"
)

type KubernetesConnectionTester struct {
	Ctx       context.Context
	Clientset kubernetes.Interface
}

func (tester *KubernetesConnectionTester) TestConnection() error {
	return TestConnectionRequest(tester.Ctx, tester.Clientset)
}

var TestConnectionRequest = func(ctx context.Context, clientset kubernetes.Interface) error {
	_, err := clientset.CoreV1().RESTClient().Get().DoRaw(ctx)
	return err
}
