# protomerge

> \[!WARNING]
> **Toy Project – Minimal Guarantees**
> This is a personal experiment / hobby tool. It’s not polished, not officially supported, and may change or break without notice.
>
> * **Versioning:** No promises of semantic versioning—breaking changes may appear at any time.
> * **Support:** Basically none. If it breaks, you keep both pieces.
> * **Compatibility:** Only tested against my own protobuf structure, so YMMV.
> * **Legacy Mode:** Exists, but frozen in time.

## Why I made this

I had a bunch of really big `.proto` files that were painful to manage, so I hacked together this tool to split them into smaller pieces and stitch them back together when needed. It works well enough for my setup, but it’s definitely more of a “for fun / scratch-my-own-itch” project than a serious library.

## Overview

**protomerge** is a small Go tool that merges multiple partial Protocol Buffers (`.partial.proto`) files into one `.proto` file.

By default it looks for `.partial.proto` files. There’s also a legacy flag (`--legacy-fragment`) for older `.fragment.proto` files, but that’s deprecated and won’t see updates.

## Features

* Merge **top-level** `message`, `enum`, and `service`/`rpc` definitions into one `.proto`.
* Can unify multiple services into a single service.
* Automatically sets `package` and `go_package`.
* Optional minification.

## Installation

```bash
go install gitlab.com/its-astro/protomerge/cmd/protomerge@latest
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
  Directory with `.partial.proto` files.
  *(With `--legacy-fragment`, looks for `.fragment.proto` instead.)*

* `--output` *(default: `output.proto`)*
  Path to the generated `.proto` file.

* `--package` *(default: `main`)*
  The `package` name in the output.

* `--go_package` *(optional)*
  Sets the `option go_package` string.

* `--minify` *(default: `false`)*
  Compresses the output for minimal size.

* `--unify` *(default: `false`)*
  Combine all services into one. Defaults to the first service if `--service` is not set.

* `--service` *(optional)*
  Name of the unified service when `--unify` is on.

* `--legacy-fragment` *(default: `false`)*
  Use old `.fragment.proto` naming.
  **Deprecated:** Frozen, no new features.

> \[!WARNING]
> `--legacy-fragment` is just here for backwards compatibility. Please don’t use it for new stuff.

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

MIT – but remember, this is a **toy project**. Use it at your own risk.
