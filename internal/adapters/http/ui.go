package http

import (
	"html/template"
	"net/http"
)

var dashboardPage = template.Must(template.New("dashboard").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>GC Memory Utility</title>
  <style>
    :root { color-scheme: light; }
    body { font-family: -apple-system, Segoe UI, Roboto, sans-serif; margin: 24px; background: #f6f8fb; color: #1f2937; }
    .wrap { max-width: 980px; margin: 0 auto; }
    .row { display: flex; gap: 12px; flex-wrap: wrap; }
    .card { background: #fff; border: 1px solid #e5e7eb; border-radius: 12px; padding: 14px; box-shadow: 0 1px 2px rgba(0,0,0,.04); }
    .card h3 { margin: 0 0 10px; font-size: 15px; }
    .links a { display: inline-block; margin: 0 8px 8px 0; padding: 8px 10px; border-radius: 8px; text-decoration: none; border: 1px solid #d1d5db; color: #0f172a; background: #fff; }
    .metric { font-size: 28px; font-weight: 700; margin-top: 4px; }
    .muted { color: #6b7280; font-size: 13px; }
    table { width: 100%; border-collapse: collapse; }
    th, td { border-bottom: 1px solid #eef2f7; text-align: left; padding: 8px 6px; font-size: 13px; }
    code { background: #eef2ff; padding: 2px 6px; border-radius: 6px; }
  </style>
</head>
<body>
  <div class="wrap">
    <h1>GC Memory Analysis Utility</h1>
    <p class="muted">Quick UI for manual checks. Data source: <code>/api/snapshots?limit=20</code>.</p>

    <div class="card links">
      <h3>Endpoints</h3>
      <a href="/healthz" target="_blank" rel="noreferrer">/healthz</a>
      <a href="/metrics" target="_blank" rel="noreferrer">/metrics</a>
      <a href="/debug/pprof/" target="_blank" rel="noreferrer">/debug/pprof/</a>
      <a href="/api/snapshots?limit=20" target="_blank" rel="noreferrer">/api/snapshots</a>
    </div>

    <div class="row" style="margin-top:12px;">
      <div class="card" style="flex:1 1 220px;">
        <h3>Latest Alloc Bytes</h3>
        <div id="alloc" class="metric">-</div>
      </div>
      <div class="card" style="flex:1 1 220px;">
        <h3>Latest GC Cycles</h3>
        <div id="numgc" class="metric">-</div>
      </div>
      <div class="card" style="flex:1 1 220px;">
        <h3>Latest GC Time</h3>
        <div id="lastgc" class="metric" style="font-size:16px;">-</div>
      </div>
    </div>

    <div class="card" style="margin-top:12px;">
      <h3>Recent Snapshots</h3>
      <div id="status" class="muted">Loading...</div>
      <table style="margin-top:8px;">
        <thead>
          <tr>
            <th>ID</th>
            <th>CreatedAt</th>
            <th>AllocBytes</th>
            <th>HeapObjects</th>
            <th>NumGC</th>
          </tr>
        </thead>
        <tbody id="rows"></tbody>
      </table>
    </div>
  </div>

  <script>
    const statusNode = document.getElementById('status');
    const rowsNode = document.getElementById('rows');
    const allocNode = document.getElementById('alloc');
    const numGCNode = document.getElementById('numgc');
    const lastGCNode = document.getElementById('lastgc');

    function fmtInt(v) {
      if (v === null || v === undefined) return '-';
      return new Intl.NumberFormat().format(v);
    }

    async function loadSnapshots() {
      try {
        const resp = await fetch('/api/snapshots?limit=20');
        if (!resp.ok) {
          statusNode.textContent = 'Snapshots unavailable (' + resp.status + '). Check ENABLE_PERSISTENCE.';
          return;
        }
        const data = await resp.json();
        statusNode.textContent = 'Updated: ' + new Date().toLocaleTimeString() + ' | records: ' + data.length;

        rowsNode.innerHTML = '';
        for (const s of data) {
          const tr = document.createElement('tr');
          tr.innerHTML = '<td>' + s.ID + '</td>' +
            '<td>' + (s.CreatedAt || '-') + '</td>' +
            '<td>' + fmtInt(s.AllocBytes) + '</td>' +
            '<td>' + fmtInt(s.HeapObjects) + '</td>' +
            '<td>' + fmtInt(s.NumGC) + '</td>';
          rowsNode.appendChild(tr);
        }

        if (data.length > 0) {
          const latest = data[0];
          allocNode.textContent = fmtInt(latest.AllocBytes);
          numGCNode.textContent = fmtInt(latest.NumGC);
          lastGCNode.textContent = latest.LastGCTime || '-';
        }
      } catch (e) {
        statusNode.textContent = 'Failed to load snapshots: ' + e;
      }
    }

    loadSnapshots();
    setInterval(loadSnapshots, 5000);
  </script>
</body>
</html>`))

func dashboardHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = dashboardPage.Execute(w, nil)
	}
}
