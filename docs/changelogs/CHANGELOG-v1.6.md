# KubeLB v1.6 Changelog

- [v1.6.0](#v160)
  - [Community Edition](#community-edition)
  - [Enterprise Edition](#enterprise-edition)

## v1.6.0

**GitHub release: [v1.6.0](https://github.com/kubermatic/kubelb/releases/tag/v1.6.0)**

### Community Edition


### Chore

- Bump addons to v0.6.0
  - Bump envoy-gateway addon chart to 1.9.2 and cert-manager addon chart to 1.21.2 ([#695](https://github.com/kubermatic/kubelb/pull/695))
- Bump default Envoy Proxy image to v1.37.11. ([#638](https://github.com/kubermatic/kubelb/pull/638))
- Update Go version to 1.27.3. ([#632](https://github.com/kubermatic/kubelb/pull/632))
- Update Go version to 1.27.4. ([#659](https://github.com/kubermatic/kubelb/pull/659))
- Update Go version to 1.27.5 and golang.org/x/net to v0.64.0. ([#692](https://github.com/kubermatic/kubelb/pull/692))

### Feature

- Upgrade default Envoy Proxy image to v1.38.9. ([#686](https://github.com/kubermatic/kubelb/pull/686))

### Bug or Regression

- CCM node reconciliation now requeues without reporting an error while ready nodes are still waiting for their configured IP addresses. ([#585](https://github.com/kubermatic/kubelb/pull/585))
- Fix `became leader` events being rejected during leader election by granting the leader-election Role permission to create and patch core/v1 events. ([#602](https://github.com/kubermatic/kubelb/pull/602))
- Fix the port allocator handing out ports that the Envoy proxy pod binds itself (19001-19004), which made TCP load balancers on those ports unreachable. Affected ports, and ports outside the managed range after a manual status edit, get a new port on the first start of the upgraded manager, with one short interruption for those ports. ([#682](https://github.com/kubermatic/kubelb/pull/682))
- Gateway API route status in the tenant cluster now names the Gateway with its namespace, as the route's spec does. ([#689](https://github.com/kubermatic/kubelb/pull/689))
- The `latest` image tags and the "Latest" GitHub release now always point to the highest stable KubeLB version. Release candidates and patch releases of older minors no longer move them. ([#675](https://github.com/kubermatic/kubelb/pull/675))

### Other (Cleanup or Flake)

- KubeLB is now built using Go 1.27 ([#583](https://github.com/kubermatic/kubelb/pull/583))

### Enterprise Edition

**Enterprise Edition includes everything from Community Edition and more. The release notes below are for changes specific to just the Enterprise Edition.**


### EE Chore

- Bump default Envoy Proxy image to v1.37.11. (#645)
- Bump kubelb-addons to v0.6.0 (#718)
- Update Go to 1.27.2, Coraza to v3.8.1 and golang.org/x/net to v0.60.0 to address CVE-2026-107826, CVE-2026-41510 and CVE-2026-78669. (#624)
- Update Go version to 1.27.4. (#657)
- Update Go version to 1.27.5. (#704)
- Update the k8s.io modules to v0.37.4, which has the client-go fixes for CVE-2026-124275 and CVE-2026-126533. (#709)

### EE API Change

- Add `Tenant.spec.dataPlane` (`Managed` or `External`, default `External`) to classify tenants for Data Plane license measurement. The effective value is reported in Tenant and TenantState status, as the `kubelb.k8c.io/data-plane` label on the tenant namespace, and via the new `kubelb_manager_tenant_data_plane` and `kubelb_manager_tenant_backend_endpoints` metrics. The classification is informational only and never affects admission or traffic. (#603)
- Rejected or degraded LoadBalancers, Ingresses, and Gateway API resources now get Warning events and status conditions in the tenant cluster explaining why: disabled feature, limit reached, disallowed domain, stripped external-dns/cert-manager annotations, or filtered annotations. Feedback is reconcile-time (conditions and events after the resource is applied), not an admission webhook. The LoadBalancer `Accepted` condition now reports whether the manager serves the resource at all; Envoy programming results moved to the new `Programmed` condition. (#574)
- The KubeLB CCM now serves a validating admission webhook, enabled by default via the kubelb-ccm chart (`webhook.enabled`). Creating a Service, Ingress, or Gateway API resource that KubeLB would reject (feature disabled for the tenant, hostname outside allowedDomains, tenant limit reached) is denied at apply time with the reason; requesting external-dns/cert-manager automation the tenant's settings would strip produces an admission warning. Updates of resources that already violated the rules stay allowed. Set `webhook.enabled=false` to disable, or `webhook.failurePolicy=Fail` for hard enforcement. (#575)

### EE Feature

- Add `kkpintegration.tenantProtection` to the kubelb-manager chart. When enabled, a ValidatingAdmissionPolicy allows only the KKP identity to create Tenants with the `kubermatic.k8c.io/cluster-name` label or to change their `spec.dataPlane` and KKP cluster labels. Requires Kubernetes 1.30 or later. (#668)
- CCM: new `--image-registry` flag (set automatically from the chart's `global.imageRegistry`) rewrites the mTLS tenant proxy images for air-gapped installs that deploy the CCM without the Helm chart or KKP.
  CCM: `<name>-nodeport` Services created in Direct backend transport mode are now deleted after switching a tenant to MTLS.
  CCM: when `--tenant-proxy-xds-writer-image` is unset, the `TenantProxyReady` condition reports `XDSWriterImageMissing` instead of creating tenant proxy pods that cannot start. (#616)
- The CCM publishes the tenant name and the tenant namespace of the management cluster in the `kubelb-tenant-info` ConfigMap in its namespace of the tenant cluster. Disable with `--disable-tenant-info-controller` or `kubelb.disableTenantInfoController` in the `kubelb-ccm` chart. (#676)
- Upgrade default Envoy Proxy image to v1.38.9. This fixes a proxy crash when the first WAF policy reaches a running proxy. Envoy 1.38 enforces the RSA keyUsage extension of backend certificates: TLS to a backend fails if its certificate's keyUsage does not allow the handshake. (#682)

### EE Documentation

- MTLS backend transport: the tenant proxy NetworkPolicy no longer allows the plaintext probe ports 19003/19004 from arbitrary sources. Kubelet probes from the pod's own node are still allowed by the NetworkPolicy API; if your CNI enforces NetworkPolicy on host-originated traffic, add a policy allowing the node to reach those ports. The management client mTLS Secret, including its private key, is no longer copied into tenant namespaces, and existing copies are removed automatically. The mTLS topology docs now include break-glass instructions for compromised credentials. (#617)

### EE Bug or Regression

- CCM node reconciliation now requeues without reporting an error while ready nodes are still waiting for their configured IP addresses. (#571)
- Fix Route cleanup so the KubeLB manager only deletes resources it generated for that Route. Route-generated Services now carry the Route as their controller owner reference. (#687)
- Fix a route staying detached from its Gateway when the Gateway and the route are created at the same time. (#707)
- Gateway API route status in the tenant cluster now names the Gateway of the route's spec instead of its copy on the management cluster. This fixes kubermatic-installer timing out on its HTTPRoutes when the KKP master is a KubeLB tenant, and Ingress conversion staying `pending` with a Gateway that is not named `kubelb`. (#686)
- MTLS tenant proxy pods now drain gracefully on termination, and the management Envoy stops sending traffic to withdrawn tenant-proxy endpoints immediately and to new ones only after their first health check, so tenant proxy rollouts no longer drop requests. (#618)
- The status of a BackendTrafficPolicy or ClientTrafficPolicy in the tenant cluster now names the Gateway of the tenant cluster as its ancestor instead of the Gateway's copy on the management cluster. (#699)

### EE Other (Cleanup or Flake)

- KubeLB is now built with Go 1.27 (#572)

### EE Uncategorized

- Fix `became leader` events being rejected during leader election by granting the leader-election Role permission to create and patch core/v1 events. (#596)
- Fix the port allocator handing out ports that the Envoy proxy pod binds itself (19001-19004), which made TCP load balancers on those ports unreachable. Affected ports, and ports outside the managed range after a manual status edit, get a new port on the first start of the upgraded manager, with one short interruption for those ports. (#664)
- Update Go version to 1.27.3. (#639)

### Release Artifacts

#### Community Edition

For Community Edition, the release artifacts are available on [GitHub Releases](https://github.com/kubermatic/kubelb/releases/tag/v1.6.0).

#### Enterprise Edition

<details>
<summary><b>Docker Images</b></summary>

```bash
# Login to registry
docker login quay.io -u <username> -p <password>

# kubelb manager
docker pull quay.io/kubermatic/kubelb-manager-ee:v1.6.0

# ccm
docker pull quay.io/kubermatic/kubelb-ccm-ee:v1.6.0

# connection-manager
docker pull quay.io/kubermatic/kubelb-connection-manager-ee:v1.6.0
```

</details>

<details>
<summary><b>Helm Charts</b></summary>

```bash
# kubelb-manager
helm pull oci://quay.io/kubermatic/helm-charts/kubelb-manager-ee --version v1.6.0

# kubelb-ccm
helm pull oci://quay.io/kubermatic/helm-charts/kubelb-ccm-ee --version v1.6.0

# kubelb-addons
helm pull oci://quay.io/kubermatic/helm-charts/kubelb-addons --version v0.6.0
```

</details>

<details>
<summary><b>SBOMs</b></summary>

Container image SBOMs are attached as OCI artifacts and attested with cosign.

**Pull SBOM:**

```bash
# Login to registry
oras login quay.io -u <username> -p <password>

## kubelb-manager
SBOM_DIGEST=$(oras discover --format json --artifact-type application/spdx+json \
  quay.io/kubermatic/kubelb-manager-ee:v1.6.0 | jq -r '.referrers[0].digest')
oras pull quay.io/kubermatic/kubelb-manager-ee@${SBOM_DIGEST} --output sbom/

## kubelb-ccm
SBOM_DIGEST=$(oras discover --format json --artifact-type application/spdx+json \
  quay.io/kubermatic/kubelb-ccm-ee:v1.6.0 | jq -r '.referrers[0].digest')
oras pull quay.io/kubermatic/kubelb-ccm-ee@${SBOM_DIGEST} --output sbom/

## kubelb-connection-manager
SBOM_DIGEST=$(oras discover --format json --artifact-type application/spdx+json \
  quay.io/kubermatic/kubelb-connection-manager-ee:v1.6.0 | jq -r '.referrers[0].digest')
oras pull quay.io/kubermatic/kubelb-connection-manager-ee@${SBOM_DIGEST} --output sbom/
```

**Verify SBOM attestation:**

```bash
cosign verify-attestation quay.io/kubermatic/kubelb-manager-ee:v1.6.0 \
  --type spdxjson \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify-attestation quay.io/kubermatic/kubelb-ccm-ee:v1.6.0 \
  --type spdxjson \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify-attestation quay.io/kubermatic/kubelb-connection-manager-ee:v1.6.0 \
  --type spdxjson \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

</details>

<details>
<summary><b>Verify Signatures</b></summary>

**Docker images:**

```bash
cosign verify quay.io/kubermatic/kubelb-manager-ee:v1.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify quay.io/kubermatic/kubelb-ccm-ee:v1.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify quay.io/kubermatic/kubelb-connection-manager-ee:v1.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

**Helm charts:**

```bash
cosign verify quay.io/kubermatic/helm-charts/kubelb-manager-ee:v1.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify quay.io/kubermatic/helm-charts/kubelb-ccm-ee:v1.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com

cosign verify quay.io/kubermatic/helm-charts/kubelb-addons:v0.6.0 \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb/.github/workflows/release.yml@refs/tags/addons-v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

**Release checksums (requires repository access):**

```bash
cosign verify-blob --bundle checksums.txt.sigstore.json checksums.txt \
  --certificate-identity-regexp="^https://github.com/kubermatic/kubelb-ee/.github/workflows/release.yml@refs/tags/v.*" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

</details>

<details>
<summary><b>Tools</b></summary>

- [Cosign](https://github.com/sigstore/cosign) - Container signing
- [ORAS](https://oras.land) - OCI Registry As Storage

</details>

