# یادگیری پروژه

این دفترچه تجربه‌های واقعی را در زمان وقوع ثبت می‌کند. ادعاهای وضعیت محصول باید به commit، handoff یا خروجی آزمون مشخص متکی باشند. وجود کد یا قبولی چند آزمون به‌تنهایی به معنای تکمیل Core یا فاز نیست.

## تجربه آغازین: محیط، شاخه و محرمانگی

### آنچه در شروع مشاهده شد

در نخستین بررسی مسیر `/Volumes/NVME/Projects/Mirza/example`، دایرکتوری Git وجود داشت ولی فایل tracked یا commit نداشت و branch هنوز unborn بود. `origin` به `https://github.com/mirzawho/example.git` اشاره می‌کرد؛ پاسخ GitHub API مقدار `private: false` داشت و بررسی اولیه branch یا Issueای در GitHub پیدا نکرد. این‌ها وضعیت همان لحظه بودند، نه وضعیت فعلی.

در آن زمان دستور اولیه می‌گفت بدون مجوز، مخزن دیگری تغییر نکند یا اطلاعات عمومی نشود. پس remote عمومی با قید محرمانگی ناسازگار بود و تصمیم درست، توقف انتشار و ثبت نیاز به تصمیم مالک بود؛ نه فرض گرفتن اینکه آدرس موجود حتماً مجاز است. بعدتر کاربر صریحاً استفاده از مخزن عمومی `mirzawho/example` را مجاز کرد. بنابراین مانع مقصد با آن تصمیم رفع شد. این دو وضعیت را نباید با هم اشتباه گرفت: مجوز بعدی تصمیم پیشین را برای گذشته عوض نمی‌کند.

Bootstrap ابتدا محلی و بدون commit یا تغییر GitHub پیش رفت. سپس branchهای کاری و تاریخچهٔ Issueها شکل گرفتند. برای این مستند، Reporter Agent مستقل از Master Agent مأمور شد؛ این واگذاری در اجرای واقعی همین کار انجام شد. پروفایل‌ها به‌تنهایی اثبات نمی‌کنند که همه نقش‌های تعریف‌شده همیشه فعال یا مدل‌هایشان تأیید شده‌اند.

در bootstrap ابزار TestGen نسخهٔ رسمی v0.1.0 با manifest هش انتشار بررسی و در محیط محلی اجرا شد. scaffold آزمایشی عمداً با placeholder شکست می‌خورد؛ این شکست فقط اجرای ابزار را نشان می‌داد و RED رفتاری محسوب نشد. دسترسی اولیه GitHub نیز به‌دلیل DNS شکست خورد؛ پس از بررسی TLS، یک proxy موقت محلی فقط برای اتصال Git استفاده شد. این تجربه راه‌حل پایدار DNS نیست. commit پایهٔ خالی `195711e` و Issueهای اولیه بعداً روی مخزن مجاز ثبت شدند؛ handoff bootstrap هم تصریح می‌کند که به‌تنهایی به معنی تکمیل فاز نیست.

### درس و تمرین

وجود remote برابر با اجازهٔ انتشار نیست. در شروع هر اجرا، وضعیت Git و visibility مقصد را ثبت کن، آن را با دستور محرمانگی تطبیق بده و هر تغییر مجوز را با تاریخ و منبعش یادداشت کن.

**تمرین اجرای دوم:** پیش از اولین push، `git status --short --branch` و `git remote -v` را بخوان؛ visibility مخزن را از منبع معتبر بررسی کن؛ دستور موجود درباره انتشار را بیاب؛ سپس تصمیم مجاز را با شاهد ثبت کن. اگر مجوز مبهم است، کار را محلی نگه دار و تصمیم لازم را دقیق بنویس.

## Issue #2: تجربه چرخه‌های ذخیره‌سازی

این بخش از `docs/architecture.md` و `docs/testing.md`، handoffهای `.agents/handoffs/issue-2-*.md` و تاریخچه Git شاخه `codex/issue-2-storage` تهیه شده است. این handoffها در commitهای واقعی ثبت شده‌اند. نام نقش‌ها و شواهد آزمون در آن‌ها مشخص است؛ نام نویسندهٔ commitها به‌تنهایی هویت مستقل هر اجرا یا مدل استفاده‌شده را اثبات نمی‌کند.

### TDD، به زبان ساده و فنی

**ساده:** اول رفتار مورد انتظار را روشن می‌کنیم، بعد می‌بینیم برنامه فعلی کجا کم می‌آورد، کمترین تغییر لازم را انجام می‌دهیم و همان آزمون را دوباره اجرا می‌کنیم. شکست واقعی اطلاعات می‌دهد؛ شکست ساختگی چیزی را ثابت نمی‌کند.

**فنی:** برای یک رفتار محدود، Test Agent assertion را روی scaffold می‌نویسد و آن را اجرا می‌کند. RED معتبر باید آزمون را کشف کند و به‌علت نبود یا نقص رفتار محصول شکست بخورد؛ خطای compile، تست کشف‌نشده یا placeholder عمداً شکست‌خورده RED رفتاری نیست. Senior شکست و محدوده را بازبینی و تأیید می‌کند. Developer تست تأییدشده را بدون ضعیف‌کردنش سبز می‌کند. Test Agent مستقل همان آزمون را بدون ویرایش دوباره اجرا می‌کند؛ سپس Senior و بازبین مستقل تغییر را بررسی می‌کنند. اگر refactor لازم باشد، بعد از تثبیت GREEN انجام می‌شود و آزمون دوباره اجرا می‌شود.

### نقش‌ها و مسیر handoff

مسیر ثبت‌شده برای چرخه‌های رفتاری این بود:

`Senior (قرارداد و سناریو و scaffold) → Test Agent (assertion و RED) → Senior (بازبینی RED) → Developer (پیاده‌سازی و GREEN) → Test Agent (GREEN مستقل) → Senior / Code Review → Project Management`

Senior طبق پروتکل کد محصول یا assertion نهایی را نمی‌نویسد؛ Developer مالک پیاده‌سازی محدود است؛ Test Agent آزمون مستقل را نگه می‌دارد؛ Project Management مسئول وابستگی‌ها و وضعیت Issue است؛ Reporter شواهد را به یادگیری قابل‌فهم تبدیل می‌کند. handoff باید محدوده، فایل‌ها، رفتار تأییدشده، فرمان و نتیجه آزمون، commit، تصمیم‌ها، محدودیت‌ها و گام بعد را منتقل کند. گیرنده باید ادعاها را با branch، Git و آزمون بررسی کند، نه اینکه متن handoff را حقیقت قطعی بگیرد.

### شواهد واقعی از چرخه‌ها

| رفتار | RED واقعی و پیش از اصلاح | GREEN ثبت‌شده | آنچه این شاهد می‌گوید |
|---|---|---|---|
| خواندن snapshot معتبر | در handoff، `go test -count=1 -run '^TestReadExistingSnapshot$' -v ./internal/storage` شکست رفتاریِ «storage read not implemented» دارد. | `7743ef1` پیاده‌سازی؛ `292ceff` آزمون مستقل؛ `go test ./...` موفق ثبت شد. | فیلدهای snapshot و بایت‌های فایلِ موجود بررسی شدند. |
| ساخت فایل گمشده | در `67e4e7d`، `TestOpenCreatesMissingSnapshot` کشف شد و به‌علت ایجادنشدن فایل شکست خورد. | `eae791d` پیاده‌سازی؛ `371d9ed` آزمون مستقل؛ آزمون متمرکز و `go test -count=1 ./...` موفق ثبت شد. | فایل اولیه و بازخوانی آن بررسی شد؛ همه حالت‌های مسیر فایل پوشش داده نشدند. |
| Update و خطای callback | در `917e51f`، دو آزمون از `storage update not implemented` شکست خوردند. | `eb8282c` پیاده‌سازی؛ `9584356` آزمون مستقل؛ آزمون‌های متمرکز و `go test -count=1 ./...` موفق ثبت شد. | persistence پس از reopen و حفظ داده/بایت‌ها در خطای callback بررسی شد. |
| هم‌زمانی یک Store | در `649e5fd` اجرای `go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage` شکست منطقی نشان داد: از ۲۴ تغییر، `NextID` نهایی در یک اجرا ۳ به‌جای ۲۵ بود؛ در اجرای Test Agent مقدار ۲ بود. race detector هشدار حافظه‌ای نداد. | `589d4de` پیاده‌سازی؛ `76ff850` آزمون مستقل؛ فرمان متمرکز و `go test -race -count=1 ./...` موفق ثبت شد. | پس از mutex روی یک Store مشترک، هر ۲۴ تغییر حفظ شد. نبود هشدار race حافظه، lost update منطقی را رد نمی‌کند. |
| خطاهای فایل و JSON خراب | RED ادعا نشد؛ هر سه آزمون از ابتدا موفق بودند. | در `f7da960` آزمون malformed JSON، parent گمشده و شکست واقعی پیش از جایگزینی ثبت شد؛ شکست فایل با جابه‌جایی دایرکتوری والد در callback ایجاد شد، خطا برگشت و داده قبلی پس از بازیابی مسیر سالم ماند. | برای تولید RED مصنوعی رفتار پیاده‌سازی‌شده را خراب نکردیم. این فقط یک سناریوی خطای پیش از جایگزینی است. |
| ماندگاری پس از restart فرایند | RED ادعا نشد؛ آزمون از ابتدا موفق بود. | در `9b14655`، `TestSnapshotSurvivesProcessRestart` writer را اجرا کرد تا snapshot با `NextID` برابر ۸ را بنویسد و خارج شود؛ سپس reader تازه همان فایل را باز کرد و فیلدها را بررسی کرد. Senior در همان commit `go test -race -count=1 ./...` و `go vet ./...` را موفق گزارش کرد. | restart ترتیبی فرایندها بررسی شد؛ نه دسترسی هم‌زمان چند فرایند یا قطع برق. |

TestGen v0.1.0 scaffoldها را ساخت؛ placeholderهای scaffold خودشان RED رفتاری نبودند. handoffها و commitهای scaffold، آزمون، بازبینی و پیاده‌سازی در تاریخچه نگه داشته شدند. آزمون تازه‌ای برای نوشتن این یادداشت اجرا نشده است؛ نتایج بالا از شواهد ثبت‌شده در handoff و Git نقل شده‌اند.

### تصمیم‌ها و محدودیت‌ها

- قرارداد ذخیره‌سازی JSON و SDKها در `docs/architecture.md` ثبت شده است. نوشتن از فایل موقت در همان پوشه و rename انجام می‌شود؛ خطای callback نباید snapshot قبلی را عوض کند.
- mutex فقط بین callerهایی تضمین می‌شود که همان نمونه `Store` را در یک فرایند مشترک استفاده می‌کنند. برای دو نمونهٔ جدا یا چند فرایند، قفل مشترک نداریم.
- آزمون restart، دوام پس از خروج طبیعی writer را می‌سنجد؛ آزمون crash/power-loss یا durability ورودی دایرکتوری نیست.
- خطاهای پس از rename، همه خطاهای فایل‌سیستم، همه JSONهای از نظر معنا نامعتبر، و دسترسی هم‌زمان cross-process آزموده نشده‌اند.
- شواهد این Issue فقط بخشی از رفتار Storage را پوشش می‌دهند. handoff نهایی می‌گوید Core تسک، REST و MCP هنوز کارهای Issueهای بعدی‌اند؛ بررسی مستقل و گردش PR/تأییدهای لازم نیز برای بستن Issue #2 باقی بوده است. پس تکمیل Core یا فاز از این شواهد نتیجه نمی‌شود.

### نمونه داده برای رابط GenUI آموزشی

این ساختار می‌تواند مبنای یک کارت تعاملی برای مقایسه RED و GREEN باشد؛ دادهٔ نمونه نمایشی است و اجرای زندهٔ آزمون نیست:

```json
{
  "component": "TddCycleExplorer",
  "title": "ردیابی lost update در ذخیره‌سازی",
  "inputs": {
    "cycle": ["concurrency"],
    "stage": ["red", "green"],
    "showLimitations": true
  },
  "outputs": ["evidence_summary", "scope_note"],
  "states": ["red_selected", "green_selected", "limitations_open"],
  "sample": {
    "red": {"command": "go test -race -count=1 -run '^TestConcurrentUpdatesPreserveAllChanges$' -v ./internal/storage", "expected_next_id": 25, "observed_next_id": 3, "race_warning": false},
    "green": {"commit": "76ff850", "expected_next_id": 25, "observed_next_id": 25, "race_warning": false},
    "scope_note": "یک Store مشترک در یک فرایند؛ نه چند فرایند یا چند نمونه Store"
  },
  "actions": ["select_stage", "toggle_limitations"],
  "accessibility": {"announce_stage_change": true, "color_is_only_signal": false}
}
```

### تمرین و پرسش مرور

**تمرین:** handoff مربوط به خطاهای فایل را بردار و یک سناریوی تازه برای خطای پس از rename پیشنهاد کن. پیش از نوشتن کد مشخص کن چه نتیجه‌ای از API انتظار می‌رود، آیا نتیجه مبهم است، چه چیزی باید از snapshot قبلی/جدید بررسی شود و آیا این رفتار به تصمیم معماری یا تأیید انسانی نیاز دارد. ادعا نکن که آزمون فعلی آن را پوشش می‌دهد.

**پرسش‌ها:**

1. چرا خطای compile یا placeholder به‌تنهایی RED رفتاری نیست؟
2. چرا در تست هم‌زمانی، نبود هشدار race detector کافی نبود؟
3. کدام handoff شواهد GREEN مستقل دارد و چه چیزی را منتقل می‌کند؟
4. آزمون restart چه تفاوتی با آزمون چند فرایند هم‌زمان یا قطع برق دارد؟
5. اگر آزمون یک رفتار از ابتدا سبز بود، چه چیزی را باید ثبت کنیم و چرا نباید برای نمایش TDD شکست مصنوعی بسازیم؟
6. از شواهد این دفترچه چه چیزهایی درباره Core، REST یا MCP هنوز نمی‌توان نتیجه گرفت؟

## وضعیت این یادداشت

این نوشته گزارش آموزشی تجربه‌های bootstrap و چرخه‌های ذخیره‌سازی است. گزارش مدیریتی، گزارش نهایی PDF، تأیید PR، merge، CI و تحویل محصول محسوب نمی‌شود. یافته‌های جدید باید با تاریخ، commit، فرمان دقیق و نتیجه واقعی به همین دفترچه افزوده شوند.

## Retrospective فازهای مهندسی: شواهد تا Issue #8

### دامنه و snapshot تحویل

این مرور چهار فاز مصوب را حفظ می‌کند: **Foundation** (#1)، **Core & Database** (#2 تا #4)، **Interfaces** (#5 تا #8، شامل سرور مشترک #5)، و **Build & Delivery** (#9، در جریان). منبع اجرایی و وضعیت رسمی هر کار همان Issue، PR و handoff است.

**Snapshot: 2026-12-05 15:58 UTC.** HEAD شاخه `codex/issue-9-delivery` در این snapshot برابر SHA `00c88ed50c746cc391c403e5052c3fe591adb22f4713688d74d94d2b5d4ddd59` بود. اجرای [pull_request](https://github.com/mirzawho/example/actions/runs/47539199339) با trigger روی این head و base به SHA `543ebe6447729872872db8840bf7203572ebdb9e044743ddc5b0cf900fe05db5`، از merge ref آزمایشی `0bb01c5f58bf97be9906a71a38b0cc9e5bd780151d25fc97e455035cea67f53b` استفاده کرد. اجرای [push](https://github.com/mirzawho/example/actions/runs/47539191912) مستقیماً روی head یعنی `00c88ed` بود. هر دو موفق شدند و job «Test, vet, and build» و گام‌های race-enabled tests، vet و build همگی success گزارش شدند. نسخهٔ قبلی شاخه، `a574ce0`, نیز دو اجرای موفق داشت: [PR](https://github.com/mirzawho/example/actions/runs/47539091109) و [push](https://github.com/mirzawho/example/actions/runs/47539085978). این شواهد فقط runهای دقیقاً لینک‌شده و commitهایشان را ثابت می‌کنند.

در همان snapshot، PR [#18](https://github.com/mirzawho/example/pull/18) باز و draft، و Issue [#9](https://github.com/mirzawho/example/issues/9) باز با وضعیت `in-progress` بود. بنابراین CI موفق است، اما بازبینی و تعیین تکلیف PR، گزارش PDF بازبینی‌شده و تحویل آن، و بسته‌شدن Issue #9 هنوز تأیید نشده‌اند. این پروژه deployment عملیاتی انجام نداده است.

workflow سه گام ثبت‌شدهٔ test/race، vet و build را روی runner لینوکسی اجرا کرد. Handoff deployer می‌گوید `actionlint` در محیط محلی نصب نبود و اجرا نشد؛ دو run واقعی CI اجرای workflow را تأیید کردند، اما این جایگزین static lint جداگانه نیست. بررسی محلی deployer شامل `go test -race -count=1 ./...`, `go vet ./...`, دو build واقعی و smoke test باینری REST با فایل موقت بود؛ این‌ها شواهد محلی‌اند و جدا از Actions نگه داشته می‌شوند.

### فاز ۱ — زیرساخت و شروع واقعی

Repository محلی ابتدا خالی و بدون commit بود؛ remote به مخزن عمومی اشاره می‌کرد، در حالی که دستور قبلی انتشار بدون اجازه را منع می‌کرد. انتشار متوقف ماند تا کاربر صریحاً همان مخزن عمومی را مجاز کرد. bootstrap همچنین با خطای DNS در اتصال اولیه روبه‌رو شد و برای همان اتصال Git از proxy موقت استفاده کرد؛ این workaround راه‌حل دائمی شبکه نبود. درس عملی: authorization، visibility، اتصال و وجود فایل را جداگانه بررسی کن؛ یک remote آماده جای هیچ‌کدام را نمی‌گیرد.

ساختار Issueمحور و branchهای مستقل شکل گرفتند. PRهای #10 تا #17 کارهای #1 تا #8 را به `main` رساندند. handoffها scaffold، assertion، RED، GREEN، بازبینی و گام بعد را در تاریخچه نگه داشتند. این زنجیره مرور و بازیابی را آسان می‌کند، ولی commitهای متعدد و جابه‌جایی context هزینهٔ هماهنگی دارند. در اجرای دوم برای هر انتقال مسئولیت handoff کامل نگه دار، اما scaffold placeholder را با شاهد رفتار محصول اشتباه نگیر و یادداشت‌های تکراریِ بدون انتقال مسئولیت نساز.

Git workflow هر کار را در شاخه‌ای مانند `codex/issue-2-storage` یا `codex/issue-8-integration` نگه داشت و تغییرها را از PR عبور داد؛ PRهای #10–#17 ادغام شده‌اند. شاخهٔ تحویل `codex/issue-9-delivery` از `main` منشعب شد. PR #18 هنوز draft است. جداسازی شاخه‌ها برخورد تغییر را کم کرد و مرور هر Issue را آسان‌تر کرد؛ هزینه‌اش چندین مرحلهٔ merge و نیاز به هماهنگی commit و شواهد میان agentها بود. در اجرای دوم، قرارداد تغییر بین Issueها را از قبل مشخص کن و پیش از ادغام، عنوان/بدنهٔ PR، handoff و status check همان head SHA را با هم تطبیق بده.

### فاز ۲ — Core & Database

چرخه‌های کوچک در #2 تا #4 قرارداد ذخیره‌سازی JSON و SDK تسک را ساختند. تست lost-update نشان داد که race detector بی‌هشدار می‌تواند کنار خطای منطقی واقعی قرار بگیرد؛ مقایسهٔ مقدار نهایی ۲۴ update بود که از دست‌رفتن تغییرها را آشکار کرد. review نیز پذیرش snapshot ناسازگار و فایل اولیهٔ ناقص را پیدا کرد؛ این موارد با آزمون و اصلاح واقعی پیگیری شدند. در #3، Test Agent با تأیید Senior انتظار timestamp متناقض را اصلاح کرد؛ در #4، انتظارهای ناسازگار صفحه‌بندی پیش از تأیید RED بازبینی و اصلاح شدند. این تجربه نشان داد نوشتن assertion، به‌تنهایی درستی assertion را تضمین نمی‌کند.

هم‌زمانی قراردادشده محدود است: یک نمونهٔ Store مشترک در یک فرایند. restart عادی بررسی شد؛ power-loss durability و نویسنده‌های مستقل چندفرایندی اثبات نشدند. این تمایزها مانع تعمیم نتایج آزمون به تضمین‌های خارج از قرارداد شدند.

### فاز ۳ — Interfaces

فاز Interfaces شامل wiring سرور مشترک #5 و REST، MCP و یکپارچه‌سازی #6 تا #8 است. در #5 خطای مسیر نسبی `go build ./cmd/example` از working directory تست، مشکل setup بود و با مسیر `../../cmd/example` رفع شد؛ به‌درستی به‌عنوان RED محصول ثبت نشد. این تمایز از نسبت‌دادن شکست محیط توسعه به رفتار محصول جلوگیری می‌کند.

در #6 تست‌ها و review بدنهٔ JSON با کلیدهای case-variant، query بدفرمت و پارامترهای تکراری را پیدا کردند که پیش از اصلاح پذیرفته می‌شدند. در #7 کلاینت رسمی MCP با transport واقعی به کشف و فراخوانی ابزارها رسید؛ review سپس timeout نشست idle و اعتبارسنجی Origin را مطرح کرد. timeout و Origin با تست و اصلاح پوشش داده شدند، اما Origin authentication نیست و پیکربندی امن برای proxyای که Host یا scheme را عوض می‌کند در محدوده ادعا نشده است. checksum وابستگی SDK هم یک بار مانع compile شد؛ با ثبت checksum رفع شد و به‌عنوان RED رفتار جا زده نشد.

در #8 تست یکپارچه روی باینری واقعی، فایل JSON واقعی، درخواست HTTP و Go MCP SDK رسمی اجرا شد. هر دو مسیر تغییر REST↔MCP، ابزارها، filter، pagination، soft delete، restart و ادامهٔ شناسه بررسی شدند؛ آزمون concurrency نیز ۱۲ درخواست REST و ۱۲ درخواست MCP را در یک فرایند race-instrumented سنجید. بازبینی تست یک blind spot واقعی یافت: MCP مقدار ویرایش‌شده از REST را قبل از assertion دوباره overwrite می‌کرد. همچنین cleanup می‌توانست خروج زودهنگام child را پنهان کند. تست اصلاح شد تا مقدار را پیش از overwrite بخواند و خروج غیرمنتظره، exit code و stderr را گزارش کند. این اصلاحات در `0b3a5ee` ثبت شدند و پس از آن آزمون‌های متمرکز و full race suite از handoff عبور کردند.

### دفتر اصلاح‌های review و آزمون

این نمونه‌ها فرق میان نقص محصول، نقص آزمون و خطای setup را نشان می‌دهند:

| Issue | چیزی که واقعاً پیدا شد | اصلاح ثبت‌شده |
|---|---|---|
| #2 | storage snapshotهای ناسازگار را می‌پذیرفت و شکست حین ایجاد می‌توانست فایل ناقص بگذارد. | تست invariant و failure-injection افزوده شد؛ اصلاح و verification در `d4bc095` و `49ffc81`. |
| #3 | انتظار `CompletedAt` در تست با assertion بعدی تناقض داشت؛ این نقص تست بود، نه محصول. | Test Agent با تأیید Senior انتظار را اصلاح کرد (`87d0472`) و RED رفتاری را دوباره دید. |
| #4 | دو انتظار صفحه‌بندی اولیه با default page و page sliceها ناسازگار بودند. | Senior ناسازگاری را تشخیص و اصلاح را تأیید کرد؛ Test Agent انتظارهای تست را ویرایش و در `2c42de4` ثبت کرد. |
| #5 | helper در working directory پکیج، مسیر نادرست `./cmd/example` را build می‌کرد؛ مشکل setup بود. | مسیر به `../../cmd/example` تغییر کرد و failure به‌عنوان RED محصول ثبت نشد. |
| #6 | query بدفرمت/تکراری و کلید JSON با case متفاوت می‌توانست با 200/موفقیت پذیرفته شود و داده را تغییر دهد. | پس از RED به `e12e497` اصلاح و در `b51843e` مستقل زیر race detector بررسی شد. |
| #7 | نشست idle بی‌انتها می‌ماند و Origin policy وجود نداشت؛ پیش از MCP wiring نیز checksum وابستگی compile را متوقف کرد. | timeout و Origin با تست اصلاح شدند (`8b7b0ef`, `12bba91`); checksum جداگانه ثبت شد (`28fe084`). |
| #8 | تست integration مقدار REST را پیش از assert دوباره overwrite می‌کرد و cleanup خروج غیرمنتظره را پنهان می‌کرد. | سناریو و diagnostic child در `0b3a5ee` اصلاح و آزمون‌ها دوباره اجرا شدند. |

یک review مفید، الزاماً bug محصول پیدا نمی‌کند: #3/#4 ایراد assertion بودند و #5 مشکل working directory. ثبت نوع خطا جلوی نتیجه‌گیری غلط درباره TDD را می‌گیرد.

این شاهدها اجرای واقعی دو رابط را تأیید می‌کنند، اما تست subprocess هنوز یک race کوچک در رزرو و آزادسازی loopback port دارد؛ restart عادی است و قطع برق نیست؛ concurrency هم‌زمان چند process را پوشش نمی‌دهد. برای ارائه محصول، این مرزها باید کنار نتیجهٔ مثبت بمانند.

### ارزیابی انتقادی TDD و handoff

TDD بیشترین ارزش را وقتی داشت که آزمون به یک رفتار قابل مشاهده وصل بود: lost update، snapshot نامعتبر، ورودی REST مبهم، نشست MCP و همگامی واقعی دو رابط. زنجیرهٔ RED تأییدشده → پیاده‌سازی → rerun مستقل، شواهد را از ادعای خودِ نویسندهٔ کد جدا کرد. بعضی سناریوهای خطا، restart، concurrency در task، یا integration از ابتدا سبز بودند؛ ثبت GREEN اولیه و خودداری از ساخت RED مصنوعی، تصویر دقیق‌تری از کار داد.

هزینه و محدودیت‌ها هم واقعی بودند. انتظارهای بد در تست #3 و #4 و blind spot تست #8 نشان دادند که TDD تضمین کیفیت assertion نیست؛ review مستقل هنوز لازم است. خطای compile، checksum، مسیر helper، و placeholderها اگر بدون دسته‌بندی ثبت می‌شدند progress رفتاری را گمراه می‌کردند. چند نقش و handoff، قابلیت پیگیری ایجاد کردند ولی هزینهٔ خواندن و انتقال context را بالا بردند. برای اجرای دوم، قرارداد و آزمون هر چرخه را کوچک نگه دار، شواهد را هم‌زمان با رخداد ثبت کن، و قبل از تحویل، خود آزمون و cleanup آن را مستقل بخوان.

### ایجنت‌های واقعی، مدل‌ها و حدود مشاهده‌پذیری

Project Management Agent به‌صورت subagent مستقل ساخته شد و گزارش داد که فایل‌های نقش و protocol مربوط را خوانده است؛ Reporter نیز در همین کار subagent واقعی بود. handoffها، گزارش‌های Test/Developer/Senior و code review مستقل در Git و PR شرح داده شده‌اند. با این حال profile یا commit به‌تنهایی ثابت نمی‌کند هر نام نقش همیشه یک session مستقل داشته است. نام مدل و reasoning effort برای همه نشست‌ها از harness به‌طور مستقل قابل راستی‌آزمایی نبود؛ پس مدل‌های مدنظر سند را به‌عنوان مدل تأییدشدهٔ اجرا معرفی نمی‌کنیم. همچنین گزارش Code Review Agent یا Test Agent با GitHub account approval یکی نیست.

### TestGen و Graphify: سود و tradeoff

TestGen رسمی v0.1.0 پس از بررسی manifest و hash استفاده شد و scaffoldهای Go را ساخت. در تجربهٔ ثبت‌شده نقص خود ابزار پیدا نشد. محدودیت واقعی این بود که scaffold فقط placeholder بود: Test Agent باید رفتار و assertion را تکمیل می‌کرد و Senior باید failure را بررسی می‌کرد. placeholder عمداً شکست‌خورده شاهد RED رفتاری نیست. برای آزمون‌های از ابتدا سبز نیز ابزار یا فرایند نباید با خراب‌کردن محصول شکست مصنوعی بسازد.

Graphify واقعاً برای سه snapshot با commitهای `048b59a`, `53419e7` و `f183567` اجرا شد؛ فایل‌های snapshot در `/tmp/todo-graphify-snapshot`, `/tmp/todo-graphify-issue3` و `/tmp/todo-graphify-integrated` بودند، نه در repository. آخرین graph مربوط به `f183567` شامل ۲۳۰ node، ۶۷۸ edge و ۹ community بود. `graphify explain Service` ارتباط Service با methodها و Store را نشان داد و برای جهت‌یابی در ساختار مفید بود. هیچ نقصی که مستقل از تست یا review توسط Graphify کشف شده باشد ثبت نشده است؛ پس ارزشش را باید «کمک به فهم وابستگی‌ها» دانست، نه تضمین صحت. graph snapshot با تغییر سورس stale می‌شود و برای تحلیل جدید باید refresh شود. در اجرای دوم آن را فقط در تغییر معماری یا ورود به کد ناآشنا به کار ببر و خروجی موقت را به‌عنوان شواهد زنده نگه ندار.

### GenUI آموزشی: داده و تعامل پیشنهادی

این نمونهٔ مستقل برای ساخت یک مرورگر تعاملی retrospective است؛ داده‌ها خلاصهٔ مستند هستند، نه telemetry زنده:

```json
{
  "component": "EngineeringRetrospectiveExplorer",
  "purpose": "مرور شاهد، اصلاح و محدودیت در چرخه‌های واقعی",
  "inputs": {"phase": [1, 2, 3, 4], "issue": [1, 2, 3, 4, 5, 6, 7, 8, 9], "showLimitations": true},
  "outputs": ["lesson", "evidence", "correction", "remaining_limit"],
  "states": ["phase_selected", "issue_selected", "evidence_open", "limitations_open"],
  "sample": {
    "phase": 3,
    "issue": 8,
    "problem": "MCP دوباره مقدار REST را عوض می‌کرد، پیش از آنکه تست مشاهده‌اش را assert کند",
    "correction_commit": "0b3a5ee",
    "evidence": "MCP list_tasks مقدار REST-edited را پیش از MCP edit بررسی می‌کند",
    "remaining_limit": "تست port reserve/release هنوز bind race کوچک دارد"
  },
  "actions": ["select_phase", "select_issue", "toggle_evidence", "toggle_limitations"],
  "accessibility": {"keyboard_navigation": true, "announce_state_changes": true, "color_is_only_signal": false}
}
```

### تمرین و پرسش‌های اجرای دوم

**تمرین عملی:** از Issue #6 یک رفتار بگیر: query تکراری روی endpoint تغییردهنده باید 400 بدهد و داده را عوض نکند. خودت قرارداد کوتاه بنویس، TestGen scaffold بساز، assertion واقعی را اضافه کن، RED را از شکست محصول جدا از compile/setup ثابت کن، handoff به Developer بده، سپس تست را بدون ویرایش مستقل rerun کن. پیش از اعلام GREEN از بازبین بخواه ورودی بدفرمت و assertion را بخواند. پایان تمرین را با commit و شواهد دقیق ثبت کن، نه با درصد پیشرفت.

1. در چه موردی Graphify دید وابستگی را آسان کرد و چرا این مشاهده اثبات correctness نیست؟
2. کدام نقص‌ها را تست اولیه پوشش نداد و review مستقل آشکار کرد؟
3. چطور تشخیص می‌دهی شکست یک تست از رفتار محصول است، نه از setup، checksum یا placeholder؟
4. کدام تضمین concurrency واقعاً برقرار است و چه چیزی خارج از قرارداد باقی مانده؟
5. اگر مدل agent در harness قابل تأیید نیست، در گزارش چه چیزی را می‌توان با اطمینان گفت و چه چیزی باید نامعلوم بماند؟
6. چرا دو run موفق برای `00c88ed` اجازه نمی‌دهد PR #18 یا Issue #9 را تکمیل‌شده اعلام کنیم؟
7. اگر زمان و تعداد handoffها محدود بود، کدام انتقال‌ها را حفظ می‌کنی تا شواهد مستقل از بین نرود؟

## فاز ۴ — Build & Delivery: وضعیت Issue #9

در snapshot بالا، دو اجرای واقعی Actions برای SHA snapshot شاخه `00c88ed50c746cc391c403e5052c3fe591adb22f4713688d74d94d2b5d4ddd59` موفق بودند: [pull_request](https://github.com/mirzawho/example/actions/runs/47539199339) روی merge ref آزمایشی `0bb01c5` و [push](https://github.com/mirzawho/example/actions/runs/47539191912) روی خود head. PR #18 هنوز draft و Issue #9 هنوز باز و `in-progress` بود. بنابراین retrospective فازهای ۱ تا ۳ بر شواهد ادغام‌شده تکیه دارد، اما تحویل نهایی، approvalهای لازم و PDF نهایی هنوز در این یادداشت تأیید نشده‌اند. برای PDF مدیریتی، وضعیت Actions را با SHA و لینک runها ثبت و هنگام انتشار snapshot دوباره بررسی کن.
