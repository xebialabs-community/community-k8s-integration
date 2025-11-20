package apply

import (
	"bytes"
	"fmt"
	"io"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/runtime/serializer/yaml"
	util "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/restmapper"
	"k8s.io/klog/v2"
)

type DecodingEvidence struct {
	Json               []byte
	DecodingSerializer runtime.Object
	GroupVersionKind   *schema.GroupVersionKind
}

func decodingEvidence(unstructuredObj unstructured.Unstructured) (*DecodingEvidence, error) {
	json, err := unstructuredObj.MarshalJSON()
	if err != nil {
		return nil, err
	}

	decodingSer, groupKindVersion, err := yaml.NewDecodingSerializer(unstructured.UnstructuredJSONScheme).Decode(json, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DecodingEvidence{
		Json:               json,
		DecodingSerializer: decodingSer,
		GroupVersionKind:   groupKindVersion,
	}, nil
}

func restMapping(discoveryInterface discovery.DiscoveryInterface, evidence *DecodingEvidence) (*meta.RESTMapping, error) {
	restMapper, err := toRESTMapper(discoveryInterface)
	if err != nil {
		klog.Infof("Cannot create rest mapper for [%s/%s]", evidence.GroupVersionKind.GroupKind(), evidence.GroupVersionKind.Version)
		return nil, err
	}
	mapping, err := restMapper.RESTMapping(evidence.GroupVersionKind.GroupKind(), evidence.GroupVersionKind.Version)
	if err != nil {
		klog.Infof("Cannot get rest mapping for [%s/%s]", evidence.GroupVersionKind.GroupKind(), evidence.GroupVersionKind.Version)
		return nil, err
	}
	return mapping, nil
}

func toRESTMapper(discoveryInterface discovery.DiscoveryInterface) (meta.RESTMapper, error) {
	getGroupResource, err := restmapper.GetAPIGroupResources(discoveryInterface)
	if err != nil {
		klog.Info("Cannot get group resource")
		return nil, err
	}

	mapper := restmapper.NewDiscoveryRESTMapper(getGroupResource)
	return mapper, nil
}

const DefaultDecoderBufferSize = 500

func Decode(data []byte) ([]unstructured.Unstructured, error) {
	var err error
	var unstructuredObjects []unstructured.Unstructured
	i := 1

	decoder := util.NewYAMLOrJSONDecoder(bytes.NewReader(data), DefaultDecoderBufferSize)
	for {
		var reqObj runtime.RawExtension
		if err = decoder.Decode(&reqObj); err != nil {
			break
		}

		obj, gvk, err := yaml.NewDecodingSerializer(unstructured.UnstructuredJSONScheme).Decode(reqObj.Raw, nil, nil)
		if err != nil {
			err = fmt.Errorf("serialize the section:[%d] content error, %v", i, err)
			break
		}
		klog.Infof("Processing YAML section #%d [%s]", i, gvk.Kind)

		object, err := convertRuntimeObjectToUnstructured(obj)
		if err != nil {
			err = fmt.Errorf("serialize the section:[%d] content error, %v", i, err)
			break
		}
		unstructuredObjects = append(unstructuredObjects, object)
		i++
	}

	if err != io.EOF {
		return unstructuredObjects, fmt.Errorf("parsing the section:[%d] content error, %v", i, err)
	}

	return unstructuredObjects, nil
}

func convertRuntimeObjectToUnstructured(obj runtime.Object) (unstructured.Unstructured, error) {
	unstructuredMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return unstructured.Unstructured{}, err
	}

	return unstructured.Unstructured{Object: unstructuredMap}, nil
}
