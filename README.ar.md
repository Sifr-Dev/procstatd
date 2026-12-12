<div align="center">

# procstatd

<p align="center"><img src="assets/brand/product.svg" alt="procstatd" width="64" height="64"></p>

```text
████  ████   ███   ████  ████ █████  ███  █████ ████
█   █ █   █ █   █ █     █       █   █   █   █   █   █
████  ████  █   █ █      ███    █   █████   █   █   █
█     █  █  █   █ █         █   █   █   █   █   █   █
█     █   █  ███   ████ ████    █   █   █   █   ████
```

**خدمة Go تعمل في المقدّمة وتعرض قياسات Linux الحقيقية من `/proc` عبر HTTP، أو خطأً صريحًا.**

</div>

<p align="center">
  <strong>العربية</strong> · <a href="README.md">English</a>
</p>

<div dir="rtl" align="right">

تقرأ procstatd نظام ملفات العمليات في النواة عند كل طلب، وتعيد لقطة JSON واحدة
لانشغال المعالج الكلي والذاكرة وعدد العمليات ومدة تشغيل النظام. كل رقم يُقاس في
الطلب نفسه الذي يعيده. وإذا غاب مدخل أو تعذّرت قراءته، يعيد المسار خطأً صريحًا
بدل قيمة مختلقة.

## ما تقيسه

| الحقل | المصدر | طريقة الحساب |
|---|---|---|
| `cpu.usage_percent` | السطر `cpu` المجمّع في `/proc/stat` | وقت الانشغال مقسومًا على الوقت الكلي بين طلبين متتاليين |
| `memory.total_bytes` | `MemTotal` في `/proc/meminfo` | القيمة محوّلة من KiB إلى بايت |
| `memory.available_bytes` | `MemAvailable` في `/proc/meminfo` | القيمة محوّلة من KiB إلى بايت |
| `memory.used_bytes` | الحقلان السابقان | `MemTotal - MemAvailable` |
| `memory.cache_bytes` | `/proc/meminfo` | `Buffers + Cached + SReclaimable` محوّلة من KiB إلى بايت |
| `processes` | المجلدات تحت `/proc` | أسماء المجلدات الرقمية غير `0` |
| `system_uptime_seconds` | `/proc/uptime` | الحقل الأول |
| `collected_at` | ساعة النظام | بداية الجمع، بتوقيت UTC وصيغة RFC 3339 بالنانو ثانية |

يُقرأ سطر المعالج كحقول user وnice وsystem وidle وiowait وirq وsoftirq
وsteal. ووقت الضيوف محسوب أصلًا داخل user في Linux، لذلك يُقرأ guest
وguest_nice ولا يُضافان مرة ثانية. ووقت الانشغال هو الوقت الكلي ناقص idle
وiowait.

نسبة المعالج فرق بين قراءتين، لذلك لا تحمل أول لقطة نسبة:

| `cpu.status` | `usage_percent` | المعنى |
|---|---|---|
| `warming_up` | `null` | أول قراءة، ولا توجد عدّادات سابقة للمقارنة |
| `available` | رقم من 0 إلى 100 | أنتجت القراءتان فرقًا صالحًا |
| `unchanged` | `null` | كل العدّادات متطابقة، فلم يمر وقت بين القراءتين |
| `counter_reset` | `null` | تراجع عدّاد إلى الوراء، فيُهمل الفرق |

## التثبيت

```sh
go install github.com/Sifr-Dev/procstatd@latest
```

يُثبَّت الملف التنفيذي باسم `procstatd` في `$(go env GOPATH)/bin`. ويحتاج
البناء إلى Go 1.26.3 أو أحدث، ويحتاج التشغيل إلى Linux. لا توجد حزمة في سجل
ولا وحدة خدمة جاهزة.

## البدء السريع

سُجّلت المخرجات التالية على Linux 7.3.6 مع Go 1.27.4. ويُستخدم المنفذ 18080
عبر `SYSMON_ADDR`، والافتراضي هو `127.0.0.1:8080`.

```console
$ go install github.com/Sifr-Dev/procstatd@latest
$ SYSMON_ADDR=127.0.0.1:18080 "$(go env GOPATH)/bin/procstatd"
{"time":"2025-10-30T07:23:17.474664349+02:00","level":"INFO","msg":"system telemetry daemon listening","address":"127.0.0.1:18080"}
```

ثم اسألها من طرفية أخرى:

```console
$ curl -s -i http://127.0.0.1:18080/health
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 15

{"status":"ok"}

$ curl -s -i http://127.0.0.1:18080/api/sysmon
HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 266

{"cpu":{"usage_percent":null,"status":"warming_up"},"memory":{"total_bytes":16564207616,"available_bytes":9321992192,"used_bytes":7242215424,"cache_bytes":8070709248},"processes":1508,"system_uptime_seconds":185833.57,"collected_at":"2025-10-30T05:23:18.174723524Z"}

$ curl -s -i http://127.0.0.1:18080/api/sysmon
HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 279

{"cpu":{"usage_percent":10.301507537688442,"status":"available"},"memory":{"total_bytes":16564207616,"available_bytes":9321762816,"used_bytes":7242444800,"cache_bytes":8071663616},"processes":1508,"system_uptime_seconds":185834.09,"collected_at":"2025-10-30T05:23:18.687271914Z"}
```

يهيّئ الطلب الأول عدّادات المعالج. ويعيد كل طلب بعده نسبة مئوية، أو
`unchanged`، أو `counter_reset`.

## واجهة HTTP

| المسار | الطريقة | الاستجابة |
|---|---|---|
| `/health` | `GET` | `200 {"status":"ok"}` دون قراءة procfs |
| `/api/sysmon` | `GET` | `200` مع اللقطة |
| `/api/sysmon` | `OPTIONS` | `204` لأصل متصفح مسموح، و`405` بلا أصل أو بطريقة غير GET، و`403` لأصل محجوب |
| أي مسار | طرق أخرى | `405` مع `Allow: GET` |

يضع `/api/sysmon` الرأس `Cache-Control: no-store`. ولا يخدم طلب متصفح من أصل
آخر ما لم يطابق رأس `Origin` القائمة الدقيقة. والطلبات التي لا تحمل `Origin`،
ومنها `curl`، لا تخضع لهذا الفحص.

```console
$ curl -s -i -X POST http://127.0.0.1:18080/api/sysmon
HTTP/1.1 405 Method Not Allowed
Allow: GET
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:23:18 GMT
Content-Length: 70

{"error":{"code":"method_not_allowed","message":"method not allowed"}}
```

## الإعدادات

| المتغير | الافتراضي | وظيفته |
|---|---|---|
| `SYSMON_ADDR` | `127.0.0.1:8080` | عنوان الاستماع |
| `SYSMON_PROC_ROOT` | `/proc` | جذر procfs، مفيد للمجلدات التجريبية والاختبار |
| `SYSMON_ALLOWED_ORIGINS` | فارغ | أصول دقيقة مفصولة بفواصل، مثل `https://example.com` |

يجب أن يتضمن الأصل المخطط والمضيف، وألا يحوي رموز بدل أو بيانات اعتماد أو
مسارًا أو استعلامًا أو جزءًا. ومع القائمة الفارغة لا يُسمح لأي أصل آخر بقراءة
الاستجابة من المتصفح.

## عند غياب ملف

كل مدخل مطلوب. وإذا تعذّر فتح `/proc/stat` أو `/proc/meminfo` أو
`/proc/uptime` أو تحليله، يعيد `/api/sysmon` الحالة `503` مع
`telemetry_unavailable`. ويُكتب الخطأ التفصيلي في سجل العملية لا في الاستجابة.
ويبقى `/health` عند `200` لأنه لا يقرأ procfs.

```console
$ SYSMON_ADDR=127.0.0.1:18081 SYSMON_PROC_ROOT=/nonexistent/proc "$(go env GOPATH)/bin/procstatd"
{"time":"2025-10-30T07:02:07.387347276+02:00","level":"INFO","msg":"system telemetry daemon listening","address":"127.0.0.1:18081"}

$ curl -s http://127.0.0.1:18081/health
{"status":"ok"}

$ curl -s -i http://127.0.0.1:18081/api/sysmon
HTTP/1.1 503 Service Unavailable
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Date: Wed, 02 Dec 2026 05:02:07 GMT
Content-Length: 98

{"error":{"code":"telemetry_unavailable","message":"system telemetry is temporarily unavailable"}}
```

يسجّل السجل `read CPU counters: open /nonexistent/proc/stat: no such file or
directory`. ويؤدي غياب `MemAvailable` أو عدّاد تالف أو مدة تشغيل ليست رقمًا
منتهيًا إلى النتيجة نفسها.

## الأداء

استغرق جمع لقطة واحدة من `/proc` الحقيقي وسيطًا **1.447 مللي ثانية** عند 671
عملية ظاهرة، واستغرق مسح مجلدات العمليات **1.389 مللي ثانية**، أي 96 بالمئة
منه. وفي تشغيل سابق عند 457 إلى 464 عملية كان الوسيط **0.997 مللي ثانية**.
وقاس حلقة من 200 طلب وسيطًا **2.159 مللي ثانية** (p99 عند 8.654 مللي ثانية)
عند 568 إلى 571 عملية. ويتغير الرقم مع عدد العمليات وحمل الجهاز، والطريقة وكل
التشغيلات في [docs/benchmarks.md](docs/benchmarks.md).

## الحدود

- **Linux فقط وقت التشغيل.** الجامع يقرأ procfs. وعلى نظام آخر تبدأ العملية
  وتعيد `503` من `/api/sysmon`.
- **لا يقرأ cgroups.** يقرأ `/proc` لا `/sys/fs/cgroup`. ولا تُطبَّق حدود
  cgroup v1 أو v2، لذلك قد تعرض حاوية بلا procfs مثبت عبر lxcfs ذاكرة المضيف
  ومعالجه.
- **لا يكتشف الحاويات.** تتبع القيم مساحات الأسماء وتركيب procfs التي تراها
  العملية. فعدد العمليات يتبع مساحة أسماء PIDs، بينما لا يتبعها المعالج
  والذاكرة في الغالب.
- **المعالج مجمّع فقط.** لا مقاييس لكل نواة أو عملية أو قرص أو شبكة.
- **الذاكرة المؤقتة مجموع، وليست نموذجًا كاملًا للذاكرة.**
- **يعمل في المقدّمة فقط.** لا TLS ولا مصادقة ولا تحديد معدل ولا سجل تاريخي
  ولا نقطة Prometheus ولا وحدة systemd ولا صورة حاوية.

التفصيل في [docs/limits.md](docs/limits.md)، وتصميم الجامع وواجهة HTTP في
[docs/architecture.md](docs/architecture.md)، وسجل الاختبار في
[docs/verification.md](docs/verification.md).

وهذه الصفحات نفسها بالعربية في [docs/ar/](docs/ar/)، صفحة لكل صفحة إنجليزية.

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
ok  	github.com/Sifr-Dev/procstatd	1.009s
ok  	github.com/Sifr-Dev/procstatd/internal/api	1.013s
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	1.025s
$ go tool cover -func=coverage.out | tail -1
total:									(statements)		74.4%
```

24 دالة اختبار و21 اختبارًا فرعيًا مع كاشف السباقات. والتغطية 88.8 بالمئة في
`internal/api` و80.0 بالمئة في `internal/telemetry` و74.4 بالمئة إجمالًا.
ويعمل اختبار `/proc` الحقيقي على Linux ويتخطى نفسه حين يتعذّر الوصول إلى
procfs. وتغطي الاختبارات التجريبية الفروق الصالحة، والعدّادات المتطابقة،
والتصفير الجزئي والسلبي، والمدخلات التالفة، واختفاء العمليات وأخطاء
الصلاحيات، والأصول الدقيقة، وتقييد الطرق، وفشل الجمع. وما لم يُغطَّ ضد نواة
حقيقية مذكور في [docs/verification.md](docs/verification.md).

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/procstatd/">procstatd</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## الترخيص

MIT، انظر [LICENSE](LICENSE).

</div>
