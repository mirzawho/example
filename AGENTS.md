# Agent instructions

Read `docs/product.md` and `docs/architecture.md` for product and interface decisions, and `docs/testing.md` for validation. The user's request and source PDF remain authoritative. Read `.agents/protocols/` and your `.agents/profiles/<role>/SOUL.md` before accepting a task; the coordinator must explicitly supply these paths to each independent agent, because a file's presence alone does not ensure it was loaded. Read the applicable handoff and `.agents/memory.md`; verify their claims against Git and test evidence.

Work within the assigned issue and branch. Use small TDD cycles, actual handoffs, independent review, and no direct changes to main. The user explicitly authorized publishing this project to the existing public GitHub repository mirzawho/example. Record facts, uncertainty, and blockers honestly; never store secrets in project files. Follow KISS and avoid unrelated changes.
