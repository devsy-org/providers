# ci

The repository's CI and release steps, run by the workflows. Run these from
the repository root:

```sh
go run -C lib/ci . new example --machine
go run -C lib/ci . check-index
go run -C lib/ci . changed origin/main
DRY_RUN=true go run -C lib/ci . publish ssh 1.2.3
```

`publish` needs `goreleaser` and `gh`, and `DRY_RUN=true` builds without
uploading.
