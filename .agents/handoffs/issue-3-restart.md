# Issue 3: task persistence across process restart

## From / To
Senior to Test Agent, then Senior review; Developer only if actual behavior fails.

## Scenario
`TestTaskChangesSurviveProcessRestart` uses sequential child processes and the actual Task SDK and Store. Writer creates a task and edits text/status, then exits. Reader starts as a fresh process, calls Get to verify persisted text, completed and timestamps, creates another task and verifies its ID is the next one. Use the test binary as helper with an explicit mode and path, capture output, avoid recursive execution and ensure first child exits before second begins. Verify the final state if useful. No cross-process simultaneous write or power-loss claim is made.

## State and next action
Senior generated the placeholder with verified TestGen v0.1.0; it was not RED. Earlier reopen tests and shared-instance concurrency passed. Test Agent completed the test-binary helper scenario in `internal/task/service_test.go` without changing product code or existing tests.

## Test Agent verification
Test Agent ran `go test -count=1 -run '^TestTaskChangesSurviveProcessRestart$' -v ./internal/task`: exit 0; `TestTaskChangesSurviveProcessRestart` passed. The parent test ran the writer helper to completion before launching the reader helper. The writer created and edited the task, then exited. The fresh reader process used `Get` and compared the persisted task, including exact timestamps, against the writer's recorded expected value; it then created the next task and verified ID 2 and NextID 3. No failure was observed, so this is not RED. This verifies sequential process restart persistence only, not simultaneous processes or power-loss durability.

## Next action
Senior reviews the assertions and passing evidence. Existing tests and product code were not changed.
