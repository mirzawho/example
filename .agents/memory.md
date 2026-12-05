# Shared project memory

- Historical observation at initial inspection on 2026-12-05: the local Git repository had an unborn branch and no commits; `origin` points to `https://github.com/mirzawho/example.git`. At that time GitHub metadata reported `private: false`, `has_issues: true`; `git ls-remote --heads origin` and `gh issue list --repo mirzawho/example --state all` returned no branches and no issues. The account had admin and push permissions. Later, the empty baseline commit 195711e was created, the user authorized use of the public repository, main was initialized, and issues #1–#9 were created.
- Historical constraint (superseded): the earlier request prohibited public publication; the user subsequently explicitly authorized use of public `mirzawho/example`.
- Verified: an independent project-management subagent was created; its model and reasoning effort were not independently verified. Profiles alone do not prove execution.
- Bootstrap is associated with [issue #1](https://github.com/mirzawho/example/issues/1). Engineering Foundation is not complete until required verification, review and PR workflow are resolved.
- Verified locally: Go 1.27.3 darwin/arm64; Graphify is on PATH. The official TestGen v0.1.0 macOS ARM64 release was checked against its release SHA-256 manifest and executed. Senior generated a temporary scaffold and observed its intentional placeholder failure; that is not behavioral RED. The official skill and verified binary are installed locally under `.agents/skills/testgen/`; the binary is excluded from Git locally.
- The Project Management Agent explicitly read AGENTS.md, its SOUL, and task lifecycle protocol and reported the next step from those files; this verifies explicit instruction delivery for that session, not automatic profile loading by the harness.

- User decision 2026-12-05: explicitly authorized work on the existing public repository mirzawho/example, superseding the earlier no-publication constraint for this repository.
