package test

import (
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd"
	"github.com/digital-ai/release-integration-sdk-go/runner"
	"github.com/digital-ai/release-integration-sdk-go/task"
	"github.com/digital-ai/release-integration-sdk-go/task/command"
	"github.com/digital-ai/release-integration-sdk-go/test"
	"github.com/smartystreets/goconvey/convey"
	"path"
	"testing"
)

var testsLabels = []string{
	"list-services",
	"list-namespace",
	"list-labels",
	"get-annotation",
	"get-config-map",
	"get-label",
	"get-secret",
	"create-annotation",
	"create-config-map",
	"create-label",
	"create-namespace",
	"create-secret",
	"delete-annotation",
	"delete-config-map",
	"delete-label",
	"delete-namespace",
	"delete-secret",
	"update-annotation",
	"update-config-map",
	"update-label",
	"update-secret",
	"patch-config-map",
	"patch-secret",
	"exists-namespace",
	"not-exists-namespace",
	"fetch-resource-as-yaml",
	"patch-resource",
	//"connection", // fake clientset returns nil for RESTClient(), so this throws NPE. See https://github.com/kubernetes/client-go/blob/master/kubernetes/typed/core/v1/fake/fake_core_client.go#L95-L100
	"list-persistent-volumes",
	"get-persistent-volume",
	"delete-persistent-volume",
	"create-persistent-volume",
	"update-persistent-volume",
	"list-persistent-volume-claims",
	"get-persistent-volume-claim",
	"delete-persistent-volume-claim",
	"create-persistent-volume-claim",
	"update-persistent-volume-claim",
	//"exec-command", // fake clientset returns nil for RESTClient(), so this throws NPE. See https://github.com/kubernetes/client-go/blob/master/kubernetes/typed/core/v1/fake/fake_core_client.go#L95-L100
	"lookup-namespaces",
	"lookup-secrets",
	"lookup-config-maps",
	"lookup-pods",
	"lookup-pod-containers",
	"lookup-resources",
	"lookup-kinds",
	"lookup-groups",
	"lookup-versions",
	"lookup-persistent-volumes",
	"lookup-persistent-volume-claims",
}

var commandRunner = runner.NewCommandRunner(
	func(input task.InputContext) (command.CommandFactory, error) {
		clientset := createClientset()
		return &cmd.K8sCommandFactory{
			ResourceCaller: cmd.ResourceCaller{
				DynamicInterface:   createDynamicClient(),
				DiscoveryInterface: createDiscoveryClientset(clientset),
				RestMapper:         newFakeMapper(),
			},
			ClientsetCaller: cmd.ClientsetCaller{
				Clientset: clientset,
			},
			ResultField:       "result",
			SecureResultField: "secureResult",
		}, nil
	},
)

var checkReadinessRunner = runner.NewCommandRunner(
	func(input task.InputContext) (command.CommandFactory, error) {
		clientset := createClientset()
		return &cmd.K8sCommandFactory{
			ResourceCaller: cmd.ResourceCaller{
				DynamicInterface:   createDynamicClientWithWatcher(),
				DiscoveryInterface: clientset.Discovery(),
				RestMapper:         newFakeMapper(),
			},
			ClientsetCaller: cmd.ClientsetCaller{
				Clientset: clientset,
			},
			ResultField:       "result",
			SecureResultField: "secureResult",
		}, nil
	},
)

func checkPodExecutorTest() *test.ExecutorTest {
	//"check-pod-status" test has up time in result - special case
	return createExecutorTestWithAssert("check-pod-status", commandRunner)
}

func checkReadinessExecutorTest() *test.ExecutorTest {
	//"check-readiness" test has up time in result - special case
	return createExecutorTestWithAssert("check-readiness", checkReadinessRunner)
}

func createExecutorTestWithAssert(testFolder string, commandRunner *runner.CommandRunner) *test.ExecutorTest {
	test, err := test.CreateExecutorTest(path.Join("testdata", testFolder)).
		WithRunnerFunction(commandRunner).
		WithAssert(convey.ShouldStartWith).
		Build()
	if err != nil {
		panic(err)
	}
	return test
}

func GenerateFixtures() []test.ExecutorTest {
	testMap := make(map[string]runner.Runner)
	for _, label := range testsLabels {
		testMap[label] = commandRunner
	}
	genericTests := test.CreateExecutorTestSet("testdata", testMap)
	return append(append(genericTests, *checkPodExecutorTest()), *checkReadinessExecutorTest())
}

func TestSpec(t *testing.T) {
	test.ConveyTest(t, GenerateFixtures())
}
