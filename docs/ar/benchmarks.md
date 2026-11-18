<div dir="rtl" align="right">

[English](../benchmarks.md) | **العربية**

# قياسات الأداء

قياسان: تكلفة استقاء واحد من الجامع، وزمن الذهاب والعودة لطلب HTTP واحد. وكلاهما
يُشغَّل على `/proc` الحيّ على مضيف واحد، مع الخادم والعميل على الجهاز نفسه.

- **الجهاز:** AMD Ryzen 7 7435HS (8 أنوية، 16 خيطًا)، و15 GiB ذاكرة، وLinux
  7.3.6-zen1-1-zen، وGo 1.27.4، و`go build` الافتراضي.
- **الحمل:** 671 دليل عملية مرئي عند بدء قياس الاستقاء، و568 إلى 571 أثناء قياس
  الطلب، وجسم JSON بحجم 262 بايت.
- **الطريقة:** قياس أداء Go للجامع، ثم 200 طلب متسلسل من Python `urllib` بعميل
  واحد وبلا تزامن.

المضيف مشترك. وقد تغيّر عدد العمليات والحمل بين التشغيلات، فتشمل القياسات أدناه
تشغيل استقاء ثانيًا بعدد عمليات أقل لإظهار الاعتماد.

## استقاء واحد

يستدعي قياس الأداء `Collect` مرارًا على `/proc`:

```console
$ go test -run '^$' -bench 'BenchmarkCollectRealProc|BenchmarkCountProcessesRealProc' -benchtime=2s -count=5 ./internal/telemetry
goos: linux
goarch: amd64
pkg: github.com/Sifr-Dev/procstatd/internal/telemetry
cpu: AMD Ryzen 7 7435HS
BenchmarkCollectRealProc-16           	    1569	   1456953 ns/op	  258649 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1714	   1430338 ns/op	  258652 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1635	   1442632 ns/op	  258687 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1578	   1447476 ns/op	  258699 B/op	    3614 allocs/op
BenchmarkCollectRealProc-16           	    1660	   1453493 ns/op	  258790 B/op	    3616 allocs/op
BenchmarkCountProcessesRealProc-16    	    1704	   1347109 ns/op	  246334 B/op	    3530 allocs/op
BenchmarkCountProcessesRealProc-16    	    1770	   1388740 ns/op	  246587 B/op	    3534 allocs/op
BenchmarkCountProcessesRealProc-16    	    1720	   1389140 ns/op	  246992 B/op	    3540 allocs/op
BenchmarkCountProcessesRealProc-16    	    1768	   1389773 ns/op	  246480 B/op	    3533 allocs/op
BenchmarkCountProcessesRealProc-16    	    1726	   1362958 ns/op	  245946 B/op	    3525 allocs/op
PASS
ok  	github.com/Sifr-Dev/procstatd/internal/telemetry	25.249s
```

الوسيطات على التشغيلات الخمسة:

| القياس | الزمن | الحجز |
|---|---:|---:|
| الاستقاء الكامل، أربعة إدخالات procfs | 1.447 ms | 259 KB، 3614 كائنًا |
| مسح أدلة العمليات | 1.389 ms | 246 KB، 3533 كائنًا |

المسح 96 في المئة من الاستقاء. فهو يقرأ جذر procfs مرة واحدة ويستدعي `Info()` على
كل مدخل رقمي، فتكلفته خطية في عدد معرّفات PID المرئية. وتستحوذ قراءات الملفات
الثلاث على 0.058 ms المتبقية.

وتشغيل أسبق عند 457 إلى 464 عملية مرئية أعطى وسيطًا 0.997 ms للاستقاء الكامل
و0.936 ms للمسح. وأضافت أدلة العمليات الـ 210 الإضافية في التشغيل أعلاه نحو
0.45 ms، أي قرابة 2.1 ميكروثانية لكل دليل. وهذه النسبة متسقة مع قراءة دليل واحدة
وstat واحد لكل PID.

## طلب واحد

أطلق تشغيل الطلبات 200 استدعاء `GET /api/sysmon` متسلسل على المنفذ 18080 بينما
كانت 568 إلى 571 عملية مرئية:

```console
$ python3 - <<'PY'
import statistics, time, urllib.request
url = "http://127.0.0.1:18080/api/sysmon"
times = []
for _ in range(200):
    t0 = time.perf_counter()
    with urllib.request.urlopen(url) as r:
        body = r.read()
    times.append((time.perf_counter() - t0) * 1000)
times.sort()
print(f"n={len(times)} p50 {statistics.median(times):.3f} ms "
      f"p99 {times[int(0.99*len(times))]:.3f} ms max {times[-1]:.3f} ms")
print(f"mean {sum(times)/len(times):.3f} ms, last body {len(body)} bytes")
PY
n=200 p50 2.159 ms p99 8.654 ms max 20.737 ms
mean 2.366 ms, last body 262 bytes
```

وبلّغت عملية الخادم عن 16.7 MB مقيمة بعد تلك الطلبات.

يشمل وسيط الطلب الاستقاء ومكدّس HTTP وترميز JSON ورحلة الذهاب والعودة عبر الواجهة
الحلقية وعميل Python. وقد جرى بعدد عمليات أقل من قياس الاستقاء أعلاه، فليس الفرق
بين 2.159 ms و1.447 ms مقياسًا نظيفًا لكلفة HTTP. ويشمل p99 والحد الأقصى ضجيج
المجدول من بقية الجهاز.

وتشغيل طلبات أسبق عند 468 عملية مرئية قاس p50 1.437 ms، وp99 3.415 ms، ومتوسط
1.587 ms، و16.7 MB مقيمة. والمدى 1.4 إلى 2.2 ms هو الانتشار الملاحظ على هذا
المضيف عبر نحو 100 عملية وحمل متغير.

## النطاق

هذا قياس مضيف واحد وعميل واحد، لا اختبار حمل. ولا يثبت الإنتاجية تحت التزامن، ولا
السلوك مع آلاف معرّفات PID، ولا نمو الذاكرة عبر الأيام. وقفل الجامع يسلسل
الاستقاءات، فالطلبات المتزامنة تصطف بدلًا من أن تعمل بالتوازي.

## التكرار

```sh
go test -run '^$' -bench . -benchtime=2s -count=5 ./internal/telemetry
```

```sh
go build -o /tmp/procstatd ./...
SYSMON_ADDR=127.0.0.1:18080 /tmp/procstatd &
```

ثم شغّل كتلة Python أعلاه على العنوان نفسه. ويتخطى قياس الاستقاء واختبار procfs
الحيّ نفسيهما عندما لا يكون `/proc` قابلًا للقراءة.

</div>
