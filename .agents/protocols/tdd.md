# Small TDD cycles

1. Senior reads the issue and approved contracts, designs a small behavior and scenarios, generates scaffold with the official TestGen skill, creates a handoff and commits it. Senior does not implement product code or test assertions. If TestGen cannot run, record the blocker rather than misrepresenting a manual scaffold.
2. Test agent fills assertions and fixtures, runs the test, records the command and actual behavioral failure, updates the handoff and commits. A compile error, missing dependency, undiscovered test or scaffold placeholder alone is not behavioral RED. Senior checks and approves RED.
3. Senior hands off approved tests to developer. Developer makes the simplest in-scope implementation without deleting, skipping or weakening approved tests, runs tests, records evidence and commits.
4. Test agent independently reruns approved tests without editing them. Investigate failures; a test correction requires senior approval and a product-behavior change requires human approval.
5. Developer performs necessary refactoring and reruns tests. Senior and independent reviewer inspect the result; PM coordinates PR and merge only after required checks and approvals. Preserve evidence and meaningful handoff commits.
