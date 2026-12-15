# Provider Logfire

`provider-upjet-logfire` is a [Crossplane](https://crossplane.io/) provider for the
Logfire API, generated with [Upjet](https://github.com/crossplane/upjet).

The current provider surface is intentionally small:

- `Alert`
- `Channel`
- `Dashboard`
- `Endpoint`
- `Project`
- `ProjectSpendingLimits`
- `ReadToken`
- `SpendingLimits`
- `TrustPolicy`
- `WriteToken`

The package bundles `terraform-provider-logfire` v0.4.1. The embedded Terraform
provider makes the API calls and verifies the Logfire TLS certificate, so its
release version and Go toolchain matter. `make verify-native-provider` checks the
minimum Go version.

## Install

Published provider packages are installed from GitHub Container Registry:

`ghcr.io/pydantic/provider-upjet-logfire`

For complete examples, see:

- `examples/install.yaml`
- `examples/cluster/providerconfig/providerconfig.yaml`
- `examples/cluster/smoke/project.yaml`
- `examples/cluster/smoke/writetoken.yaml`

Per-resource generated reference examples are under `examples-generated/` for all
supported resources.

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-upjet-logfire
spec:
  package: ghcr.io/pydantic/provider-upjet-logfire:v0.3.0
```

## Credentials

The provider expects credentials as JSON with:

- `api_key`
- optional `base_url`
- optional `organization`

Example secret payload:

```json
{
  "api_key": "pylf_v2_...",
  "base_url": "https://logfire.example.com"
}
```

Use an organization API key that is not bound to one project. A key bound to a
project can create other projects but cannot read them, so a new `Project` never
becomes ready. The key needs the scopes of the kinds you manage, as listed in the
`terraform-provider-logfire` documentation.

On a self-hosted instance running Logfire v2026-06-25.01 or newer,
`organization` lets one instance-admin API key act in the named organization.
(`TrustPolicy` requires a direct organization or project API key rather than an
exchanged token, so do not use `organization` with `TrustPolicy`.)
Point each organization's resources at their own `ProviderConfig`. That includes
tokens, alerts, and the other resources inside a project, which use their own
`ProviderConfig` and not their project's. A `Project` can also set
`organization` itself, so any `Project` allowed to use an instance-admin
`ProviderConfig` can create projects in any organization.

Each Terraform run through an organization exchanges the key for a short-lived
token. Logfire allows 20 exchanges a minute and 100 an hour from one IP address,
and every resource runs Terraform at least once per poll, which is every 10
minutes by default. Keep such a `ProviderConfig` to about a dozen resources, or
use an organization-wide key from each organization instead.

Changing a `ProviderConfig`'s `organization` does not move the resources that use
it. The provider looks for them in the new organization and creates again any
that it does not find there. A `SpendingLimits` resource has the same ID in every
organization, so it writes its limits over those of the new organization, and
deleting it then clears them. A `Project` created in a named organization stays
in it.

## Tokens

A read or write token value is returned only at creation. The provider keeps it
out of the resource status and writes it to the connection secret named by
`spec.writeConnectionSecretToRef`. The secret key is `attribute.token`.

```yaml
apiVersion: token.logfire.pydantic.dev/v1alpha1
kind: WriteToken
metadata:
  name: example
spec:
  writeConnectionSecretToRef:
    name: example-write-token
    namespace: crossplane-system
  forProvider:
    projectIdRef:
      name: example
```

If `writeConnectionSecretToRef` is omitted, or the secret is deleted later, the
token cannot be read again. Delete the resource and create it again to mint a new
token.

## Lifecycle

Resources follow Terraform's semantics, with these points to know:

- Removing an optional field from the spec clears it in Logfire, or fails if the
  object needs it, such as a webhook channel's `url`. A token's
  `expiresAt` and a `TrustPolicy`'s `projectId` keep their current value
  instead. A field with a Logfire default,
  such as `active` or `visibility`, keeps a non-default value but returns to the
  default from `false`, so set such a field rather than removing it.
- The first reconcile of an imported object clears any optional value the spec
  leaves out, such as a description or a spending limit window. To import without
  changing the object, create the resource with `managementPolicies: ["Observe"]`
  and the `crossplane.io/external-name` annotation set to its Terraform import ID,
  such as `<project_id>/<alert_id>` for an alert. The
  `terraform-provider-logfire` documentation lists the import ID of each
  resource. Once the resource is ready, the annotation holds the object's ID.
  Copy the values from `status.atProvider` into `spec.forProvider`, then remove
  `managementPolicies`. Status leaves out channel credentials and masks a
  webhook URL, so add the channel's real `url` and its `authKeySecretRef` or
  `routingKeySecretRef`. Read and write tokens cannot be imported. To import a
  project from another organization, use a `ProviderConfig` whose
  `organization` names it, because the provider reads a `Project`'s own
  `organization` only after it has observed the project.
- A `SpendingLimits` or `ProjectSpendingLimits` resource owns all three windows.
  A window it leaves out has no limit, and deleting the resource removes every
  limit.
- Changing a field that Terraform can only change by replacing the object is
  refused: a dashboard or endpoint `slug`, a `projectId`, a token `expiresAt`,
  or a project `organization` that names another existing organization.
  The resource reports `Synced=False` with a `prevent_destroy` error. Delete the
  resource and create it with the new value instead.

Delete a project's resources before the project. Logfire answers a deleted
project with the same 403 as a project the key cannot reach, so an alert,
dashboard, token, or `ProjectSpendingLimits` whose project is gone can be neither
observed nor deleted. A `ClusterUsage` keeps the project until the resources that
use it are gone:

```yaml
apiVersion: protection.crossplane.io/v1beta1
kind: ClusterUsage
metadata:
  name: example-alert-uses-project
spec:
  replayDeletion: true
  of:
    apiVersion: project.logfire.pydantic.dev/v1alpha1
    kind: Project
    resourceRef:
      name: example
  by:
    apiVersion: alert.logfire.pydantic.dev/v1alpha1
    kind: Alert
    resourceRef:
      name: example
```

If a resource is already stuck after its project was deleted, confirm the
project is gone and remove the resource's finalizer.

## Developing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the provider update workflow,
including generated docs and schema rules and the `.work/pydantic/logfire` cache
pitfall.

Generate code:

```console
make generate
```

Run the repo checks that gate CI:

```console
go test ./...
make check-examples
make verify-native-provider
make check-diff
```

Build and run the provider in a local Crossplane control plane:

```console
make local-deploy
```

Run end-to-end tests against a real Logfire account by providing the credentials
payload expected by `cluster/test/setup.sh`:

```console
UPTEST_EXAMPLE_LIST=examples/cluster/smoke/project.yaml \
UPTEST_CLOUD_CREDENTIALS='{"api_key":"pylf_v2_..."}' \
make uptest
```

The `End to End Testing` workflow needs the `UPTEST_CLOUD_CREDENTIALS` repository
secret. It uses an issue comment that starts with `/test-examples` and lists the
example paths.
