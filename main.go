package main

import (
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	head = []byte(`<!doctype html>
<html>
	<head>
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<title>`)
	body = []byte(`</title>
		<style>
			html { height: 100%; color-scheme: light dark; }
			body {
				display: grid;
				place-items: center;
				min-height: 100%;
				margin: 0;
				background: #f8fafc;
				color: #172033;
				text-align: center;
				font-family: system-ui, sans-serif;
				font-variant-numeric: tabular-nums;
			}
			main { padding: 1rem; }
			h1 { margin: 0; font-size: clamp(1.25rem, 6vw, 4rem); font-weight: 600; letter-spacing: -0.035em; }
			h2 { margin: 0.6em 0 0; font-size: clamp(1rem, 2.5vw, 1.5rem); font-weight: 500; color: #475569; }
			@media (prefers-color-scheme: dark) {
				body { background: #101318; color: #f1f5f9; }
				h2 { color: #aab8ca; }
			}
		</style>
	</head>
	<body>
		<main><h1></h1><h2 role="status">Checking…</h2></main>
		<script>
			var server = new Date("`)
	footer = []byte(`");
			var h1 = document.querySelector("h1");
			var h2 = document.querySelector("h2");
			h1.innerText = server.toLocaleString();

			function median(values) {
				values.sort((a, b) => a - b);
				const mid = Math.floor(values.length / 2);
				return values.length % 2 ? values[mid] : (values[mid - 1] + values[mid]) / 2;
			}

			let offset = 0;

			function showTime() {
				h1.innerText = new Date(Date.now() - offset).toLocaleString();
			}

			function updateEstimate(samples) {
				const fastest = samples.sort((a, b) => a.rtt - b.rtt).slice(0, 5);
				offset = median(fastest.map(sample => sample.offset));
				// Allow half the round trip for asymmetric delays and 1 ms for rounding.
				const uncertainty = Math.ceil(median(fastest.map(sample => sample.rtt)) / 2 + 1);
				const ms = Math.round(Math.abs(offset));
				const direction = offset > 0 ? "ahead" : "behind";
				const estimate = ms <= 10 ? "In sync" : ms + " ms " + direction;
				h2.innerText = estimate + " (±" + uncertainty + " ms)";
				showTime();
			}

			async function checkClock() {
				const samples = [];
				for (let i = 0; i < 9; i++) {
					if (i) await new Promise(resolve => setTimeout(resolve, 250));
					const sent = Date.now();
					const start = performance.now();
					try {
						const response = await fetch("/_time", {
							cache: "no-store",
							signal: AbortSignal.timeout(3000)
						});
						if (!response.ok) continue;
						const timestamp = await response.text();
						const received = Date.now();
						const rtt = performance.now() - start;
						const remote = Date.parse(timestamp);
						if (!Number.isFinite(remote)) continue;

						// Skip samples where the wall clock jumped during the request.
						if (Math.abs(received - sent - rtt) > 5) continue;
						samples.push({ rtt, offset: (sent + received) / 2 - remote });
					} catch {
						// A failed request still leaves the other samples usable.
						continue;
					}
					updateEstimate(samples);
					if (samples.length === 1) setInterval(showTime, 1000);
				}

				if (!samples.length) {
					h2.innerText = "Check failed. Reload to retry.";
				}
			}
			checkClock();
		</script>
	</body>
</html>`)
)

func timeHandler(origins string) http.HandlerFunc {
	allowed := make(map[string]bool)
	for _, origin := range strings.Split(origins, ",") {
		allowed[strings.TrimSpace(origin)] = true
	}

	return func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" && (r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions) {
			if allowed["*"] {
				h.Set("Access-Control-Allow-Origin", "*")
			} else if allowed[origin] {
				h.Set("Access-Control-Allow-Origin", origin)
			}
		}
		if r.Method == http.MethodOptions {
			if h.Get("Access-Control-Allow-Origin") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, HEAD")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Write([]byte(time.Now().UTC().Format(time.RFC3339Nano)))
	}
}

func main() {
	serveTime := timeHandler(os.Getenv("CORS_ALLOWED_ORIGINS"))
	srv := http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Robots-Tag", "noindex")

			switch r.URL.Path {
			case "/", "/index.html":
				now := time.Now().UTC().Format(time.RFC3339Nano)
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.Write(head)
				w.Write([]byte(now))
				w.Write(body)
				w.Write([]byte(now))
				w.Write(footer)
			case "/_time":
				serveTime(w, r)
			case "/robots.txt":
				// no bots please
				w.Header().Set("Cache-Control", "public, max-age=864000, immutable")
				w.Write([]byte("User-Agent: *\nDisallow: /"))
			default:
				http.NotFound(w, r)
			}
		}),
		Addr: ":3000",
	}

	srv.ListenAndServe()
}
