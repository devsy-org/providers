# Azure Provider for Devsy

## Getting started

The provider is available for auto-installation using

```sh
devsy provider add azure
devsy provider use azure
```

Follow the on-screen instructions to complete the setup.

Needed variables will be:

- AZURE_SUBSCRIPTION_ID
- RESOURCE_GROUP
- REGION

Authentication is obtained using Azure's Default Credential authenticator, which uses
the CLI tool, the environment, or certificates. See
[the Azure CLI auth docs](https://learn.microsoft.com/en-us/cli/azure/authenticate-azure-cli)
for setup options.

### Required permissions

The identity running `devsy workspace up` needs to provision the VM, its
networking resources, and a role assignment that lets the VM stop itself
when the inactivity timer fires. The simplest setup is **Owner** (or
**Contributor** + **User Access Administrator**) on the target resource
group. Specifically the provider needs:

- `Microsoft.Compute/virtualMachines/*` (VM lifecycle)
- `Microsoft.Network/*` (vnet, subnet, NSG, public IP, NIC)
- `Microsoft.Authorization/roleAssignments/write` — used once per VM to
  grant the VM's system-assigned managed identity the **Virtual Machine
  Contributor** role scoped to itself, so `${AZURE_PROVIDER} stop`
  invoked from inside the VM can deallocate.

### Creating your first devsy env with azure

After the initial setup, just use:

```sh
devsy workspace up .
```

You'll need to wait for the machine and environment setup.

### Customize the VM Instance

This provider has the following options:

| NAME                  | REQUIRED | DESCRIPTION                              | DEFAULT                                                      |
| --------------------- | -------- | ---------------------------------------- | ------------------------------------------------------------ |
| AZURE_SUBSCRIPTION_ID | true     | The azure subscription id                |                                                              |
| RESOURCE_GROUP  | true     | The azure resource group name            |                                                              |
| REGION          | true     | The azure region to use                  |                                                              |
| INSTANCE_SIZE   | false    | The machine type to use.                 | Standard_D4s_v3                                              |
| IMAGE           | false    | The disk image to use.                   | Canonical:0001-com-ubuntu-server-jammy:22_04-lts-gen2:latest |
| DISK_SIZE       | false    | The disk size in GB.                     | 40                                                           |
| DISK_TYPE       | false    | The disk type to use.                    | StandardSSD_LRS                                              |
| CUSTOM_DATA     | false    | Cloud-init file or base64-encoded string |                                                              |
| TAGS            | false    | Comma-separated `key=value` tags         |                                                              |

Options can be set in `env` or via the CLI:

```sh
devsy provider set-options -o IMAGE=Vendor:Offer:SKU:Version
```

## Logging

Provider diagnostics are written to stderr as JSON by default. `DEVSY_LOG_LEVEL` selects `error`, `warn`, `info`, `debug`, or `trace`. The standalone default is `info`. Devsy passes its effective log level to the provider. When `DEVSY_LOG_LEVEL` is unset, `DEVSY_DEBUG=true` selects `debug`.

`DEVSY_LOG_FORMAT` accepts `json`, `text`, `plain`, `logfmt`, or `auto`. The `auto` format selects JSON for provider output. Command output and provider protocol data remain on their established streams.

## Local Development

To build and test the provider locally, install [mise](https://mise.jdx.dev/) and run `mise install && mise run build:provider:dev`. The provider file is created in `./dist/provider.yaml`.
