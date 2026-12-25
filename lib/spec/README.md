# spec

The shared description of a `provider.yaml`. Each provider defines its options in
`<provider>/hack/provider/main.go`; this package adds the name, version, download
paths and checksums and writes the file.

The generated file for each provider is kept in
`<provider>/hack/provider/testdata/provider.yaml`, with placeholder checksums, so
a change to it shows in review. After changing a definition, run in the provider
directory:

```sh
go test ./hack/provider -update
```
