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
	"k8s.io/utils/ptr"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// ToTenantParentStatuses turns the parent statuses of a route's copy on the
// management cluster into the parent statuses of the tenant's route.
//
// The manager attaches the copy to its copy of the tenant's Gateway, which is
// in the namespace of the route's copy, so it drops the namespace of the
// parentRef (NormalizeParentRefs). The Gateway controller on the management
// cluster reports against that reference. For a route in another namespace
// than its Gateway, it names no Gateway in the tenant cluster, so a client that
// looks up the Gateway of a status entry does not find the route accepted. Each
// entry therefore gets the parentRef of the spec that it stands for. An entry
// that stands for none of them, or that could stand for two of them, is left as
// it is.
//
// The conditions get the generation of the tenant's route, because the copy
// counts its own generations. That is the generation the route has now: the
// management cluster does not say which one it computed the conditions for, so
// right after an edit the status can be older than its generation says.
func ToTenantParentStatuses(parents []gwapiv1.RouteParentStatus, parentRefs []gwapiv1.ParentReference, generation int64) {
	for i := range parents {
		if ref := tenantParentRef(parents[i].ParentRef, parentRefs); ref != nil {
			parents[i].ParentRef = *ref.DeepCopy()
		}
		conditions := parents[i].Conditions
		for j := range conditions {
			conditions[j].ObservedGeneration = generation
		}
	}
}

// tenantParentRef returns the parentRef of the tenant's route that the manager
// turned into ref, or nil if there is none.
//
// Two Gateways with the same name in different namespaces have one copy, which
// the manager gives to the one that came first, and the status does not say
// which one that is. With two such parentRefs in the spec the result is nil,
// because the entry must not end up under the Gateway that did not accept the
// route.
func tenantParentRef(ref gwapiv1.ParentReference, parentRefs []gwapiv1.ParentReference) *gwapiv1.ParentReference {
	if !isGatewayParentRef(ref) || (ref.Namespace != nil && *ref.Namespace != "") {
		return nil
	}
	var match *gwapiv1.ParentReference
	for i := range parentRefs {
		candidate := &parentRefs[i]
		if !isGatewayParentRef(*candidate) || candidate.Name != ref.Name ||
			!ptr.Equal(candidate.SectionName, ref.SectionName) || !ptr.Equal(candidate.Port, ref.Port) {
			continue
		}
		if match != nil {
			return nil
		}
		match = candidate
	}
	return match
}

func isGatewayParentRef(ref gwapiv1.ParentReference) bool {
	if ref.Group != nil && string(*ref.Group) != gwapiv1.GroupName {
		return false
	}
	if ref.Kind != nil && string(*ref.Kind) != "Gateway" {
		return false
	}
	return true
}
