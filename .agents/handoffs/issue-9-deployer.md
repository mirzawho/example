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
Workflow و راهنمای اجرا اضافه شدند؛ دستورات تست، vet و build و نمونه REST روی محیط محلی اجرا شدند. GitHub Actions برای این تغییرات هنوز اجرا نشده است، چون تغییرات push نشده‌اند. این شاخه باید بازبینی شود و CI واقعی پس از انتقال مجاز به GitHub اجرا شود.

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
- `docs/deploy.md` اکنون راهنمای پیش‌نیاز/نسخه، اجرا با `-addr` و `-data`، ساخت، REST، اتصال Streamable HTTP به `/mcp`، ابزارها، محدودیت ذخیره‌سازی و شبکه و دستورات بررسی محلی است.
- `README.md` کوتاه برای شروع سریع اضافه شد.
- هیچ تغییری در PDF یا learning انجام نشد.

## Test Evidence
محیط: `go version go1.27.3 darwin/arm64`، 2026-12-05.

- `go test -race -count=1 ./...` — موفق؛ بسته‌های `internal/api`, `internal/integration`, `internal/mcpapi`, `internal/server`, `internal/storage`, `internal/task` گذشتند؛ `cmd/example` و `internal/domain` تست نداشتند.
- `go vet ./...` — موفق، exit 0.
- `go build -o /tmp/example-issue9/example ./cmd/example` — موفق، exit 0.
- `go build -o /tmp/example-issue9/dist/example ./cmd/example` — موفق، exit 0؛ مسیر خروجی workflow نیز با دایرکتوری `dist` بررسی شد.
- نمونه اجرای باینری روی `127.0.0.1:18089` با JSON موقت: `POST /api/v1/tasks` تسک با ID 1 ساخت؛ `GET /api/v1/tasks?page=1&perpage=25` همان تسک را با `count:1` برگرداند؛ `PATCH /api/v1/tasks/1/completed` آن را completed کرد. هر سه پاسخ مورد انتظار JSON بودند.
- اتصال واقعی و discovery/callهای MCP از پیش در `go test -race -count=1 ./...` با تست یکپارچه و Go SDK رسمی MCP پوشش داده شد (شواهد جزئی‌تر در `issue-8-integration.md`).
- `git diff --check` — موفق.
- `actionlint` نصب نبود؛ syntax workflow بازرسی شد اما actionlint اجرا نشد.
- GitHub Actions برای commit محلی هنوز اجرا نشده است؛ نتیجه را از صفحه Actions باید ثبت کرد.

## Decisions
- workflow روی نسخه‌های major جاری Actions (`checkout@v7`, `setup-go@v7`) pin شده است؛ Go از `go.mod` انتخاب می‌شود.
- مستندات صریحاً محدودیت‌های فایل JSON در تک‌فرایند، نبود احراز هویت/TLS و عدم اعتماد به headerهای proxy را بیان می‌کنند.
- نسخه Go کمتر از 1.27 پشتیبانی نمی‌شود؛ آزمون محلی روی 1.27.3 macOS ARM64 بوده و سازگاری OSهای دیگر جداگانه ادعا نشده است.

## Blockers
- نتیجه واقعی GitHub Actions برای commit این شاخه تا push مجاز و اجرای خودکار workflow در دسترس نیست. Push/merge طبق مأموریت این agent انجام نشد.

## Git Commit
`5bfac96b876a299b70cd7fea732f1e24be9125ced6f719fb651407303b831c68` — commit پیاده‌سازی workflow و مستندات.

## Next Action
project-management-agent تغییرات و handoff را review کند؛ پس از push مجاز، لینک run واقعی GitHub Actions و نتیجه هر job را ثبت کند.

## Acceptance Criteria
- workflow محلی و مستندات مطابق فرمان‌های واقعی پروژه باشند.
- تست/race، vet و build محلی موفق باشند.
- اجرای واقعی GitHub Actions به‌عنوان وضعیت انجام‌نشده اعلام شود تا شاهد از راه دور موجود شود.
