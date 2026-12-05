# Issue 3: task persistence across process restart

## From / To
Senior to Test Agent, then Senior review; Developer only if actual behavior fails.

## Scenario
`TestTaskChangesSurviveProcessRestart` uses sequential child processes and the actual Task SDK and Store. Writer creates a task and edits text/status, then exits. Reader starts as a fresh process, calls Get to verify persisted text, completed and timestamps, creates another task and verifies its ID is the next one. Use the test binary as helper with an explicit mode and path, capture output, avoid recursive execution and ensure first child exits before second begins. Verify the final state if useful. No cross-process simultaneous write or power-loss claim is made.

## State and next action
Senior generated the placeholder with verified TestGen v0.1.0; it is not RED. Earlier reopen tests and shared-instance concurrency passed. Test Agent implements assertions/helper, runs focused test and records actual outcome. If already passing do not manufacture RED. Senior independently reviews before any necessary correction; preserve existing tests.
