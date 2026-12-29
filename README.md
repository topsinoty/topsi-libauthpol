# topsi-libauthpol

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the policy library: it decides whether a set of rules allows an action. It is joined into the component that uses it.

It is a WebAssembly component that provides `os.policy#Policy@0.5.0`. Those contracts are all it shares with the system: it knows neither which module provides what it calls nor which language that module is written in, and any component that provides the same contracts can take its place.

The contracts it brings are written in `policy.smithy`. `wit/` holds the contracts it uses in the form a component is built from, generated from the contracts' Smithy files.

- `mise run check` generates the bindings, then vets, lints and tests.
- `mise run release` also builds the component and collects `dist/module.tar.gz`. A tag `v<version>` publishes that file as a GitHub release.
