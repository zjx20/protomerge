# protomerge

> [!WARNING]
> **Internal Tool – Minimal Support**
> This project is developed for internal use only.
> It is not actively supported, maintained, or guaranteed to be stable for external use.
>
> * **Versioning:** No semantic versioning, changes may be breaking without notice.
> * **Support:** Minimal to none. If it breaks, you keep both pieces.
> * **Compatibility:** May only work for our internal protobuf structure.
> * **Legacy Mode:** Supported, but frozen.

## Overview

**protomerge** merges multiple partial Protocol Buffers (`.partial.proto`) files into a single `.proto` file.
It’s meant for splitting large `.proto` definitions into smaller chunks for internal maintainability, **not** for general-purpose protobuf processing.

By default, `protomerge` looks for `.partial.proto` files.
A legacy mode (`--legacy-fragment`) exists for older `.fragment.proto` naming, but it is deprecated.

## Features

* Merge **top-level** `message`, `enum`, and `service`/`rpc` definitions into one `.proto` file.
* Optionally unify multiple service definitions into a single service.
* Automatically sets `package` and `go_package` options.
* Supports output minification.

## Installation

```bash
go install gitlab.com/judica-app/protomerge/cmd/protomerge@latest
```

## Usage

```bash
protomerge \
  --input ./protos \
  --output merged.proto \
  --package mypackage \
  --go_package "github.com/example/project/mypackage" \
  --unify \
  --service MyUnifiedService
```

## CLI Flags

* `--input` **(required)**
  Directory containing `.partial.proto` files to merge.
  *(With `--legacy-fragment`, looks for `.fragment.proto` files instead.)*

* `--output` *(default: `output.proto`)*
  Output `.proto` file path.

* `--package` *(default: `main`)*
  Protobuf `package` name for the generated file.

* `--go_package` *(optional)*
  Go `option go_package` string for the generated file.

* `--minify` *(default: `false`)*
  Minify the generated protobuf file.

* `--unify` *(default: `false`)*
  Unify all service definitions into one service in the output file.
  If `--service` is **not** used, defaults to the first service encountered.

* `--service` *(optional)*
  Service name to use when `--unify` is enabled.

* `--legacy-fragment` *(default: `false`)*
  Enable legacy behaviour of pulling in `.fragment.proto` files.
  **Deprecated:** No new features will be added in legacy mode.

> [!WARNING]
> --legacy-fragment is deprecated and not recommended for new projects.
> Support will remain for compatibility, but only `.partial.proto` will receive updates.

## How Parsing Works

The parser is intentionally simple and assumes well-formed protobuf:

* Only **top-level** `message`, `enum`, and `rpc` declarations are merged.
* Nested messages/enums are **ignored**.
* Braces inside strings or comments are **not** accounted for, malformed formatting may break parsing.

## Example

**`user.partial.proto`**

```proto
message User {
  string id = 1;
  string name = 2;
}
```

**`account.partial.proto`**

```proto
message Account {
  string id = 1;
  string owner_id = 2;
}
```

Run:

```bash
protomerge --input ./proto --output combined.proto --package example
```

Produces:

```proto
syntax = "proto3";

package example;

message User {
  string id = 1;
  string name = 2;
}

message Account {
  string id = 1;
  string owner_id = 2;
}
```

## License

MIT - but again, **internal tool**. Use outside our environment at your own risk.
