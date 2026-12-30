# machine

The lifecycle engine shared by machine providers. A provider implements `Driver` for its cloud and the engine decides the rest: what a second create does, what delete removes, how long to wait, and how to clean up when a create fails or is interrupted.

## Rules

- `create` and `delete` on one machine folder run one at a time; the second waits, using `MACHINE_FOLDER/engine.lock`.
- `create` looks first. A machine this machine folder created is reused and started if needed. A machine with the same name that it did not create is refused, never adopted or replaced. A new one is recorded step by step in `MACHINE_FOLDER/engine-state.json`; on failure, timeout or a signal, everything recorded is removed again.
- `delete` removes what `Find` returns for the machine, every recorded resource, and anything `Strays` reports. Nothing found is success. With more than one instance, or more than one loose resource of a kind, and no record saying they are all this machine's, it leaves them alone and names them.
- `stop` and `start` fail when there is no machine. They do not repeat a power operation if the machine is already in the requested state. A driver can implement `WaitForResume(context.Context, Instance) error` to check guest readiness after `start` or when `create` reuses a machine. Each retry checks again under the same operation deadline. Fresh creation and `NoWait` skip this check.
- `status` is the newest instance that is not being deleted. A failed lookup is an error, never `NotFound`.
- The engine deletes only what `Find` returned for this machine or what its own state file recorded.

## Writing a driver

Implement `Find`, `Create`, `Start`, `Stop` and `Delete`. When the cloud rejects a create because the name is taken and nothing was made, return an error wrapping `ErrExists`, so that nothing is removed. In `Create`, call `tx.Record` as soon as the cloud confirms each resource, including the instance itself with `KindInstance`. Add `DeleteResource` for resources that are not instances, `Strays` for resources that can exist without an instance, and `List` to report every machine that carries the provider's marker. `aws/pkg/aws/driver.go` is the reference.

Run the provider's commands through `machine.Shell` so signals and exit codes behave the same everywhere.

## Testing a driver

`machinetest.Conformance` runs the lifecycle checks against a simulator. The harness supplies an engine, a list of everything billable in the simulator, and optional fault injection. `machinetest.CommandConformance` checks stdin, stdout, stderr and the exit code of `command`. `machinetest.Cloud` is an in-memory cloud used by the engine's own tests.

```sh
go test -race ./...
```

A driver for a cloud where two computers can reach the same names implements `Marker`. The engine then gives each create attempt a token (`tx.Attempt()`), the driver stores it on what it makes and reports it as `Instance.Attempt`, and `Delete` and `DeleteResource` return `ErrNotMine` for anything that carries another mark. Such things are left in the cloud and named in a warning.
