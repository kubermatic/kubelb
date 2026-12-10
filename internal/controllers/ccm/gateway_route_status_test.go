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
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/go-logr/logr"

	kubelbv1alpha1 "k8c.io/kubelb/api/ce/kubelb.k8c.io/v1alpha1"
	"k8c.io/kubelb/internal/kubelb"
	"k8c.io/kubelb/internal/resources/route"
	"k8c.io/kubelb/internal/resources/unstructured"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// The tenant's namespace on the management cluster.
const routeStatusManagementNamespace = "tenant-primary"

// The status of the copy of a route on the management cluster, as Envoy Gateway
// writes it for a route that points to the Gateway kubermatic/kubelb: the
// manager dropped the namespace of the parentRef (kubermatic/kubermatic#16700).
const managementRouteStatus = `{"parents":[{"parentRef":{"group":"gateway.networking.k8s.io","kind":"Gateway","name":"kubelb"},"controllerName":"gateway.envoyproxy.io/gatewayclass-controller","conditions":[{"type":"Accepted","status":"True","reason":"Accepted","message":"Route is accepted","observedGeneration":1,"lastTransitionTime":"2026-01-01T00:00:00Z"},{"type":"ResolvedRefs","status":"True","reason":"ResolvedRefs","message":"Resolved all the Object references for the Route","observedGeneration":1,"lastTransitionTime":"2026-01-01T00:00:00Z"}]}]}`

// fakeLBManager satisfies ctrl.Manager for reconcile() calls that only need
// GetClient(); other Manager methods are never exercised by the reconcile
// path under test.
type fakeLBManager struct {
	ctrl.Manager
	client ctrlclient.Client
}

func (m *fakeLBManager) GetClient() ctrlclient.Client {
	return m.client
}

func newRouteStatusScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := kubelbv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("kubelb scheme: %v", err)
	}
	if err := gwapiv1.Install(s); err != nil {
		t.Fatalf("gateway api scheme: %v", err)
	}
	return s
}

// addRouteWithStatus stores on the management cluster the Route that the CCM
// creates for a route of the tenant cluster, with the status that the manager
// copies into it from the copy of the route.
func addRouteWithStatus(t *testing.T, management ctrlclient.Client, object ctrlclient.Object) {
	t.Helper()
	ctx := context.Background()
	source, err := unstructured.ConvertObjectToUnstructured(object)
	if err != nil {
		t.Fatalf("convert %s: %v", object.GetName(), err)
	}
	mirror := route.GenerateRoute(*unstructured.NormalizeUnstructured(source), route.Subresources{}, routeStatusManagementNamespace)
	if err := management.Create(ctx, &mirror); err != nil {
		t.Fatalf("create Route %s: %v", mirror.Name, err)
	}
	mirror.Status.Resources.Route = kubelbv1alpha1.ResourceState{
		GeneratedName: kubelb.GenerateName(object.GetName(), object.GetNamespace()),
		Status:        runtime.RawExtension{Raw: []byte(managementRouteStatus)},
	}
	if err := management.Status().Update(ctx, &mirror); err != nil {
		t.Fatalf("status of Route %s: %v", mirror.Name, err)
	}
}

// Every route kind has to report its status against the Gateway that the
// tenant's route names, with the generation of the tenant's route.
func TestRouteReconcilers_Status_NamesTheGatewayOfTheSpec(t *testing.T) {
	const generation = 3
	// The route is in another namespace than its Gateway.
	objectMeta := metav1.ObjectMeta{Name: "dex", Namespace: "dex", UID: "route-uid-1", Generation: generation}
	parentRefs := []gwapiv1.ParentReference{{
		Group:     ptr.To[gwapiv1.Group](gwapiv1.GroupName),
		Kind:      ptr.To[gwapiv1.Kind]("Gateway"),
		Namespace: ptr.To[gwapiv1.Namespace]("kubermatic"),
		Name:      "kubelb",
	}}

	// Each function reconciles the route and returns the parents and the
	// resource version that the route of the tenant cluster ends up with. The
	// route carries its kind, as the one from the cache of the CCM does: the
	// Route embeds it.
	tests := map[string]struct {
		route     ctrlclient.Object
		reconcile func(tenant, management ctrlclient.Client, object ctrlclient.Object) ([]gwapiv1.RouteParentStatus, string, error)
	}{
		"HTTPRoute": {
			route: &gwapiv1.HTTPRoute{
				TypeMeta:   metav1.TypeMeta{APIVersion: gwapiv1.GroupVersion.String(), Kind: "HTTPRoute"},
				ObjectMeta: objectMeta,
				Spec:       gwapiv1.HTTPRouteSpec{CommonRouteSpec: gwapiv1.CommonRouteSpec{ParentRefs: parentRefs}},
			},
			reconcile: func(tenant, management ctrlclient.Client, object ctrlclient.Object) ([]gwapiv1.RouteParentStatus, string, error) {
				ctx := context.Background()
				httpRoute := object.DeepCopyObject().(*gwapiv1.HTTPRoute)
				r := &HTTPRouteReconciler{Client: tenant, LBManager: &fakeLBManager{client: management}, ClusterName: routeStatusManagementNamespace, Log: logr.Discard()}
				if err := r.reconcile(ctx, logr.Discard(), httpRoute); err != nil {
					return nil, "", err
				}
				err := tenant.Get(ctx, ctrlclient.ObjectKeyFromObject(httpRoute), httpRoute)
				return httpRoute.Status.Parents, httpRoute.ResourceVersion, err
			},
		},
		"GRPCRoute": {
			route: &gwapiv1.GRPCRoute{
				TypeMeta:   metav1.TypeMeta{APIVersion: gwapiv1.GroupVersion.String(), Kind: "GRPCRoute"},
				ObjectMeta: objectMeta,
				Spec:       gwapiv1.GRPCRouteSpec{CommonRouteSpec: gwapiv1.CommonRouteSpec{ParentRefs: parentRefs}},
			},
			reconcile: func(tenant, management ctrlclient.Client, object ctrlclient.Object) ([]gwapiv1.RouteParentStatus, string, error) {
				ctx := context.Background()
				grpcRoute := object.DeepCopyObject().(*gwapiv1.GRPCRoute)
				r := &GRPCRouteReconciler{Client: tenant, LBManager: &fakeLBManager{client: management}, ClusterName: routeStatusManagementNamespace, Log: logr.Discard()}
				if err := r.reconcile(ctx, logr.Discard(), grpcRoute); err != nil {
					return nil, "", err
				}
				err := tenant.Get(ctx, ctrlclient.ObjectKeyFromObject(grpcRoute), grpcRoute)
				return grpcRoute.Status.Parents, grpcRoute.ResourceVersion, err
			},
		},
	}

	for kind, tt := range tests {
		t.Run(kind, func(t *testing.T) {
			scheme := newRouteStatusScheme(t)
			management := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(&kubelbv1alpha1.Route{}).Build()
			addRouteWithStatus(t, management, tt.route)
			tenant := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.route.DeepCopyObject().(ctrlclient.Object)).
				WithStatusSubresource(&gwapiv1.HTTPRoute{}, &gwapiv1.GRPCRoute{}).Build()

			parents, written, err := tt.reconcile(tenant, management, tt.route)
			if err != nil {
				t.Fatalf("reconcile: %v", err)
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

			// The same status again is not written a second time.
			_, again, err := tt.reconcile(tenant, management, tt.route)
			if err != nil {
				t.Fatalf("second reconcile: %v", err)
			}
			if again != written {
				t.Errorf("an identical status was written again: resource version %s, then %s", written, again)
			}
		})
	}
}
