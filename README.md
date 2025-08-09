# ProtoMerge

> [!warning]
> ProtoMerge does **not** follow semver, breaking changes will happen without prior warning.

**ProtoMerge** is a lightweight CLI tool written in Go for merging multiple Protobuf fragment files into a single consolidated `.proto` file.
It is designed to simplify and automate the combination of partial protobuf service definitions, messages, enums, and RPCs from scattered fragment files.

ProtoMerge is used internally at [Judica](https://judica.app) to generate unified protobuf files from modular fragments across projects.

> [!caution]
> ProtoMerge is experimental and may lack comprehensive validation or advanced protobuf features.

## Features

* 🔀 Merge multiple `.fragment.proto` files into a single `.proto` output
* 🧱 Extract and combine `service`, `message`, `enum`, and `rpc` blocks
* ⚙️ Configurable package name and Go package option for the generated file
* 📁 Recursively processes input directories for fragments
* 🧹 Minifies the output by removing unnecessary whitespace and comments (optional)
* 💡 Lightweight and minimal dependencies (pure Go)

## Install

```bash
go install gitlab.com/judica-app/protomerge/cmd/protomerge@latest
```

## Usage

> [!note]
> ProtoMerge is a CLI tool designed for local invocation or automation in build pipelines.

```bash
protomerge --input path/to/fragments --output merged/output.proto --package mypackage --go_package github.com/myorg/mypkg
```

### CLI Flags

* `--input` (required) - directory containing `.fragment.proto` files to merge
* `--output` - output `.proto` file path (default: `output.proto`)
* `--package` - protobuf package name for the generated file (default: `main`)
* `--go_package` - optional Go package option string for the generated file
* `--minify` - whether to minify the generated protobuf file (default: `false`)
* `--unify` - unify the service definitions into one service in the output file, when `--service` is not used this defaults to the name of the first service protomerge encounters while processing the input. (default: `false`)
* `--service` - name of the service to be generated when `--unify` is used.

---

### Example

Given a folder of protobuf fragment files:

```
fragments/
├── user.fragment.proto
├── auth.fragment.proto
└── common.fragment.proto
```

Running:

```bash
protomerge --input fragments --output proto/merged.proto --package judica.api --go_package github.com/judica/api/proto
```

Produces a single `merged.proto` file that combines imports, messages, enums, and RPC service definitions,
**and minifies the output by removing unnecessary whitespace and comments.**

---

## License

This project is licensed under the **BSD-3-Clause license**.
You are free to use, modify, and distribute the software under the terms of the BSD-3-Clause license.

See [`LICENSE`](./LICENSE) for full details.

## Contact

Questions? Reach out to [opensource@judica.app](mailto:opensource@judica.app).
