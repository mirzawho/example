# اجرای محلی و ساخت

این پروژه یک سرور Go برای فهرست کارهاست. اجرای محلی فقط برنامه را روی میزبان اجرا می‌کند؛ CI یا build به معنی انتشار یا استقرار در محیط عملیاتی نیست.

## پیش‌نیاز و نسخه‌های پشتیبانی‌شده

- Go نسخه `1.27` یا جدیدتر لازم است؛ مقدار `go 1.27` در `go.mod` مرجع نسخه ابزار است.
- نسخه وابستگی MCP در `go.mod` روی `v1.9.0` ثابت شده است.
- CI روی GitHub Actions با runner لینوکسی اجرا می‌شود و نسخه Go را از `go.mod` می‌خواند. دستورهای محلی این راهنما روی Go `1.27.3` در macOS ARM64 اجرا شده‌اند.
- پشتیبانی از نسخه‌های پایین‌تر Go یا سیستم‌عامل‌های دیگر جداگانه ادعا یا آزموده نشده است.

## اجرا

از ریشه مخزن:

```sh
go run ./cmd/example -addr 127.0.0.1:8080 -data ./tasks.json
```

`-addr` نشانی `host:port` برای گوش‌دادن HTTP است و پیش‌فرض آن `127.0.0.1:8080` است. `-data` مسیر فایل snapshot JSON است و پیش‌فرض آن `tasks.json` در دایرکتوری جاری است. اگر فایل داده موجود نباشد، برنامه آن را با snapshot اولیه می‌سازد. خطای آماده‌سازی فایل یا بازکردن پورت به‌صورت خطا گزارش می‌شود و برنامه خارج می‌شود.

برای اجرای باینری:

```sh
mkdir -p ./bin
go build -o ./bin/example ./cmd/example
./bin/example -addr 127.0.0.1:8080 -data ./tasks.json
```

## REST

همه مسیرهای REST زیر `/api/v1` هستند. نمونه ایجاد و سپس فهرست‌کردن:

```sh
curl -sS -X POST http://127.0.0.1:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"text":"خرید نان"}'

curl -sS 'http://127.0.0.1:8080/api/v1/tasks?page=1&perpage=25'
```

ایجاد، پاسخ JSON با تسک زیر `data` برمی‌گرداند. فهرست نیز `data` و `pagination` برمی‌گرداند. فیلترهای `createdFrom`, `createdTo`, `completed`, `page` و `perpage` و مسیرهای تغییر تسک در [OpenAPI](openapi.json) مستند شده‌اند. برای نمونه، تسک `1` را می‌توان با `PATCH /api/v1/tasks/1/completed` و بدنه `{"completed":true}` علامت‌گذاری کرد؛ `DELETE /api/v1/tasks/1` آن را نرم‌حذف می‌کند.

## اتصال MCP

سرور MCP از Streamable HTTP روی نشانی دقیق زیر استفاده می‌کند:

```text
http://127.0.0.1:8080/mcp
```

در MCP client سازگار، سرور را به‌عنوان endpoint از نوع Streamable HTTP ثبت کنید و همین URL را وارد کنید. سپس ابزارها را با کشف استاندارد `tools/list` دریافت می‌کنید: `catalog`, `create_task`, `list_tasks`, `delete_task`, `edit_task` و `set_task_completed`. برای اتصال با Go SDK رسمی، client از `mcp.NewClient(...).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://127.0.0.1:8080/mcp"}, nil)` استفاده می‌کند؛ در نشست حاصل `ListTools` ابزارها را کشف می‌کند و `CallTool` آن‌ها را فراخوانی می‌کند. نسخه SDK سرور `v1.9.0` است.

MCP و REST به یک Store در همان فرایند متصل‌اند؛ تغییری که از یکی انجام شود از دیگری قابل مشاهده است. نشست MCP غیرفعال پس از ۳۰ دقیقه بسته می‌شود. کلاینت بعد از انقضای نشست باید دوباره اتصال برقرار کند.

## محدودیت‌های استقرار

- پیش‌فرض فقط روی loopback (`127.0.0.1`) گوش می‌دهد. استفاده از نشانی دیگری، مانند `0.0.0.0:8080`، دسترسی شبکه را باز می‌کند؛ این پروژه در حال حاضر احراز هویت یا پیکربندی TLS ارائه نمی‌کند.
- ذخیره‌سازی یک فایل JSON است و هماهنگی نوشتن فقط درون همان فرایند و نمونه Store مشترک را پوشش می‌دهد. اجرای هم‌زمان چند فرایند روی یک فایل داده پشتیبانی نمی‌شود.
- پشت reverse proxyای که scheme یا Host را تغییر می‌دهد تنظیم امن و آزموده‌شده‌ای برای اعتماد به `Forwarded` یا `X-Forwarded-*` وجود ندارد؛ اتصال MCP ممکن است به‌دلیل بررسی Origin رد شود.
- سرویس بیرونی، پایگاه‌داده، کانتینر یا deployment target لازم نیست و این راهنما ادعای استقرار عمومی ندارد.

## بررسی محلی

فرمان‌های CI را می‌توان در ریشه مخزن اجرا کرد:

```sh
go test -race -count=1 ./...
go vet ./...
go build -o ./bin/example ./cmd/example
```

## GitHub Actions

`.github/workflows/ci.yml` روی pull request، push به `main` یا شاخه‌های `codex/**`، و اجرای دستی، تست‌های race-enabled با شمارش یک‌باره، `go vet` و ساخت باینری Linux amd64 را اجرا می‌کند. پس از build موفق، باینری با نام `example-linux-amd64` و retention برابر ۱۴ روز به همان اجرای GitHub Actions بارگذاری می‌شود؛ اگر فایل build وجود نداشته باشد upload نیز شکست می‌خورد.

برای دانلود، در مخزن GitHub به **Actions** بروید، یک اجرای موفق از workflow **Go CI** باز کنید و در صفحه **Summary** بخش **Artifacts**، `example-linux-amd64` را دانلود کنید. فایل دانلودی zip است؛ آن را باز کنید و روی Linux x86-64 اجرا کنید. پس از استخراج، در صورت نیاز `chmod +x example-linux-amd64` بزنید و با `./example-linux-amd64 -addr 127.0.0.1:8080 -data ./tasks.json` اجرا کنید. Artifact به همان run وابسته است، پس از ۱۴ روز منقضی می‌شود و به‌عنوان GitHub Release یا deployment منتشر نمی‌شود.

شواهد زمان‌دار CI پیش از اضافه‌شدن upload step: push run [47539191912](https://github.com/mirzawho/example/actions/runs/47539191912) روی SHA `00c88ed50c746cc391c403e5052c3fe591adb22f4713688d74d94d2b5d4ddd59` در `2026-12-05 15:57:42 UTC` شروع شد و در `15:58:02 UTC` موفق شد؛ تست، vet و build هر سه موفق بودند. PR run [47539199339](https://github.com/mirzawho/example/actions/runs/47539199339) روی همان SHA در `2026-12-05 15:57:46 UTC` شروع شد و در `15:58:07 UTC` موفق شد؛ merge آزمایشی PR بود و هر سه گام موفق شدند. چون این runها پیش از تعریف upload artifact اجرا شده‌اند، artifact ندارند.

## شاهد artifact واقعی

در push run موفق [47541032526](https://github.com/mirzawho/example/actions/runs/47541032526) روی SHA `3ed391fb9fe160f65a684d97ceae0508fa214ec214bfbb12b7b4b3672ac9b791` در `2026-12-05 16:16:22 UTC` شروع شد و در `16:16:47 UTC` پایان یافت. تست race، vet، build Linux amd64 و upload هر چهار موفق شدند. اجرای Summary دارای artifact [example-linux-amd64، ID 15941576939](https://github.com/mirzawho/example/actions/runs/47541032526/artifacts/15941576939) است؛ اندازه آن 7,208,471 بایت و زمان انقضایش `2026-12-19 16:16:43 UTC` است. این لینک تا پیش از انقضا و حذف run/repository به حساب GitHub واردشده نیاز دارد.

این نتیجه فقط SHA `3ed391fb9fe160f65a684d97ceae0508fa214ec214bfbb12b7b4b3672ac9b791` را پوشش می‌دهد. هر commit بعد از آن، از جمله commitی که این یادداشت را ثبت می‌کند، با این run آزموده نشده و برای آن نتیجه CI جداگانه‌ای ادعا نمی‌شود.
