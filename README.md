# go-octomirror

A CLI tool built with Go that uses the GitHub Go SDK.

## Installation

```bash
go install github.com/carbonhub/go-octomirror@latest
```

## Usage

```bash
go-octomirror --help
```

### List Organizations

List all organizations accessible by the GitHub App installation in either the source or destination environment:

```bash
# List organizations in source environment
./go-octomirror list-orgs --env src

# List organizations in destination environment
./go-octomirror list-orgs --env dest
```

Required configuration (via flags or environment variables):
- `--src-api-url` (or `SRC_API_URL`): Source GitHub API base URL
- `--src-app-id` (or `SRC_APP_ID`): Source GitHub App ID
- `--src-installation-id` (or `SRC_INSTALLATION_ID`): Source GitHub App Installation ID
- `--src-private-key-path` (or `SRC_PRIVATE_KEY_PATH`): Path to source GitHub App private key file

Same configuration is needed for `dest` environment with `--dest-*` flags or `DEST_*` environment variables.

## Development

### Prerequisites

- Go 1.24 or higher

### Get dependencies
```bash
go get github.com/carbonhub/go-octomirror/cmd
```

### Building

```bash
go build -o go-octomirror
```

### Running

```bash
./go-octomirror
```
