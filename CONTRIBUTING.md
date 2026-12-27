# Contributing

## Adding a provider

A provider is one directory holding a Go module. Start it from the template, at
the repository root:

```sh
go run -C lib/ci . new <name> --machine
```

Use `--machine` when the provider creates a machine that Devsy starts, stops and
deletes. Leave it out when the provider runs workspaces on something that
already exists.

The command writes `<name>/`, adds it to `providers.json`,
`release-please-config.json` and the table in `README.md`, and runs
`go mod tidy`.

### Write the provider

| File | What goes there |
| --- | --- |
| `hack/provider/main.go` | The `provider.yaml` definition: description, options, commands. See [lib/spec](./lib/spec). |
| `cmd/commands.go` | The commands the binary offers. See [lib/cli](./lib/cli). |
| `pkg/provider/driver.go` | Machine providers only: the calls to your cloud. See [lib/machine](./lib/machine). |
| `README.md` | What the user needs, and the options. |

Keep logging, signals, exit codes and the machine lifecycle in the shared
libraries. [aws](./aws/pkg/aws/driver.go) is the reference machine driver, and
[hetzner](./hetzner) is a small complete one with a fake API for its tests.

For a machine driver, add `machinetest.Conformance` tests against a simulator or
a fake of the cloud API, as [lib/machine](./lib/machine) describes.

After changing the definition, update the reviewed copy of `provider.yaml`:

```sh
go test ./hack/provider -update
```

### Try it with Devsy

In the provider directory, with [GoReleaser](https://goreleaser.com) installed:

```sh
goreleaser release --snapshot --clean
PROJECT_ROOT="$PWD/dist" go run ./hack/provider/main.go 0.0.1 >dist/provider.yaml
devsy provider add ./dist/provider.yaml
```

`PROJECT_ROOT` makes `provider.yaml` point at the binaries you just built
instead of a release. After a rebuild, run the first two commands again and then
`devsy provider set-source <name>`. Delete the provider when you are done.

### Check it

```sh
go test ./...
go run -C ../lib/ci . check-index
```

CI finds the new directory by its `go.mod` and builds, tests and lints it. No
workflow change is needed.

### Release it

A maintainer does these once, before merging:

1. Create the public repository `devsy-org/devsy-provider-<name>`. Releases are
   published there, and Devsy installs and updates the provider from it.
2. Give the Devsy GitHub App access to that repository.

Then merge the pull request with a `feat(<name>):` title. `devsy provider add
<name>` is listed from that moment and works once the release is published, so
merge the release pull request's run through to the end. See
[Releases](./README.md#releases).

## Changing shared code

A change under `lib/` runs every provider's CI. Run the tests of the module you
changed, and of one provider that uses it.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org). `feat:` and
`fix:` publish a new version of every provider the commit touches, so use
`refactor:`, `docs:`, `test:`, `ci:` or `chore:` for changes users should not
receive as an update.
