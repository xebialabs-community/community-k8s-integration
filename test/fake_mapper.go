package test

import (
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type fixedRESTMapper struct {
	resourcesFor []schema.GroupVersionResource
	kindsFor     []schema.GroupVersionKind
	resourceFor  schema.GroupVersionResource
	kindFor      schema.GroupVersionKind
	mapping      *meta.RESTMapping

	err error
}

func (m fixedRESTMapper) ResourceSingularizer(resource string) (singular string, err error) {
	return "", m.err
}

func (m fixedRESTMapper) ResourcesFor(resource schema.GroupVersionResource) ([]schema.GroupVersionResource, error) {
	return m.resourcesFor, m.err
}

func (m fixedRESTMapper) KindsFor(resource schema.GroupVersionResource) (gvk []schema.GroupVersionKind, err error) {
	return m.kindsFor, m.err
}

func (m fixedRESTMapper) ResourceFor(resource schema.GroupVersionResource) (schema.GroupVersionResource, error) {
	return m.resourceFor, m.err
}

func (m fixedRESTMapper) KindFor(resource schema.GroupVersionResource) (schema.GroupVersionKind, error) {
	return m.kindFor, m.err
}

func (m fixedRESTMapper) RESTMapping(gk schema.GroupKind, versions ...string) (mapping *meta.RESTMapping, err error) {
	return m.mapping, m.err
}

func (m fixedRESTMapper) RESTMappings(gk schema.GroupKind, versions ...string) (mappings []*meta.RESTMapping, err error) {
	return nil, m.err
}

func (m fixedRESTMapper) ResourceIsValid(resource schema.GroupVersionResource) bool {
	return false
}

type fakeScope struct {
	ScopeName meta.RESTScopeName
}

func (s fakeScope) Name() meta.RESTScopeName {
	return s.ScopeName
}

func newFakeMapper() meta.MultiRESTMapper {
	groupVersionResource := schema.GroupVersionResource{Group: Group, Version: Version, Resource: Resource}
	groupVersionKind := schema.GroupVersionKind{Kind: Resource}

	mapping1 := &meta.RESTMapping{
		Scope: &fakeScope{
			ScopeName: "namespace",
		},
		Resource:         groupVersionResource,
		GroupVersionKind: groupVersionKind,
	}

	return meta.MultiRESTMapper{fixedRESTMapper{
		mapping:      mapping1,
		resourcesFor: []schema.GroupVersionResource{groupVersionResource},
		kindsFor:     []schema.GroupVersionKind{groupVersionKind},
	}}
}
