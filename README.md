# ProtoMerge

A Go tool that merges multiple Protocol Buffers (`.proto`) files into consolidated files, automatically handling imports and grouping by package and syntax version.

> **Note:** This project is forked from [gitlab.com/its-astro/protomerge](https://gitlab.com/its-astro/protomerge) and has been significantly modified to support merging all `.proto` files with automatic package/syntax grouping and smart import handling.

## Features

- **Automatic Grouping**: Groups `.proto` files by `package` and `syntax` (proto2/proto3), generating separate merged files for each combination
- **Smart Import Handling**: Automatically removes internal imports (files being merged together) while preserving external imports
- **Comment Preservation**: Retains comments associated with messages, enums, and services
- **Deduplication**: Prevents duplicate messages, enums, and imports in the merged output
- **Service Unification**: Optionally combines multiple services into a single unified service
- **Optional Minification**: Compress output for minimal file size

## Installation

```bash
go install github.com/zjx20/protomerge/cmd/protomerge@latest
```

Or build from source:

```bash
git clone https://github.com/zjx20/protomerge.git
cd protomerge
go build ./cmd/protomerge/
```

## Usage

### Basic Usage

```bash
# Merge all .proto files in a directory
protomerge --input ./protos --output ./merged

# Only process files with a specific package
protomerge --input ./protos --output ./merged --filter-package mypackage.v1

# Only process proto3 files
protomerge --input ./protos --output ./merged --filter-syntax proto3
```

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--input` | *(required)* | Directory containing `.proto` files to merge |
| `--output` | `output` | Output directory for merged proto files |
| `--minify` | `false` | Minify the generated proto files |
| `--unify` | `false` | Unify all services into a single service |
| `--service` | *(auto)* | Service name when using `--unify` (defaults to first found) |
| `--filter-package` | *(none)* | Only process files with this package name |
| `--filter-syntax` | *(none)* | Only process files with this syntax (`proto2` or `proto3`) |

## How It Works

1. **Scan**: Recursively scans the input directory for all `.proto` files
2. **Parse**: Extracts `syntax`, `package`, `imports`, `messages`, `enums`, and `services` from each file
3. **Group**: Groups files by `package` + `syntax` combination
4. **Filter Imports**: For each group, removes imports that reference files within the same group (since they'll be merged)
5. **Merge**: Combines all definitions from files in each group
6. **Output**: Generates one merged `.proto` file per group

### Output Naming

Output files are named using the pattern: `{package}_{syntax}.proto`

For example:
- `warp_multi_agent_v1_proto3.proto`
- `google_protobuf_proto3.proto`
- `mypackage_proto2.proto`

## Example

### Input Files

**`protos/user.proto`**
```proto
syntax = "proto3";
package example.v1;

import "protos/common.proto";
import "google/protobuf/timestamp.proto";

// User represents a user in the system.
message User {
  string id = 1;
  string name = 2;
  .example.v1.Status status = 3;
  .google.protobuf.Timestamp created_at = 4;
}
```

**`protos/common.proto`**
```proto
syntax = "proto3";
package example.v1;

enum Status {
  UNKNOWN = 0;
  ACTIVE = 1;
  INACTIVE = 2;
}
```

### Command

```bash
protomerge --input ./protos --output ./merged
```

### Output

**`merged/example_v1_proto3.proto`**
```proto
syntax = "proto3";

package example.v1;

import "google/protobuf/timestamp.proto";

// User represents a user in the system.
message User {
  string id = 1;
  string name = 2;
  .example.v1.Status status = 3;
  .google.protobuf.Timestamp created_at = 4;
}

enum Status {
  UNKNOWN = 0;
  ACTIVE = 1;
  INACTIVE = 2;
}
```

Notice that:
- The import for `protos/common.proto` is removed (merged into the same file)
- The import for `google/protobuf/timestamp.proto` is preserved (external package)
- Comments are preserved

## Use Cases

- **Monorepo Proto Management**: Merge scattered proto definitions into consolidated files
- **Code Generation**: Create single-file proto definitions for easier code generation
- **Distribution**: Package proto definitions for external consumption
- **Migration**: Consolidate legacy proto files with complex import structures

## Acknowledgments

This project is based on [protomerge](https://gitlab.com/its-astro/protomerge) by [Judica](https://gitlab.com/its-astro). The original tool was designed to merge `.partial.proto` fragment files. This fork extends the functionality to support merging all `.proto` files with automatic package/syntax grouping.

## License

MIT
