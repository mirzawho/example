---
name: testgen
description: Use TestGen to create or append native test scaffolds from requirements before implementing test assertions or production code. Use when asked to scaffold tests, define test scenarios, begin test-driven development (TDD), or prepare test-first tasks. Currently supports Go (_test.go files); install a verified local executable beside this skill if TestGen is unavailable.
---

# TestGen

TestGen is a deterministic CLI for generating native test scaffolding from human-readable test names and behavioral descriptions. It does not generate test assertions or production application code.

## 1. Locate TestGen

Resolve the directory containing this `SKILL.md` from the actual loaded skill location. Do not assume the current working directory is the skill directory.

Use the following order:

1. A usable executable named `testgen` (`testgen.exe` on Windows) directly beside this `SKILL.md`.
2. A trusted `testgen` executable already available on `PATH`.
3. Install a verified binary from the official GitHub Releases repository into the directory containing this `SKILL.md`, following the bootstrap procedure below.

Verify a trusted executable with `testgen --version` and `testgen --help` (using its actual path). Check that it supports the requested options. Do not run an untrusted executable merely because it has the correct filename.

Invoke the executable using its resolved absolute path whenever possible. Do not change the project's working directory to the skill directory. No global installation, `sudo`, PATH modification, Go toolchain, or additional testing framework is required to run the distributed binary.

If installation is prohibited, the skill directory is read-only, or the environment has no network access and no suitable executable is available, report the blocker. Do not silently substitute hand-written scaffolding or claim TestGen was used.

## 2. Install a missing executable

### Official release source

- GitHub repository: `mirzawho/testgen`.
- Releases: `https://github.com/mirzawho/testgen/releases`
- Release metadata: `https://api.github.com/repos/mirzawho/testgen/releases/latest`

Use this repository only; do not search for a similarly named executable or download from unofficial mirrors.

If the project specifies an approved release tag, use that tag instead of the latest release. Otherwise, resolve the latest stable GitHub release once, and use its exact tag for both the executable and the checksum manifest. Do not mix assets from different releases. Do not automatically upgrade an existing usable installation.

### Select the binary

Detect the operating system and CPU architecture of the environment in which the agent actually executes shell commands, not the user's browser or remote client.

| OS | CPU architecture | Release asset | Local filename |
|---|---|---|---|
| Linux | x86_64 / amd64 | `testgen-linux-amd64` | `testgen` |
| Linux | aarch64 / arm64 | `testgen-linux-arm64` | `testgen` |
| macOS | x86_64 / amd64 | `testgen-darwin-amd64` | `testgen` |
| macOS | aarch64 / arm64 | `testgen-darwin-arm64` | `testgen` |
| Windows | AMD64 / x64 | `testgen-windows-amd64.exe` | `testgen.exe` |
| Windows | ARM64 | `testgen-windows-arm64.exe` | `testgen.exe` |

If the OS or architecture is unsupported, stop and report it. Do not download an incompatible binary or silently build from source.

### Download and verify

1. Confirm that the skill directory exists and is writable and that network access and tool installation are permitted. Do not bypass sandbox restrictions or approval requirements.
2. Resolve the exact release tag from trusted GitHub release metadata. Reject malformed tags, drafts, and unexpected pre-releases when selecting a stable release.
3. Download the platform-specific asset and `checksums.txt` from that same release into a private temporary directory. Use HTTPS, fail on HTTP errors, and restrict redirects to HTTPS. Check each redirect target against trusted GitHub-controlled release asset hosts before following it; do not forward credentials to redirected hosts. Abort on unexpected hosts.
4. Find the exact asset filename in `checksums.txt`. The release workflow writes `sha256sum` text entries: a 64-character hexadecimal digest, two spaces, then the bare asset filename. Require exactly one valid entry for the selected filename; do not require the other assets to be downloaded.
5. Calculate the SHA-256 digest of the downloaded binary and compare it with the expected digest. On a missing, malformed, ambiguous, or mismatched checksum, abort installation and remove temporary files. Never execute an unverified download.
6. On Linux and macOS, make the verified binary executable (for example, `chmod 0755`). On Windows, preserve the `.exe` extension.
7. Install the verified binary directly beside `SKILL.md` under the local filename in the table above. Do not overwrite an existing file or symlink without authorization. Use a safe, same-filesystem move or an exclusive creation strategy so interrupted installations do not leave a partial executable at the final path.
8. Run the installed executable with `--version` and `--help`. Confirm the reported version corresponds to the selected release and that the required CLI options exist. If verification fails, remove only the newly installed binary and report the failure.
9. Clean up temporary files. Report the installed version and path when relevant.

The expected release URLs are:

```text
https://github.com/mirzawho/testgen/releases/download/<tag>/<asset>
https://github.com/mirzawho/testgen/releases/download/<tag>/checksums.txt
```

Encode the tag as a URL path segment or use the validated asset URL from the selected release metadata, particularly when a tag contains `+`. Use the environment's available HTTP and SHA-256 utilities, such as `curl` and `sha256sum` (Linux), `curl` and `shasum -a 256` (macOS), or `Invoke-WebRequest` and `Get-FileHash -Algorithm SHA256` (Windows PowerShell). GitHub CLI may be used if already available. Do not install additional utilities solely to bootstrap TestGen without authorization.

A checksum downloaded from the same official release detects corruption or mismatch; it is not independent proof of publisher identity. Respect any stronger verification requirements defined by the project, including pinned digests or verified release attestations.

Expected local layout:

```text
<project's skill directory>/testgen/
├── SKILL.md
└── testgen          # Linux/macOS; on Windows: testgen.exe
```

Treat the binary as a local generated dependency. Do not commit it to the user's repository unless explicitly requested. Do not modify `.gitignore` or unrelated project files solely for installation without authorization.

## 3. Identify the target and behavior

Before generating a scaffold:

- Read the project's applicable instructions (`AGENTS.md` or equivalent), relevant requirements, existing tests, and package conventions.
- Identify the actual test file path in the target project. Reuse existing test files when appropriate; do not invent an unrelated package structure.
- Derive test names and descriptions from approved requirements. Preserve the expected behavior; do not invent business rules or silently expand scope.
- Prefer one meaningful, observable behavior per test. Include inputs, expected outcomes, error conditions, and constraints when known.
- Inspect existing tests to avoid duplicate scenarios. Do not modify valid tests merely to make a new scaffold fit.

TestGen infers the language from the file path. The initial release only supports Go. Use `_test.go` files for Go; do not generate Go scaffolds into other file types. If an unsupported language is requested, report the limitation instead of pretending it is supported.

## 4. Use TestGen

Examples below use `testgen` as shorthand for the resolved executable. Run commands from the target project's working directory, or pass the correct absolute target path. Pass names and descriptions as properly escaped, individual arguments; never use `eval` or interpolate untrusted text into executable shell code.

### Create or append a test

```bash
testgen \
  --test "Reject invalid password" \
  --comment "Password must contain at least 8 characters." \
  internal/auth/password_test.go
```

Running the command again with a different test name appends a scaffold to the existing file.

### Explicit language (optional)

```bash
testgen \
  --lang go \
  --test "Reject duplicate email" \
  --comment "Registration must reject an email address that already exists." \
  internal/auth/user_test.go
```

Normally omit `--lang`; use it only when explicit selection is useful. It must agree with the target extension. Available options are `--test`, `--comment`, `--lang`, `--package`, `--dry-run`, `--version`, and `--help`; `--test` and a target path are required for generation.

### Explicit Go package (when necessary)

```bash
testgen \
  --lang go \
  --package auth \
  --test "Reject expired token" \
  internal/auth/token_test.go
```

Prefer automatic package detection when unambiguous. Use `--package` only when the package is known and explicit selection is needed. Never guess between an internal package and an external `_test` package.

### Multiline behavioral description

```bash
testgen \
  --test "Reject duplicate email" \
  --comment 'Given: a registered user with an existing email address.
When: another user attempts to register with the same email address.
Then: registration fails with a duplicate email error.
And: no additional user is persisted.' \
  internal/auth/user_test.go
```

### Preview without writing

```bash
testgen \
  --dry-run \
  --test "Reject invalid password" \
  --comment "Password must contain at least 8 characters." \
  internal/auth/password_test.go
```

Use `--dry-run` when reviewing an uncertain change, inspecting formatting, or when the user requests only a preview. Do not claim files were modified after a dry-run.

### Expected generated scaffold

The exact comment formatting depends on the installed release. A Go scaffold should resemble:

```go
package auth

import "testing"

// TestRejectInvalidPassword describes: Reject invalid password
//
// Password must contain at least 8 characters.
func TestRejectInvalidPassword(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
```

The deliberate failure is a marker for an unfinished test, not evidence that a meaningful behavioral assertion has been tested.

## 5. Verify scaffolding changes

After executing TestGen:

1. Check the command's exit status. A nonzero exit code is a failed generation, even if output was printed.
2. Read the affected file or inspect the diff. Confirm the test name, description, package, imports, and failing placeholder are present and correct.
3. Confirm existing test behavior and unrelated source files are preserved. Formatting-only changes may occur.
4. For multiple scenarios, generate them one at a time and stop on unexpected failures. Do not run concurrent writes to the same test file.
5. If generation fails, inspect the error. Do not remove tests, overwrite files, change packages, or disable safeguards just to force success.

A new scaffold is expected to fail when executed. If a scaffold-only task requests verification and the Go project can build, run a focused test using its actual package and generated identifier:

```bash
go test -count=1 -run '^TestRejectInvalidPassword$' ./internal/auth
```

Check that Go actually discovers and runs the test and that the failure is the intentional `test not implemented` placeholder. A passing command with no matching tests is not verification. A compilation failure is not a verified scaffold execution. Report those conditions separately.

If the project has no Go toolchain or does not yet compile, source generation can still succeed; report that runtime verification was unavailable.

## 6. TDD workflow and task boundaries

Respect the user's assigned scope. Do not treat a request for scaffolding as permission to implement tests or application code.

| Assigned task | Required action | Stop when |
|---|---|---|
| Scaffold tests | Generate named placeholders with TestGen, inspect changes | Scaffolds exist and are verified as far as possible |
| Implement tests | Replace approved placeholders with meaningful assertions | Behavioral RED is verified, or a blocker is reported |
| Implement functionality | Use the approved tests as the behavior contract | The intended tests pass without weakening them |
| Full TDD cycle | Scaffold, implement assertions, verify RED, implement minimal code, verify GREEN, refactor | Requested behavior and regression tests are verified |

For an authorized full TDD cycle:

1. Define the approved behavior.
2. Generate the scaffold with TestGen.
3. Implement meaningful assertions; remove the intentional placeholder.
4. Run the test and verify it fails for the expected behavioral reason. A temporary compile failure may occur while establishing the public API, but is not sufficient evidence of behavioral RED.
5. Implement the minimum production code required by the test.
6. Run the focused tests and verify GREEN.
7. Refactor only as needed while preserving behavior.
8. Run the relevant regression suite, and the complete suite when appropriate and feasible.

If the new assertion passes immediately, investigate whether the behavior already exists or the test is ineffective. Do not manufacture a failure or claim RED was observed.

Never remove or skip tests to obtain a passing suite, weaken approved assertions, hide failures, or introduce unrelated features. Use project-specific verification commands when defined; otherwise, for Go, consider `go test -count=1 ./...` and `go vet ./...` for completed implementation work.

## 7. Report the outcome

Provide a concise, evidence-based report appropriate to the assigned task. Include:

- TestGen version and whether local installation was required, if relevant.
- Target files and generated test identifiers.
- Which approved behaviors were scaffolded.
- Generation, inspection, and test execution results (only for actions actually performed).
- Remaining TODOs, expected scaffold failures, unexpected failures, or blockers.
- The next TDD step, without performing it unless authorized.

Distinguish clearly between `scaffold created`, `assertions implemented`, `behavioral RED verified`, and `GREEN verified`. Never present an intentional placeholder failure as a completed behavioral test.

## 8. Restrictions

- Do not replace TestGen with AI-generated scaffolding without permission.
- Do not generate production code during a scaffold-only task.
- Do not download or execute a binary from an unknown source.
- Do not bypass checksums, permissions, or project security policies.
- Do not modify unrelated files, commit, push, or publish unless authorized.
- Do not invent supported languages, CLI options, installed versions, or test execution results.
