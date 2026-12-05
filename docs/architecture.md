# معماری اولیه

داده‌ها در فایل JSON ذخیره می‌شوند. SDK ذخیره‌سازی مسئول خواندن و نوشتن امن داده‌هاست؛ SDK تسک قواعد دامنه را اجرا می‌کند. API و MCP هر دو فقط به SDK تسک متکی‌اند و در یک فرایند از یک Core و Storage مشترک استفاده می‌کنند. سرور مشترک مالک اتصال مسیرهای REST و MCP است.

قراردادهای عمومی هر دو SDK پیش از واگذاری کارهای وابسته مشخص و تأیید می‌شوند. هم‌زمانی، نوشتن امن فایل و رفتار خطا پیش از پیاده‌سازی هر بخش در Issue و handoff مربوط تعیین و با سناریوهای تست تأیید می‌شوند. جزئیات این سند طرح اولیه‌اند، نه شواهد پیاده‌سازی.

## قراردادهای طراحی Issue #2

الزامات PDF و مأموریت: شناسه عددی یکتا و افزایشی و فیلدهای تسک در `product.md`، حذف نرم، ذخیره‌سازی JSON پایدار، فیلتر و صفحه‌بندی؛ API و MCP فقط از SDK تسک استفاده می‌کنند. موارد زیر تصمیم‌های فنی تیم برای اجرای این الزامات هستند، نه جزئیات تصریح‌شده در PDF. این قراردادها هنوز پیاده‌سازی یا اعتبارسنجی نشده‌اند.

### مدل مشترک و SDK ذخیره‌سازی

- مدل مشترک در `internal/domain`: `Task` شامل `ID int64`, `Text string`, `Completed bool`, `CreatedAt time.Time`, `CompletedAt *time.Time`, `Deleted bool`, `DeletedAt *time.Time`. زمان‌های رخ‌نداده `nil` هستند. `Snapshot` شامل `Tasks []Task` و `NextID int64` است؛ `NextID` پس از restart حفظ می‌شود تا شناسه دوباره استفاده نشود. نام کلیدهای JSON تسک `id`, `text`, `completed`, `createdAt`, `completedAt`, `deleted`, `deletedAt` و کلیدهای snapshot به‌ترتیب `tasks` و `nextId` هستند.
- SDK در `internal/storage`: `Open(path string) (*Store, error)`، متدهای `Read() (domain.Snapshot, error)` و `Update(func(*domain.Snapshot) error) error`. `Read` کپی مستقل برمی‌گرداند. `Update` خواندن، اعمال callback روی کپی و ذخیره را زیر قفل همان نمونه انجام می‌دهد؛ خطای callback مانع commit می‌شود.
- هر فرایند یک نمونه Store مشترک برای فایل دارد؛ این قرارداد قفل بین چند فرایند یا چند نمونه مستقل Store روی یک فایل را تضمین نمی‌کند. جایگزینی فایل با فایل موقت در همان دایرکتوری و rename انجام شود. خطای خواندن، JSON خراب یا نوشتن گزارش شود؛ داده خراب بی‌صدا بازنشانی نشود. شکست پیش از rename نباید فایل قبلی را تغییر دهد. خطای پس از rename لزوماً به معنای عدم تغییر نیست؛ تضمین دوام و نتیجه چنین خطایی پیش از پیاده‌سازی عملیات نوشتن دقیق و قابل تست تعیین شود.

### SDK تسک

در `internal/task`، سرویس مشترک عملیات `Create(text string, completed bool) (domain.Task, error)`، `Get(id int64) (domain.Task, error)`، `List(filter Filter, page, perPage int) (Page, error)`، `Edit(id int64, text string, completed *bool) (domain.Task, error)`، `SetCompleted(id int64, completed bool) (domain.Task, error)` و `Delete(id int64) (domain.Task, error)` را ارائه می‌کند. `Filter` دارای `CreatedFrom`, `CreatedTo` از نوع `*time.Time` و `Completed *bool` است؛ nil به معنی عدم اعمال فیلتر است. `Page` شامل `Tasks`, `Page`, `PerPage`, `HasNext`, `Count` است؛ شمارش پس از فیلتر و حذف موارد soft-deleted و پیش از صفحه‌بندی انجام می‌شود. شناسه غایب یا حذف‌شده با `ErrNotFound` و خطاهای ذخیره‌سازی به فراخواننده گزارش می‌شوند. وجود `Get` به معنی تعریف مسیر REST اضافی نیست.

تصمیم‌های تکمیلی: شناسه از ۱، زمان UTC، ترتیب لیست صعودی بر اساس ID، بازه تاریخ شامل هر دو سر، صفحه یا اندازه نامعتبر خطای ورودی. تغییر false به true زمان انجام را ثبت و تغییر true به false آن را پاک می‌کند؛ تکرار همان وضعیت زمان را تغییر نمی‌دهد. مقداردهی پیش‌فرض صفحه و اندازه، قواعد متن خالی و نگاشت دقیق خطاها باید پیش از سناریوهای مربوط در Issue ثبت شوند. این تصمیم‌ها قابلیت بازنگری با ثبت دلیل دارند.
