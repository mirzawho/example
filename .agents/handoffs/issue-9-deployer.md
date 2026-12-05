# Handoff

## Issue
[#9 — CI، تحویل و گزارش آموزشی](https://github.com/mirzawho/example/issues/9)

## From Agent
deployer-agent

## To Agent
project-management-agent

## Objective
آماده‌سازی workflow اجرای تست، vet و build و مستندسازی اجرای کاربردی برنامه و اتصال REST/MCP.

## Scope
فقط CI، build و راهنمای اجرا در شاخه `codex/issue-9-delivery`. گزارش PDF و `docs/learning.md` خارج از این تحویل باقی ماندند. هیچ push، merge، release یا deployment انجام نشد.

## Current State
Push run `47541032526` موفق شده و artifact واقعی `example-linux-amd64` (ID `15941576939`) را در اختیار گذاشته است. Run دقیقاً روی SHA `3ed391fb9fe160f65a684d97ceae0508fa214ec214bfbb12b7b4b3672ac9b791` اجرا شد؛ این به‌روزرسانی مستندات پس از آن است و run قبلی آن را پوشش نمی‌دهد.

## Relevant Files
- `.github/workflows/ci.yml`
- `docs/deploy.md`
- `README.md`
- `cmd/example/main.go`
- `go.mod`

## Approved Requirements
- Go نسخه workflow از `go.mod` خوانده شود (`go 1.27`؛ محیط محلی `go1.27.3`).
- workflow شامل `go test -race -count=1 ./...`, `go vet ./...` و build باینری واقعی باشد.
- مستندات `-addr`, `-data`, مثال REST، endpoint اتصال Streamable HTTP MCP، نسخه‌ها و محدودیت‌های استقرار را پوشش دهد.
- ادعای اجرای Actions یا deployment بدون شاهد نشود.

## Test Scenarios
- اجرای کامل suite با race detector.
- اجرای `go vet`.
- ساخت باینری `cmd/example`.
- بالا آوردن باینری با مسیر داده موقت و اجرای مثال‌های POST، GET و PATCH با curl.

## Completed Work
- `.github/workflows/ci.yml` با `actions/checkout@v7` و `actions/setup-go@v7`؛ روی pull request، push به `main` یا `codex/**` و اجرای دستی اجرا می‌شود. مجوز workflow فقط `contents: read` است.
- Workflow باینری مستقل Linux amd64 را با `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` می‌سازد و پس از موفقیت با اکشن رسمی `actions/upload-artifact@v7`، نام `example-linux-amd64` و انقضای ۱۴ روز در run ذخیره می‌کند؛ فایل نبودن، upload را fail می‌کند.
- `docs/deploy.md` اکنون راهنمای پیش‌نیاز/نسخه، اجرا با `-addr` و `-data`، ساخت، REST، اتصال Streamable HTTP به `/mcp`، ابزارها، محدودیت ذخیره‌سازی و شبکه و دستورات بررسی محلی است.
- `README.md` کوتاه برای شروع سریع اضافه شد.
- هیچ تغییری در PDF یا learning انجام نشد.

## Test Evidence
محیط: `go version go1.27.3 darwin/arm64`، 2026-12-05.

- `go test -race -count=1 ./...` — موفق؛ بسته‌های `internal/api`, `internal/integration`, `internal/mcpapi`, `internal/server`, `internal/storage`, `internal/task` گذشتند؛ `cmd/example` و `internal/domain` تست نداشتند.
- `go vet ./...` — موفق، exit 0.
- `go build -o /tmp/example-issue9/example ./cmd/example` — موفق، exit 0.
- `go build -o /tmp/example-issue9/dist/example ./cmd/example` — موفق، exit 0؛ مسیر خروجی workflow نیز با دایرکتوری `dist` بررسی شد.
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/example-issue9-artifact/example-linux-amd64 ./cmd/example` — موفق؛ `file` خروجی را ELF 64-bit x86-64 و statically linked تشخیص داد.
- نمونه اجرای باینری روی `127.0.0.1:18089` با JSON موقت: `POST /api/v1/tasks` تسک با ID 1 ساخت؛ `GET /api/v1/tasks?page=1&perpage=25` همان تسک را با `count:1` برگرداند؛ `PATCH /api/v1/tasks/1/completed` آن را completed کرد. هر سه پاسخ مورد انتظار JSON بودند.
- اتصال واقعی و discovery/callهای MCP از پیش در `go test -race -count=1 ./...` با تست یکپارچه و Go SDK رسمی MCP پوشش داده شد (شواهد جزئی‌تر در `issue-8-integration.md`).
- `git diff --check` — موفق.
- `actionlint` نصب نبود؛ syntax workflow بازرسی شد اما actionlint اجرا نشد.
- Push CI run [47539191912](https://github.com/mirzawho/example/actions/runs/47539191912), SHA `00c88ed50c746cc391c403e5052c3fe591adb22f4713688d74d94d2b5d4ddd59`: started `2026-12-05T15:57:42Z`, completed successfully `2026-12-05T15:58:02Z`; race tests, vet and build all succeeded. Run predates the upload-artifact step, so it has no downloadable binary.
- PR CI run [47539199339](https://github.com/mirzawho/example/actions/runs/47539199339), same SHA, started `2026-12-05T15:57:46Z`, completed successfully `2026-12-05T15:58:07Z`; all three checks succeeded. This was the PR merge-test run and predates the artifact step, so it has no downloadable binary.
- GitHub artifacts API for each of those two run IDs returned `total_count: 0`; this confirms no downloadable artifact existed in either prior run.
- Push CI run [47541032526](https://github.com/mirzawho/example/actions/runs/47541032526), SHA `3ed391fb9fe160f65a684d97ceae0508fa214ec214bfbb12b7b4b3672ac9b791`: started `2026-12-05T16:16:22Z`, completed successfully `2026-12-05T16:16:47Z`. Race tests, vet, Linux amd64 build and upload all succeeded.
- GitHub artifacts API confirms artifact ID `15941576939`, name `example-linux-amd64`, size 7,208,471 bytes, `expired: false`, expiry `2026-12-19T16:16:43Z`, digest `sha256:28176c399587f6639f8156757b0209e76c5a378b3b4cc2fbc4d5812e05b99c06`. Artifact link: https://github.com/mirzawho/example/actions/runs/47541032526/artifacts/15941576939. Download requires GitHub account access and the artifact expires at the timestamp above.
- Run `47541032526` covers only its head SHA `3ed391fb9fe160f65a684d97ceae0508fa214ec214bfbb12b7b4b3672ac9b791`. The documentation commit that records this evidence is later than that run; no CI result is claimed for any later commit.

## Decisions
- workflow روی نسخه‌های major جاری Actions (`checkout@v7`, `setup-go@v7`) pin شده است؛ Go از `go.mod` انتخاب می‌شود.
- اکشن رسمی `actions/upload-artifact` طبق صفحه رسمی Releases پیش از ویرایش روی `v7.0.2` بوده؛ workflow از major معتبر `@v7` استفاده می‌کند. `if-no-files-found: error` مانع موفقیت کاذب بدون باینری می‌شود و retention روی ۱۴ روز است.
- منبع نسخه اکشن: [رهاسازی رسمی upload-artifact v7.0.2](https://github.com/actions/upload-artifact/releases/tag/v7.0.2)؛ ورودی‌های `name`, `path`, `if-no-files-found` و `retention-days` در README رسمی مستندند.
- مستندات صریحاً محدودیت‌های فایل JSON در تک‌فرایند، نبود احراز هویت/TLS و عدم اعتماد به headerهای proxy را بیان می‌کنند.
- نسخه Go کمتر از 1.27 پشتیبانی نمی‌شود؛ آزمون محلی روی 1.27.3 macOS ARM64 بوده و سازگاری OSهای دیگر جداگانه ادعا نشده است.

## Blockers
- No blocker for the artifact produced by run `47541032526`; it expires `2026-12-19T16:16:43Z`. Any commit after SHA `3ed391f` still needs its own Actions result before CI is claimed for it.

## Git Commit
- `5bfac96b876a299b70cd7fea732f1e24be9125ced6f719fb651407303b831c68` — workflow اولیه و راهنمای اجرا.
- `ec3e0116ede14c055662821f695b4620c9defa2a7bb837c6bbeca38c0c57e703` — artifact Linux amd64 و شواهد CI پیشین.

## Next Action
Artifact تأییدشده را از run `47541032526` دانلود کنید پیش از expiry آن. برای هر commit بعد از SHA `3ed391f`، فقط نتیجه Actions همان commit را به‌عنوان شواهد CI گزارش کنید؛ run `47541032526` آن commitهای بعدی را پوشش نمی‌دهد.

## Acceptance Criteria
- workflow محلی و مستندات مطابق فرمان‌های واقعی پروژه باشند.
- تست/race، vet و build محلی موفق باشند.
- Run `47541032526` و artifact `15941576939` با زمان انقضا ثبت شده‌اند؛ تغییرهای بعد از SHA `3ed391f` تا زمان اجرای جداگانه CI نتیجه ندارند.
- باینری `example-linux-amd64` به‌عنوان artifact قابل دانلود از همان run تا `2026-12-19T16:16:43Z` ثبت شده است.
