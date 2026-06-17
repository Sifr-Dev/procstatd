<div align="center">

<img src="assets/banner.svg" alt="procstatd — خادم قياسات Linux من /proc" width="100%">

# procstatd

**خدمة Go تعمل في المقدّمة وتعرض قياسات Linux الحقيقية من `/proc` عبر HTTP، أو خطأً صريحًا.**

</div>

<p align="center">
  <strong>العربية</strong> · <a href="README.md">English</a>
</p>

<div dir="rtl" align="right">

خدمة Linux صغيرة تعرض أرقامًا حقيقية للمعالج والذاكرة وعدد العمليات ومدة التشغيل من
`/proc` بصيغة JSON عبر HTTP. وإن تعذّر قياس رقم ما، تقول ذلك بدل أن تخمّنه.

## التثبيت

```sh
git clone https://github.com/Sifr-Dev/procstatd.git
cd procstatd
go build ./...
go run .
```

اسم الوحدة والملف التنفيذي `procstatd`. وتحتاج Go ونظام Linux فقط، ولا شيء غير ذلك.

## البدء السريع

```sh
go run .
curl -s localhost:8080/health
curl -s localhost:8080/api/sysmon
```

```console
$ curl -s localhost:8080/health
{"status":"ok"}

$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":null,"status":"warming_up"},"memory":{"total_bytes":16564207616,"available_bytes":3308007424,"used_bytes":13256200192,"cache_bytes":3518943232},"processes":433,"system_uptime_seconds":100481,"collected_at":"2025-10-16T05:40:45.608749413Z"}

$ curl -s localhost:8080/api/sysmon
{"cpu":{"usage_percent":4.058338617628408,"status":"available"},"memory":{"total_bytes":16564207616,"available_bytes":3292856320,"used_bytes":13271351296,"cache_bytes":3518967808},"processes":429,"system_uptime_seconds":100482.01,"collected_at":"2025-10-16T05:40:46.617268632Z"}
```

يحتاج استخدام المعالج إلى قراءتين. أول استجابة بعد التشغيل تعرض `warming_up` مع
`usage_percent: null`. وبعدها تحصل على نسبة مئوية، أو على إحدى الحالات التالية
وقيمة النسبة فيها `null`:

| الحالة | المعنى |
|---|---|
| `warming_up` | أول قراءة، ولا شيء للمقارنة معه بعد |
| `unchanged` | لم تتحرك العدادات منذ الطلب السابق |
| `counter_reset` | رجع عدّاد إلى الوراء (إعادة تشغيل أو تصفير) |

وإذا تعذّرت قراءة `/proc` تكون الاستجابة HTTP 503 مع
`{"error":{"code":"telemetry_unavailable",...}}`.

## ما الذي تعرضه

- نسبة انشغال المعالج بين قراءتين، لكل الأنوية معًا.
- الذاكرة بالبايت: الكلية والمتاحة والمستخدمة (`MemTotal - MemAvailable`)
  والمخزّنة مؤقتًا (`Buffers + Cached + SReclaimable`).
- عدد العمليات.
- مدة تشغيل النظام ووقت الجمع بتوقيت UTC بصيغة RFC 3339.

## الإعدادات

| المتغير | الافتراضي | وظيفته |
|---|---|---|
| `SYSMON_ADDR` | `127.0.0.1:8080` | عنوان الاستماع |
| `SYSMON_PROC_ROOT` | `/proc` | مكان قراءة procfs، استخدم مجلد اختبار للفحص |
| `SYSMON_ALLOWED_ORIGINS` | فارغ | أصول المتصفح المسموح بها لـ CORS، مفصولة بفواصل ودون رموز بدل |

العنوان الافتراضي على loopback فقط، فالتشغيل الافتراضي لا يعرّض القياسات للشبكة.
ومع القائمة الافتراضية الفارغة تُحجب صفحات المتصفح من أصول أخرى، بينما تعمل
الطلبات من الأصل نفسه والعملاء غير المتصفحات.

الطريقة `GET` فقط، وغيرها يعطي 405 مع `Allow: GET`. والاستجابات تحمل
`Cache-Control: no-store`، وتتوقف الخدمة بسلاسة عند SIGINT وSIGTERM.

## الحدود

- تعمل في المقدّمة فقط. لا ملف خدمة ولا حاوية ولا TLS ولا جامع بعيد.
- المعالج بالمجموع فقط. لا مقاييس لكل نواة أو عملية أو قرص أو شبكة أو حاويات.
- رقم الذاكرة المؤقتة هو `Buffers + Cached + SReclaimable` وليس نموذجًا كاملًا
  للذاكرة.
- يختلف procfs بحسب النواة وبيئة العزل. وإن تعذّرت قراءته تحصل على 503 وليس على
  بيانات مختلفة.
- القياسات حسّاسة. وجّه `SYSMON_ADDR` إلى واجهة محددة واضبط قائمة أصول صريحة قبل
  إتاحتها خارج localhost.
- لا مصادقة ولا تحديد معدل ولا تسجيل للطلبات يتجاوز سجلات التشغيل والإيقاف
  والأخطاء.

## ما لا يفعله

- لا نقطة Prometheus ولا OpenMetrics.
- لا مقاييس لكل نواة أو عملية أو قرص أو شبكة.
- لا سجل تاريخي، بل اللقطة الحالية فقط.
- لا ملف systemd ولا صورة حاوية.
- لا TLS ولا مصادقة بالرمز.

## الأداء

يستغرق الطلب نحو 1.5 مللي ثانية (الوسيط 1.441 على 200 طلب من عميل واحد) وتستهلك
الخدمة نحو 18 ميغابايت. الجهاز والطريقة في
[docs/benchmarks.md](docs/benchmarks.md).

## الاختبار

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go build ./...
```

```console
$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/procstatd	1.012s
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.015s
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.016s
```

23 اختبار Go مع كاشف السباقات، والتغطية 88.8% في `internal/api` و80.0% في
`internal/telemetry` و74.4% إجمالًا. وتغطي اختبارات المجلدات التجريبية الفروق
الصحيحة، وأول قراءة، والعدادات الثابتة، والتصفير الجزئي والسالبة، والمدخلات
التالفة، واختفاء العمليات وأخطاء الصلاحيات، والأصول الدقيقة، وتقييد الطرق، وفشل
الجمع. السجل في [docs/verification.md](docs/verification.md) والبنية في
[docs/architecture.md](docs/architecture.md).

## الترخيص

MIT، انظر [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="علامة Negative" width="40" height="40"><br>
  <a href="README.md">English</a>
</p>

</div>
