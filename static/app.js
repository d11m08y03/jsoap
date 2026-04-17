(function () {
    if (window.__jsoap_init) return;
    window.__jsoap_init = true;

    document.addEventListener("DOMContentLoaded", () => {
        const form = document.getElementById("benchmark-form");
        if (form) form.addEventListener("submit", runBenchmark);

        // Highlight any static code blocks on initial load
        Prism.highlightAll();
    });

    async function runBenchmark(e) {
        e.preventDefault();

        const btn = document.getElementById("run-btn");
        const status = document.getElementById("benchmark-status");
        const results = document.getElementById("benchmark-results");

        const startDate = document.getElementById("bm_start").value;
        const endDate = document.getElementById("bm_end").value;
        const runs = document.getElementById("bm_runs").value;
        if (!startDate || !endDate) return;

        btn.disabled = true;
        btn.innerHTML = '<svg class="animate-spin w-3 h-3" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg> Running...';
        status.classList.remove("hidden");
        results.classList.add("hidden");

        try {
            const url = `/api/benchmark?start_date=${startDate}&end_date=${endDate}&runs=${runs}`;
            const resp = await fetch(url);
            const data = await resp.json();
            if (data.error) throw new Error(data.error);

            results.classList.remove("hidden");
            renderSummary(data);

            // Raw JSON with syntax highlighting
            const rawEl = document.getElementById("raw-results");
            if (rawEl) {
                rawEl.textContent = JSON.stringify(data, null, 2);
                Prism.highlightElement(rawEl);
            }

            requestAnimationFrame(() => {
                renderTimeChart(data);
                renderSizeChart(data);
            });
        } catch (err) {
            alert("Benchmark failed: " + err.message);
        } finally {
            btn.disabled = false;
            btn.innerHTML = '<svg class="w-3 h-3" fill="currentColor" viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg> Run Benchmark';
            status.classList.add("hidden");
        }
    }

    function renderSummary(data) {
        const fmt = (ms) => ms.toFixed(2) + " ms";
        const fmtB = (b) => b > 1048576 ? (b / 1048576).toFixed(1) + " MB" : b > 1024 ? (b / 1024).toFixed(1) + " KB" : b + " B";

        document.getElementById("soap-avg").textContent = fmt(data.soap.avg_ms);
        document.getElementById("soap-range").textContent = fmt(data.soap.min_ms) + " / " + fmt(data.soap.max_ms);
        document.getElementById("soap-size").textContent = fmtB(data.soap.avg_bytes);
        document.getElementById("rest-avg").textContent = fmt(data.rest.avg_ms);
        document.getElementById("rest-range").textContent = fmt(data.rest.min_ms) + " / " + fmt(data.rest.max_ms);
        document.getElementById("rest-size").textContent = fmtB(data.rest.avg_bytes);
    }

    const C = { soap: "#d19a66", rest: "#61afef", grid: "#3c3c3c", text: "#858585", white: "#cccccc" };

    function initCanvas(id, height) {
        const canvas = document.getElementById(id);
        if (!canvas) return null;
        const dpr = window.devicePixelRatio || 1;
        const w = canvas.getBoundingClientRect().width;
        canvas.width = w * dpr;
        canvas.height = height * dpr;
        canvas.style.height = height + "px";
        const ctx = canvas.getContext("2d");
        ctx.scale(dpr, dpr);
        ctx.clearRect(0, 0, w, height);
        return { ctx, w, h: height };
    }

    function rbar(ctx, x, y, w, h, r) {
        if (h <= 0) return;
        r = Math.min(r, h / 2, w / 2);
        ctx.beginPath();
        ctx.moveTo(x + r, y); ctx.lineTo(x + w - r, y);
        ctx.arcTo(x + w, y, x + w, y + r, r); ctx.lineTo(x + w, y + h);
        ctx.lineTo(x, y + h); ctx.lineTo(x, y + r);
        ctx.arcTo(x, y, x + r, y, r); ctx.closePath(); ctx.fill();
    }

    function renderTimeChart(data) {
        const c = initCanvas("time-chart", 240);
        if (!c) return;
        const { ctx, w, h } = c;
        const sRuns = data.results.filter(r => r.format === "SOAP");
        const rRuns = data.results.filter(r => r.format === "REST");
        const runs = Math.max(sRuns.length, rRuns.length);
        if (!runs) return;
        const maxMs = Math.max(...data.results.map(r => r.duration_ms)) * 1.15;
        const pad = { top: 28, right: 16, bottom: 32, left: 52 };
        const cw = w - pad.left - pad.right, ch = h - pad.top - pad.bottom;
        const gw = cw / runs, bw = Math.min(gw * 0.35, 32);

        ctx.font = "10px 'JetBrains Mono', monospace"; ctx.textBaseline = "middle";
        for (let i = 0; i <= 4; i++) {
            const v = (maxMs / 4) * i, y = h - pad.bottom - (ch * i / 4);
            ctx.strokeStyle = C.grid; ctx.lineWidth = 0.5;
            ctx.beginPath(); ctx.moveTo(pad.left, y); ctx.lineTo(w - pad.right, y); ctx.stroke();
            ctx.fillStyle = C.text; ctx.textAlign = "right"; ctx.fillText(v.toFixed(1), pad.left - 8, y);
        }
        for (let i = 0; i < runs; i++) {
            const gx = pad.left + i * gw, off = (gw - bw * 2 - 3) / 2;
            if (sRuns[i]) { const bh = (sRuns[i].duration_ms / maxMs) * ch; ctx.fillStyle = C.soap; rbar(ctx, gx + off, h - pad.bottom - bh, bw, bh, 2); }
            if (rRuns[i]) { const bh = (rRuns[i].duration_ms / maxMs) * ch; ctx.fillStyle = C.rest; rbar(ctx, gx + off + bw + 3, h - pad.bottom - bh, bw, bh, 2); }
            ctx.fillStyle = C.text; ctx.textAlign = "center"; ctx.fillText(i + 1, gx + gw / 2, h - pad.bottom + 16);
        }
        const lx = w - 140;
        ctx.fillStyle = C.soap; rbar(ctx, lx, 8, 10, 10, 2); ctx.fillStyle = C.text; ctx.textAlign = "left"; ctx.fillText("SOAP", lx + 14, 14);
        ctx.fillStyle = C.rest; rbar(ctx, lx + 62, 8, 10, 10, 2); ctx.fillStyle = C.text; ctx.fillText("REST", lx + 76, 14);
    }

    function renderSizeChart(data) {
        const c = initCanvas("size-chart", 240);
        if (!c) return;
        const { ctx, w, h } = c;
        const sB = data.soap.avg_bytes, rB = data.rest.avg_bytes;
        const max = Math.max(sB, rB) * 1.25;
        if (!max) return;
        const fmtB = (b) => b > 1048576 ? (b / 1048576).toFixed(1) + " MB" : b > 1024 ? (b / 1024).toFixed(1) + " KB" : b + " B";
        const pad = { top: 36, bottom: 50 }, ch = h - pad.top - pad.bottom;
        const cx = w / 2, bw = Math.min(120, w * 0.18), gap = Math.min(60, w * 0.06);

        const sH = (sB / max) * ch, sX = cx - gap - bw;
        ctx.fillStyle = C.soap; rbar(ctx, sX, h - pad.bottom - sH, bw, sH, 3);
        const rH = (rB / max) * ch, rX = cx + gap;
        ctx.fillStyle = C.rest; rbar(ctx, rX, h - pad.bottom - rH, bw, rH, 3);

        ctx.font = "bold 12px Inter, system-ui, sans-serif"; ctx.textAlign = "center";
        ctx.fillStyle = C.white;
        ctx.fillText("SOAP / XML", sX + bw / 2, h - pad.bottom + 20);
        ctx.fillText("REST / JSON", rX + bw / 2, h - pad.bottom + 20);
        ctx.font = "11px 'JetBrains Mono', monospace"; ctx.fillStyle = C.text;
        ctx.fillText(fmtB(sB), sX + bw / 2, h - pad.bottom - sH - 10);
        ctx.fillText(fmtB(rB), rX + bw / 2, h - pad.bottom - rH - 10);
        if (rB > 0) {
            ctx.fillStyle = C.soap; ctx.font = "bold 13px Inter, system-ui, sans-serif";
            ctx.fillText("XML overhead: +" + ((sB - rB) / rB * 100).toFixed(0) + "%", cx, pad.top - 12);
        }
    }
})();
