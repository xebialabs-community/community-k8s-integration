package resource

import (
	"context"
	"errors"
	"fmt"
	"github.com/digital-ai/community-release-k8s-integration/k8s/cmd/wait"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/client-go/dynamic"
	"strings"
)

func CheckResourceReadiness(ctx context.Context, dr dynamic.ResourceInterface, resourceType string, resourceName string, timeout int64) (int32, error) {
	commandParams := wait.CommandParam{
		ResourceName: resourceName,
		Timeout:      timeout,
	}
	switch strings.ToLower(resourceType) {
	case strings.ToLower(wait.Pod):
		commandParams.Conditions = map[string]string{
			string(coreV1.PodRunning): "true",
		}
		delegate := &wait.PodWait{commandParams}
		result, err := wait.For(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return 1, nil
		}
	case strings.ToLower(wait.Deployment):
		commandParams.Conditions = map[string]string{
			wait.ReadyReplicas: "",
		}
		delegate := &wait.DeploymentWait{commandParams}
		result, resourceCount, err := wait.ForResource(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return resourceCount, nil
		}
	case strings.ToLower(wait.StatefulSet):
		commandParams.Conditions = map[string]string{
			wait.ReadyReplicas: "",
		}
		delegate := &wait.StatefulSetWait{commandParams}
		result, resourceCount, err := wait.ForResource(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return resourceCount, nil
		}
	case strings.ToLower(wait.ReplicaSet):
		commandParams.Conditions = map[string]string{
			wait.FullyLabeledReplicas: "",
		}
		delegate := &wait.StatefulSetWait{commandParams}
		result, resourceCount, err := wait.ForResource(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return resourceCount, nil
		}
	case strings.ToLower(wait.PersistentVolume):
		commandParams.Conditions = map[string]string{
			string(coreV1.VolumeBound): "true",
		}
		delegate := &wait.PersistentVolumeWait{commandParams}
		result, err := wait.For(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return 1, nil
		}
	case strings.ToLower(wait.PersistentVolumeClaim):
		commandParams.Conditions = map[string]string{
			string(coreV1.ClaimBound): "true",
		}
		delegate := &wait.PersistentVolumeClaimWait{commandParams}
		result, err := wait.For(ctx, dr, delegate)
		if err != nil {
			return 0, err
		}
		if result {
			return 1, nil
		}
	default:
		return 0, errors.New(fmt.Sprintf("Unsupported resourceType: %s", resourceType))
	}
	return 0, errors.New(fmt.Sprintf("%s/%s not ready", resourceType, resourceName))
}
