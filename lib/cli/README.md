# cli

The command line shared by providers: logging from `DEVSY_LOG_LEVEL`,
`DEVSY_LOG_FORMAT` and `DEVSY_DEBUG`, signals and exit codes.

```go
func Execute() {
	cli.Execute(cli.Root("example", commands()...))
}
```

`cli.MachineCommands` gives a machine provider `create`, `delete`, `start`,
`stop` and `status` on a [lib/machine](../machine) engine. `cli.Command` makes
any other command.

`cli.ExecuteWithoutSignals` is for providers whose commands do not stop when
their context is cancelled, so that an interrupt still ends the process.
