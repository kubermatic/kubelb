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

package ccm

import (
	"encoding/json"
	"reflect"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// The status of the copy of a route on the management cluster, as Envoy Gateway
// writes it for a route that points to the Gateway kubermatic/kubelb: the
// manager dropped the namespace of the parentRef (kubermatic/kubermatic#16700).
const managementRouteStatus = `{"parents":[{"parentRef":{"group":"gateway.networking.k8s.io","kind":"Gateway","name":"kubelb"},"controllerName":"gateway.envoyproxy.io/gatewayclass-controller","conditions":[{"type":"Accepted","status":"True","reason":"Accepted","message":"Route is accepted","observedGeneration":1,"lastTransitionTime":"2026-01-01T00:00:00Z"},{"type":"ResolvedRefs","status":"True","reason":"ResolvedRefs","message":"Resolved all the Object references for the Route","observedGeneration":1,"lastTransitionTime":"2026-01-01T00:00:00Z"}]}]}`

// Every route kind has to report its status against the Gateway that the
// tenant's route names, with the generation of the tenant's route.
func TestRouteAdapters_ApplyRouteStatus_NamesTheGatewayOfTheSpec(t *testing.T) {
	const generation = 3
	// The route is in another namespace than its Gateway.
	objectMeta := metav1.ObjectMeta{Name: "dex", Namespace: "dex", Generation: generation}
	parentRefs := []gwapiv1.ParentReference{{
		Group:     ptr.To[gwapiv1.Group](gwapiv1.GroupName),
		Kind:      ptr.To[gwapiv1.Kind]("Gateway"),
		Namespace: ptr.To[gwapiv1.Namespace]("kubermatic"),
		Name:      "kubelb",
	}}
	raw := []byte(managementRouteStatus)

	// Each function applies the status twice and returns both results and the
	// parents that the route ends up with.
	tests := map[string]func() (bool, bool, []gwapiv1.RouteParentStatus, error){
		"HTTPRoute": func() (bool, bool, []gwapiv1.RouteParentStatus, error) {
			route := &gwapiv1.HTTPRoute{ObjectMeta: objectMeta, Spec: gwapiv1.HTTPRouteSpec{CommonRouteSpec: gwapiv1.CommonRouteSpec{ParentRefs: parentRefs}}}
			a := &httpRouteAdapter{}
			first, err := a.ApplyRouteStatus(route, raw)
			if err != nil {
				return false, false, nil, err
			}
			second, err := a.ApplyRouteStatus(route, raw)
			return first, second, route.Status.Parents, err
		},
		"GRPCRoute": func() (bool, bool, []gwapiv1.RouteParentStatus, error) {
			route := &gwapiv1.GRPCRoute{ObjectMeta: objectMeta, Spec: gwapiv1.GRPCRouteSpec{CommonRouteSpec: gwapiv1.CommonRouteSpec{ParentRefs: parentRefs}}}
			a := &grpcRouteAdapter{}
			first, err := a.ApplyRouteStatus(route, raw)
			if err != nil {
				return false, false, nil, err
			}
			second, err := a.ApplyRouteStatus(route, raw)
			return first, second, route.Status.Parents, err
		},
	}

	for kind, apply := range tests {
		t.Run(kind, func(t *testing.T) {
			first, second, parents, err := apply()
			if err != nil {
				t.Fatalf("apply: %v", err)
			}
			if !first {
				t.Errorf("expected changed=true on the first apply")
			}
			if second {
				t.Errorf("expected changed=false on an identical apply")
			}
			if len(parents) != 1 {
				t.Fatalf("expected one parent, got %+v", parents)
			}
			if !reflect.DeepEqual(parents[0].ParentRef, parentRefs[0]) {
				got, _ := json.Marshal(parents[0].ParentRef)
				want, _ := json.Marshal(parentRefs[0])
				t.Errorf("status names %s, want the parentRef of the spec %s", got, want)
			}
			if len(parents[0].Conditions) != 2 {
				t.Fatalf("expected the two conditions of the management cluster, got %+v", parents[0].Conditions)
			}
			for _, cond := range parents[0].Conditions {
				if cond.ObservedGeneration != generation {
					t.Errorf("condition %s has observedGeneration %d, want the route's generation %d", cond.Type, cond.ObservedGeneration, generation)
				}
				if cond.Status != metav1.ConditionTrue {
					t.Errorf("condition %s has status %s, want True", cond.Type, cond.Status)
				}
			}
		})
	}
}
