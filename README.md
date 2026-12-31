# topsi-libauthpol

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the policy service: it decides whether a set of rules allows an action. It runs as a process of its own, and the services that decide through it call it.

It provides `os.policy#Policy@0.6.0`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

- `contracts/` holds the Smithy file of every contract it uses. It owns `policy.smithy`; the others are copies of the released versions, which never change.
- `manifest.toml` names it and says which of them it provides.
- `bindings/` is Go generated from `contracts/` by `scripts/contracts/bind.py` in the system's repository.

Go and [TinyGo](https://tinygo.org) are all it takes:

```sh
go test ./...
tinygo build -target=wasm-unknown -gc=conservative -no-debug -opt=z -o module.wasm .
```

A tag `v<version>` publishes the result as a release, and the system's build packs it like any other module.
