/*
Copyright 2026 The KubeLB Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package gatewayapi

import (
	"reflect"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// acceptedParent is a parent status as the Gateway controller on the management
// cluster writes it: against the parentRef of the route's copy.
func acceptedParent(ref gwapiv1.ParentReference) gwapiv1.RouteParentStatus {
	return gwapiv1.RouteParentStatus{
		ParentRef:      ref,
		ControllerName: "gateway.envoyproxy.io/gatewayclass-controller",
		Conditions: []metav1.Condition{
			{Type: string(gwapiv1.RouteConditionAccepted), Status: metav1.ConditionTrue, Reason: string(gwapiv1.RouteReasonAccepted), ObservedGeneration: 1},
			{Type: string(gwapiv1.RouteConditionResolvedRefs), Status: metav1.ConditionTrue, Reason: string(gwapiv1.RouteReasonResolvedRefs), ObservedGeneration: 1},
		},
	}
}

// The manager's own code rewrites the parentRefs here, so the test fails when
// NormalizeParentRefs changes without ToTenantParentStatuses.
func TestToTenantParentStatusesInvertsNormalizeParentRefs(t *testing.T) {
	parentRefs := []gwapiv1.ParentReference{
		{Name: "kubelb"},
		{Namespace: ptr.To[gwapiv1.Namespace]("infra"), Name: "shared", SectionName: ptr.To[gwapiv1.SectionName]("http")},
		{Namespace: ptr.To[gwapiv1.Namespace]("infra"), Name: "shared", SectionName: ptr.To[gwapiv1.SectionName]("https")},
		{Namespace: ptr.To[gwapiv1.Namespace]("edge"), Name: "public", Port: ptr.To[gwapiv1.PortNumber](80)},
	}

	// NormalizeParentRefs changes the slice it gets.
	normalized := make([]gwapiv1.ParentReference, len(parentRefs))
	for i := range parentRefs {
		normalized[i] = *parentRefs[i].DeepCopy()
	}
	normalized = NormalizeParentRefs(normalized)
	for i, ref := range normalized {
		if ref.Namespace != nil {
			t.Fatalf("normalized ref %d kept its namespace: %+v", i, ref)
		}
	}

	// The controller does not have to keep the order of the spec.
	parents := make([]gwapiv1.RouteParentStatus, 0, len(normalized))
	for i := len(normalized) - 1; i >= 0; i-- {
		parents = append(parents, acceptedParent(normalized[i]))
	}

	ToTenantParentStatuses(parents, parentRefs, 4)

	for i := range parents {
		want := parentRefs[len(parentRefs)-1-i]
		if !reflect.DeepEqual(parents[i].ParentRef, want) {
			t.Errorf("parent %d: got parentRef %+v, want the parentRef of the spec %+v", i, parents[i].ParentRef, want)
		}
	}
}

func TestToTenantParentStatuses(t *testing.T) {
	gatewayGroup := ptr.To[gwapiv1.Group](gwapiv1.GroupName)
	gatewayKind := ptr.To[gwapiv1.Kind]("Gateway")
	kubermatic := ptr.To[gwapiv1.Namespace]("kubermatic")

	tests := []struct {
		name       string
		parentRefs []gwapiv1.ParentReference
		reported   gwapiv1.ParentReference
		want       gwapiv1.ParentReference
	}{
		{
			// kubermatic/kubermatic#16700: the Dex route of a KKP master, which is
			// in another namespace than the Gateway.
			name:       "Gateway in another namespace, group and kind set",
			parentRefs: []gwapiv1.ParentReference{{Group: gatewayGroup, Kind: gatewayKind, Namespace: kubermatic, Name: "kubelb"}},
			reported:   gwapiv1.ParentReference{Group: gatewayGroup, Kind: gatewayKind, Name: "kubelb"},
			want:       gwapiv1.ParentReference{Group: gatewayGroup, Kind: gatewayKind, Namespace: kubermatic, Name: "kubelb"},
		},
		{
			name:       "spec without namespace stays without one",
			parentRefs: []gwapiv1.ParentReference{{Name: "kubelb"}},
			reported:   gwapiv1.ParentReference{Name: "kubelb"},
			want:       gwapiv1.ParentReference{Name: "kubelb"},
		},
		{
			name: "the section name picks the parentRef",
			parentRefs: []gwapiv1.ParentReference{
				{Namespace: kubermatic, Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("http")},
				{Namespace: kubermatic, Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
			},
			reported: gwapiv1.ParentReference{Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
			want:     gwapiv1.ParentReference{Namespace: kubermatic, Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
		},
		{
			// The Gateways share one copy on the management cluster, and the
			// status does not say whose it is.
			name: "two Gateways with the same name in different namespaces",
			parentRefs: []gwapiv1.ParentReference{
				{Namespace: ptr.To[gwapiv1.Namespace]("team-a"), Name: "kubelb"},
				{Namespace: ptr.To[gwapiv1.Namespace]("team-b"), Name: "kubelb"},
			},
			reported: gwapiv1.ParentReference{Name: "kubelb"},
			want:     gwapiv1.ParentReference{Name: "kubelb"},
		},
		{
			name: "two Gateways with the same name are told apart by the section name",
			parentRefs: []gwapiv1.ParentReference{
				{Namespace: ptr.To[gwapiv1.Namespace]("team-a"), Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("http")},
				{Namespace: ptr.To[gwapiv1.Namespace]("team-b"), Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
			},
			reported: gwapiv1.ParentReference{Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
			want:     gwapiv1.ParentReference{Namespace: ptr.To[gwapiv1.Namespace]("team-b"), Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
		},
		{
			name:       "another section name is no match",
			parentRefs: []gwapiv1.ParentReference{{Namespace: kubermatic, Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("http")}},
			reported:   gwapiv1.ParentReference{Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
			want:       gwapiv1.ParentReference{Name: "kubelb", SectionName: ptr.To[gwapiv1.SectionName]("https")},
		},
		{
			name:       "another port is no match",
			parentRefs: []gwapiv1.ParentReference{{Namespace: kubermatic, Name: "kubelb", Port: ptr.To[gwapiv1.PortNumber](80)}},
			reported:   gwapiv1.ParentReference{Name: "kubelb", Port: ptr.To[gwapiv1.PortNumber](443)},
			want:       gwapiv1.ParentReference{Name: "kubelb", Port: ptr.To[gwapiv1.PortNumber](443)},
		},
		{
			name:       "a Gateway that the spec does not name stays",
			parentRefs: []gwapiv1.ParentReference{{Namespace: kubermatic, Name: "kubelb"}},
			reported:   gwapiv1.ParentReference{Name: "other"},
			want:       gwapiv1.ParentReference{Name: "other"},
		},
		{
			name:       "a reference with a namespace was not rewritten by the manager",
			parentRefs: []gwapiv1.ParentReference{{Namespace: kubermatic, Name: "kubelb"}},
			reported:   gwapiv1.ParentReference{Namespace: ptr.To[gwapiv1.Namespace]("elsewhere"), Name: "kubelb"},
			want:       gwapiv1.ParentReference{Namespace: ptr.To[gwapiv1.Namespace]("elsewhere"), Name: "kubelb"},
		},
		{
			name:       "a parent that is not a Gateway stays",
			parentRefs: []gwapiv1.ParentReference{{Group: ptr.To[gwapiv1.Group](""), Kind: ptr.To[gwapiv1.Kind]("Service"), Namespace: kubermatic, Name: "kubelb"}},
			reported:   gwapiv1.ParentReference{Group: ptr.To[gwapiv1.Group](""), Kind: ptr.To[gwapiv1.Kind]("Service"), Name: "kubelb"},
			want:       gwapiv1.ParentReference{Group: ptr.To[gwapiv1.Group](""), Kind: ptr.To[gwapiv1.Kind]("Service"), Name: "kubelb"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parents := []gwapiv1.RouteParentStatus{acceptedParent(tt.reported)}

			ToTenantParentStatuses(parents, tt.parentRefs, 9)

			if !reflect.DeepEqual(parents[0].ParentRef, tt.want) {
				t.Errorf("got parentRef %+v, want %+v", parents[0].ParentRef, tt.want)
			}
			if parents[0].ControllerName != "gateway.envoyproxy.io/gatewayclass-controller" {
				t.Errorf("controllerName changed: %q", parents[0].ControllerName)
			}
			for _, cond := range parents[0].Conditions {
				if cond.ObservedGeneration != 9 {
					t.Errorf("condition %s has observedGeneration %d, want the route's generation 9", cond.Type, cond.ObservedGeneration)
				}
				if cond.Status != metav1.ConditionTrue {
					t.Errorf("condition %s changed its status to %s", cond.Type, cond.Status)
				}
			}
		})
	}
}

// The status must not share memory with the spec of the route it is written to.
func TestToTenantParentStatusesCopiesTheParentRef(t *testing.T) {
	parentRefs := []gwapiv1.ParentReference{{Namespace: ptr.To[gwapiv1.Namespace]("infra"), Name: "kubelb"}}
	parents := []gwapiv1.RouteParentStatus{acceptedParent(gwapiv1.ParentReference{Name: "kubelb"})}

	ToTenantParentStatuses(parents, parentRefs, 1)

	*parents[0].ParentRef.Namespace = "changed"
	if *parentRefs[0].Namespace != "infra" {
		t.Fatalf("the parentRef of the spec changed with the status: %+v", parentRefs[0])
	}
}
