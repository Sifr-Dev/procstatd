<div dir="rtl" align="right">

[English](../architecture.md) | **العربية**

# البنية

procstatd عملية Go واحدة بثلاث طبقات: حزمة تحليل فوق procfs، ومعالج HTTP، و`main`
صغير يصلها بمستمع. ولا توجد حلقة أخذ عيّنات في الخلفية ولا ذاكرة مؤقتة. فالعمل يحدث
داخل الطلب الذي ينتظر لقطة.

```text
main.go
├── reads SYSMON_ADDR, SYSMON_PROC_ROOT and SYSMON_ALLOWED_ORIGINS
├── builds one telemetry.Collector and one api.Handler
└── owns the listener, timeouts and graceful shutdown

internal/telemetry
├── opens and parses /proc/stat, /proc/meminfo and /proc/uptime
├── counts numeric directories under the procfs root
└── keeps the previous aggregate CPU counters and classifies the delta

internal/api
├── routes GET /health and GET /api/sysmon
├── enforces GET plus an exact Origin allowlist
└── serialises snapshots and error bodies as JSON
```

## الجامعات

يحمل `telemetry.Collector` جذر procfs وعيّنة المعالج الإجمالية السابقة. وينفّذ
`Collect` أربع قراءات بالترتيب ويعيد `telemetry.Snapshot` أو خطأً يسمّي الإدخال
الفاشل. وتغطي القراءات الأربع المعالج والذاكرة والعمليات ومدة التشغيل.

### المعالج

يمسح `readCPUTotal` الملف `/proc/stat` بحثًا عن السطر الإجمالي الذي حقله الأول
`cpu`. ويشترط تسعة حقول على الأقل ويحلّل user وnice وsystem وidle وiowait وirq
وsoftirq وsteal. ويُحلَّل guest وguest_nice عند وجودهما ويُحفظان للاكتمال، لكنهما
لا يُضافان إلى الإجمالي لأن Linux يحسب زمن guest أصلًا داخل user وnice.

```text
total = user + nice + system + idle + iowait + irq + softirq + steal
busy  = total - idle - iowait
usage = (busy_now - busy_prev) / (total_now - total_prev) * 100
```

لا يخزّن الجامع إلا مجموعة العدّادات الأحدث. ويقارن `cpuUtilization` المجموعة
الجديدة بالسابقة ويعيد إحدى أربع حالات:

- `warming_up`: لا توجد مجموعة سابقة.
- `available`: فرق الإجمالي موجب وكل مكوّن غير متناقص.
- `unchanged`: مجموعتا العدّادات متطابقتان، ففرق الإجمالي صفر.
- `counter_reset`: تراجع الإجمالي أو أي مكوّن متتبَّع. ويُهمل الفرق وتصبح المجموعة
  الحالية خط الأساس الجديد.

`usage_percent` مؤشر، فتُسلسل الحالات الثلاث غير القياسية كـ `null` صريح في JSON
بدلًا من صفر مضلِّل. وتُقيَّد النتيجة في المدى 0 إلى 100 بعد الحساب.

### الذاكرة

يشترط `readMemory` الحقول `MemTotal` و`MemAvailable` و`Cached`. ويستخدم `Buffers`
و`SReclaimable` عند وجودهما ويعامل الغائب منهما كصفر. ويجب أن تحمل القيم وحدة
`kB` أو `B`؛ وتُضرب `kB` في 1024 مع فحص للطفح. و`used_bytes` هو
`MemTotal - MemAvailable`، و`cache_bytes` هو `Buffers + Cached + SReclaimable`
بجمع مفحوص. والحقل المطلوب الغائب أو الوحدة غير المدعومة أو
`MemAvailable > MemTotal` تُفشل الاستقاء.

### العمليات

يقرأ `countProcesses` دليل جذر procfs مرة واحدة ويعدّ المدخلات التي يُحلَّل اسمها
كعدد صحيح غير سالب غير صفري ويكون نوعها دليلًا. ويُفحص كل مدخل رقمي بـ
`DirEntry.Info`. والمدخل الذي اختفى بين `readdir` و`stat`، أو يعيد خطأ إذن،
يُتخطى. وأي خطأ فحص آخر يُفشل الاستقاء.

وهذا يعدّ مدخلات أدلة العمليات، لا الخيوط. فالخيوط تعيش تحت `/proc/<pid>/task`
ولا تُقرأ.

### مدة التشغيل

يقرأ `readSystemUptime` الملف `/proc/uptime` ويحلّل الحقل الأول كعدد عشري محدود
غير سالب. ويرفض NaN واللانهاية والقيم السالبة.

## أخذ العيّنات

تُجمع اللقطة عند الطلب. ويأخذ `Collect` قفل الجامع للاستقاء كله، فلا يستطيع طلبا
HTTP متزامنان تشابك تحديثات عدّادات المعالج أو مشاركة خط أساس محدَّث جزئيًا.
ولذلك تتسلسل الطلبات عند الجامع، بينما يبقى بقية مكدّس HTTP متزامنًا.

يُلتقط `collected_at` في بداية الاستقاء بـ `time.Now().UTC()`. وتحدث القراءات
الأربع بعد ذلك الطابع الزمني وليست لقطة نواة ذرّية: فقد تبدأ عملية أو تخرج بين
قراءة الدليل وقراءة مدة التشغيل. والقيم متسقة بما يكفي للقطة مراقبة، وكل واحدة
منها حقيقية.

لا يوجد سجل ولا نافذة متوسط. فالنسبة المئوية للمعالج تعكس الفاصل بين طلبين، أيًّا
كان. فالعميل الذي يستطلع مرة في الدقيقة يرى متوسط دقيقة؛ والعميل الذي يستطلع مرتين
في الميلي ثانية يحصل على فرق ضئيل أو `unchanged` أو نسبة مثقلة بالضجيج.

## سطح HTTP

```text
GET     /health      200 {"status":"ok"}
GET     /api/sysmon  200 snapshot
OPTIONS /api/sysmon  204 allowed origin, 405 missing origin or method, 403 blocked origin
*       any route    405 with Allow: GET
```

لا يلمس `/health` ملفات procfs، فيبقى `200` بينما يبلّغ `/api/sysmon` عن `503`
لأن ملفًا مطلوبًا غائب أو مشوَّه. ويضبط `/api/sysmon` الترويسة
`Cache-Control: no-store` قبل أي قرار. والأخطاء تستخدم شكل جسم واحد:

```json
{"error":{"code":"telemetry_unavailable","message":"system telemetry is temporarily unavailable"}}
```

والرموز هي `method_not_allowed` و`forbidden` و`telemetry_unavailable`. وتُسجَّل
أخطاء الجمع الداخلية بـ `slog` ولا تُضمَّن في الاستجابة.

CORS بحث في مجموعة دقيقة. ولا تُضاف قيم `Origin` إلا عندما يطابق المخطط والمضيف
كاملين مدخلًا من `SYSMON_ALLOWED_ORIGINS`؛ وتُضبط `Vary: Origin` كلما وُجدت ترويسة
`Origin`. والطلبات بلا `Origin` تُخدم عادةً. والفحص يحمي قراءات المتصفح لا الشبكة؛
فالعميل غير المتصفحي يستطيع مع ذلك استدعاء نقطة النهاية.

يضبط الخادم مهلة 5 ثوانٍ لقراءة الترويسات، ومهلة 10 ثوانٍ للقراءة والكتابة، ومهلة
خمول 60 ثانية، وسقف ترويسات 1 MiB. وينشئ المستمع بـ `net.Listen` قبل الخدمة، فيُعاد
فشل الارتباط من `run` ويُسجَّل قبل قبول أي طلب. وتطلق SIGINT وSIGTERM
`Server.Shutdown` بمهلة 10 ثوانٍ.

## حدود الحزم

تملك `internal/telemetry` كل معرفة procfs ولا تستورد شيئًا من HTTP. وتعتمد
`internal/api` على واجهة `Collector`، لا على الجامع الملموس، فتقدّم الاختبارات
اللقطات والأعطال مباشرة. ويملك `main` تحليل البيئة وبناء المستمع ودورة حياة
العملية. وجذر procfs وسيطة للباني، فتمرر اختبارات التسجيلات شجرة مؤقتة مباشرة؛
ويضبط الخفير الوسيطة نفسها من `SYSMON_PROC_ROOT`.

</div>
