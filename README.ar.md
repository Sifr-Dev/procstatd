<div align="center">

<img src="assets/banner.svg" alt="procstatd — خادم قياسات /proc" width="100%">

# procstatd

**خدمة Go تعمل في المقدمة وتُبلّغ عن قياسات حقيقية من `/proc` في Linux عبر HTTP، أو عن خطأ صريح.**

</div>

<p align="center">
  <strong>العربية</strong> · <a href="README.md">English</a>
</p>

<div dir="rtl" align="right">

> لا يخترع `procstatd` نسبة استخدام معالج أبدًا. إن لم يتقدّم العدّاد قال ذلك
> صراحةً، وإن تعذّرت قراءة procfs أعاد `503`.

## نظرة عامة

يقرأ عدّادات المعالج الإجمالية، و`/proc/meminfo`، وعدد مجلدات العمليات،
و`/proc/uptime`، ثم يخدم هذه اللقطة كـ JSON من خادم HTTP صغير مكتوب بـ Go.
استخدام المعالج هو فرق زمن الانشغال بين عيّنتين متتاليتين؛ لذلك يُبلّغ الطلب
الأول عن `warming_up`، وتُبلّغ العدّادات المتطابقة عن `unchanged`، والعدّادات
التراجعية عن `counter_reset`، وكلها بقيمة `usage_percent: null` بدل رقم مُختلق.

اسم الوحدة والملف التنفيذي كلاهما `procstatd`.

## المتطلبات

- Go 1.26.3 (نسخة `go.mod` وCI). تم التحقق محليًا على `go1.27.4`.
- Linux مع procfs قابلة للقراءة (يمكن استبدال جذرها للاختبار).

## البناء والتشغيل

```sh
git clone https://github.com/Sifr-Dev/procstatd.git
cd procstatd
go build -o procstatd .
./procstatd
```

أو مباشرة دون بناء صريح:

```sh
go run .
```

## البدء السريع

```sh
curl -s localhost:8080/health
curl -s localhost:8080/api/sysmon
```

مخرج واقعي من هذا الجهاز (الطلب الأول ثم الثاني):

```console
$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":null,"status":"warming_up"},"memory":{"total_bytes":16564207616,"available_bytes":9773846528,"used_bytes":6790361088,"cache_bytes":8584863744},"processes":390,"system_uptime_seconds":2564.88,"collected_at":"2025-04-16T18:10:23.861619835Z"}
$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":5.159235668789809,"status":"available"},"memory":{...},"processes":387,"system_uptime_seconds":2565.89,"collected_at":"2025-04-16T18:10:24.869592088Z"}
```

## الاستخدام

### نقاط النهاية

| الطريقة | المسار | النجاح | ملاحظات |
|---|---|---|---|
| `GET` | `/health` | `200` مع `{"status":"ok"}` | فحص حياة بسيط |
| `GET` | `/api/sysmon` | `200` مع لقطة القياسات | `Cache-Control: no-store` |
| `OPTIONS` | `/api/sysmon` | `204` لأصل مسموح | تمهيد CORS فقط |
| غير ذلك | أي مسار | `405` مع `Allow: GET` | للطلبات المدعومة بغير طريقة صحيحة |

أي طلب يحمل ترويسة `Origin` غير موجودة في القائمة المسموحة يعيد `403` بالرمز
`forbidden`، و`OPTIONS` بدون `Origin` يعيد `405`.

### شكل لقطة `/api/sysmon`

| الحقل | النوع | المعنى |
|---|---|---|
| `cpu.usage_percent` | `number \| null` | نسبة الانشغال بين عيّنتين، أو `null` |
| `cpu.status` | `string` | `warming_up` أو `available` أو `unchanged` أو `counter_reset` |
| `memory.total_bytes` | `number` | `MemTotal` بالبايت |
| `memory.available_bytes` | `number` | `MemAvailable` |
| `memory.used_bytes` | `number` | `MemTotal - MemAvailable` |
| `memory.cache_bytes` | `number` | `Buffers + Cached + SReclaimable` |
| `processes` | `number` | عدد المجلدات الرقمية تحت جذر procfs |
| `system_uptime_seconds` | `number` | من `/proc/uptime`، لا زمن تشغيل العملية |
| `collected_at` | `string` | طابع زمني RFC 3339 بتوقيت UTC |

عند فشل الجمع يعود `503` بجسم ثابت الشكل:

```json
{"error":{"code":"telemetry_unavailable","message":"..."}}
```

## الإعدادات

| المتغير | الافتراضي | الغرض |
|---|---|---|
| `SYSMON_ADDR` | `:8080` | عنوان استماع HTTP |
| `SYSMON_PROC_ROOT` | `/proc` | جذر procfs، قابل للحقن لاختبارات التركيبات |
| `SYSMON_ALLOWED_ORIGINS` | فارغ | أصول متصفح صريحة مفصولة بفواصل |

- قائمة الأصول الفارغة تمنع أي وصول عابر للأصول من المتصفح؛ الطلبات من نفس
  الأصل بلا ترويسة `Origin` تظل تعمل.
- الأصول تُطابق مطابقة تامة: مخطط `http(s)` ونطاق فقط، بلا `*` ولا بيانات
  اعتماد ولا مسارات ولا استعلامات.
- يوجد أيضًا مهلات داخلية: `5s` لقراءة الترويسات، `10s` للقراءة والكتابة، `60s`
  للخمول، وإيقاف رشيق عند `SIGINT`/`SIGTERM`.

## البنية

```text
main.go
├── يضبط جذر procfs والمستمع وقائمة الأصول الصريحة
├── يربط جامع قياسات واحدًا بمعالج HTTP واحد
└── يشغّل خادمًا بمهلات وإيقافًا رشيقًا

internal/telemetry
├── يحلّل عدّادات المعالج ويحسب الفروق المتتالية
├── يحلّل دلالات الذاكرة وزمن تشغيل النظام
└── يعدّ مجلدات العمليات متجاوزًا سباقات الاختفاء

internal/api
├── يقيّد الطرق ويُخرج JSON ثابت الشكل
├── يفرض قائمة أصول CORS الصريحة
└── يعيد استجابة «غير متاح» صريحة عند فشل الجمع
```

## التحقق

```sh
test -z "$(gofmt -l .)"
go mod tidy && git diff --exit-code -- go.mod go.sum
go vet ./...
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go build ./...
```

نتيجة التشغيل على هذا الجهاز (2025-04-16، Go 1.27.4):

```text
ok  github.com/Sifr-Dev/procstatd/internal/api        88.8% تغطية
ok  github.com/Sifr-Dev/procstatd/internal/telemetry  80.0% تغطية
total: 73.4% من العبارات
21 اختبارًا (9 لـ api و12 لـ telemetry) مع -race، 0 فشل
```

## استكشاف الأخطاء وإصلاحها

| العَرَض | السبب | المعالجة |
|---|---|---|
| `usage_percent` دائمًا `null` مع `warming_up` | لا توجد عيّنة سابقة | اطلب `/api/sysmon` مرتين بفاصل زمني |
| `status: counter_reset` | تراجعت عدّادات kernel (إعادة تشغيل أو تصفير) | تجاهل العيّنة وانتظر العيّنة التالية |
| `503 telemetry_unavailable` | تعذّرت قراءة procfs | تحقق من الصلاحيات ووجود `/proc` أو من قيمة `SYSMON_PROC_ROOT` |
| `listen on :8080` ثم خروج `1` | المنفذ مستخدم | غيّر `SYSMON_ADDR` |
| خطأ عند الإقلاع في تحليل الأصول | قيمة `SYSMON_ALLOWED_ORIGINS` غير صالحة | استخدم أصولًا كاملة مثل `https://example.com` فقط |
| المتصفح يحجب الطلب | الأصل غير مسموح | أضف الأصل صراحةً إلى `SYSMON_ALLOWED_ORIGINS` |
| عدد العمليات يتغيّر بين طلبين | عمليات تُنشأ وتنتهي أثناء المسح | سلوك متوقّع، لا خطأ |

## قيود معروفة

- عملية في المقدمة فقط: لا daemonising ولا وحدة خدمة ولا TLS ولا جامع بعيد.
- قياسات المعالج إجمالية فقط: لا لكل نواة، ولا لكل عملية، ولا أقراص أو شبكة.
- استخدام المعالج يحتاج عيّنتين؛ أول استجابة بعد الإقلاع `warming_up` بالتصميم.
- القياسات حسّاسة: اربط الخدمة بواجهة موثوقة واضبط قائمة أصول صريحة قبل
  كشفها خارج localhost.
- لا مصادقة ولا تحديد معدل ولا سجل طلبات يتجاوز سجلات الإقلاع والإيقاف والأخطاء.

## التوثيق الإنجليزي

- [README.md](README.md) — النظرة العامة والقدرات والقياسات والقيود.
- [LICENSE](LICENSE) — رخصة MIT.

## الترخيص

MIT. راجع [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="علامة Negative" width="40" height="40"><br>
  جزء من محفظة <strong>Negative</strong> · <a href="README.md">English</a>
</p>

</div>
