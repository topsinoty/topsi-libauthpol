# topsi-libauthpol

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the policy service: it decides whether a set of rules allows an action. It runs as a process of its own, and the services that decide through it call it.

It provides `os.policy#Policy`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says which contracts it calls and serves, what it needs, and its limits.
- `contracts/` holds the contracts it owns: `policy.smithy`. A tag publishes them, so other modules can call them.
- `bindings/` is Go generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.

Once, to say where the contracts come from:

```sh
oscli system https://topsinoty.com/assets/system
oscli remote add host https://topsinoty.com/assets/system
```

Then:

```sh
oscli sync
go generate
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o module.wasm .
oscli pack module.wasm
```

`oscli pack` writes `artifact.wasm`. A tag `v<version>` publishes it as a release, and publishes the contracts it owns.
