# Contributing to NACHT

Use the Go 1.26.12 release toolchain. From the repository root, run `go test ./... -count=1` and
`go vet ./...`. On Windows, run `./scripts/build.ps1` to build the portable
executable. The Windows race detector requires CGO and a supported MinGW-w64 C
toolchain. See the [build guide](docs/BUILD.md) and
[development guide](docs/DEVELOPMENT.md).

For a bug report, include the NACHT version, Windows version, exact command or
dashboard actions, expected result, and a short sanitized excerpt when useful.
Remove hostnames, file paths, network identifiers, serials, and other private
details before posting. Use the private channel for security issues.
[Security policy](SECURITY.md)

Open a focused pull request with the observable behavior change and the tests
used to verify it. Use Autonomous Core for discovery and fallback, keep provider
calls bounded, preserve partial results and local read-only inspection, and
maintain the supported report and configuration formats.
[Architecture](docs/ARCHITECTURE.md)

Submit work you have permission to contribute under GPL-3.0-only. If a change
includes third-party material, preserve its original notices and document its
source, license, and redistribution obligations.
[License](LICENSE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
