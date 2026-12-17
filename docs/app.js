const CSV_PATH = "../data/pgee_2026_classification.csv";
const NUM_TIERS = 4;

function parseCSV(text) {
  const lines = text.trim().split(/\r?\n/);
  if (lines.length < 2) return [];

  const headers = lines[0].split(",").map((h) => h.trim());
  const idx = Object.fromEntries(headers.map((h, i) => [h, i]));

  return lines.slice(1).map((line) => {
    const cols = line.split(",");
    return {
      fullName: (cols[idx.full_name] ?? "").trim(),
      starts: Number(cols[idx.starts] ?? 0),
      points: Number(cols[idx.points] ?? 0),
      average: Number(cols[idx.average] ?? 0),
      score: Number(cols[idx.score] ?? 0),
    };
  });
}

// Exact 1D Jenks Natural Breaks clustering on a descending-sorted score array.
// Returns 1-based tier numbers (1 = highest cluster, k = lowest cluster).
function assignJenksTiers(scores, k) {
  const n = scores.length;
  if (n === 0) return [];
  const clusters = Math.min(k, n);
  if (clusters <= 1) return new Array(n).fill(1);

  const prefixSum = new Float64Array(n + 1);
  const prefixSqSum = new Float64Array(n + 1);
  for (let i = 0; i < n; i++) {
    prefixSum[i + 1] = prefixSum[i] + scores[i];
    prefixSqSum[i + 1] = prefixSqSum[i] + scores[i] * scores[i];
  }

  function segmentSSD(start, end) {
    const count = end - start + 1;
    const sum = prefixSum[end + 1] - prefixSum[start];
    const sqSum = prefixSqSum[end + 1] - prefixSqSum[start];
    return Math.max(0, sqSum - (sum * sum) / count);
  }

  const dp = Array.from({ length: clusters + 1 }, () => new Float64Array(n).fill(Infinity));
  const splitIdx = Array.from({ length: clusters + 1 }, () => new Int32Array(n).fill(-1));

  for (let i = 0; i < n; i++) {
    dp[1][i] = segmentSSD(0, i);
  }

  for (let c = 2; c <= clusters; c++) {
    for (let i = c - 1; i < n; i++) {
      for (let j = c - 2; j < i; j++) {
        const cost = dp[c - 1][j] + segmentSSD(j + 1, i);
        if (cost < dp[c][i]) {
          dp[c][i] = cost;
          splitIdx[c][i] = j;
        }
      }
    }
  }

  const tiers = new Array(n).fill(1);
  let end = n - 1;
  for (let c = clusters; c >= 1; c--) {
    const prevEnd = c === 1 ? -1 : splitIdx[c][end];
    for (let idx = prevEnd + 1; idx <= end; idx++) {
      tiers[idx] = c;
    }
    end = prevEnd;
  }

  return tiers;
}

function escapeHTML(str) {
  return str
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function renderRiders(riders) {
  const listEl = document.getElementById("ranking-list");
  const tiers = assignJenksTiers(
    riders.map((r) => r.score),
    NUM_TIERS
  );

  listEl.innerHTML = riders
    .map((r, index) => {
      const tier = tiers[index] ?? NUM_TIERS;
      return `
        <article class="rider-frame tier-${tier}">
          <div class="rider-row">
            <div class="pos">#${index + 1}</div>
            <div class="name">${escapeHTML(r.fullName)}</div>
            <div class="stat">
              <span class="stat-label">Starts</span>
              <span class="stat-val">${r.starts}</span>
            </div>
            <div class="stat">
              <span class="stat-label">Points</span>
              <span class="stat-val">${r.points}</span>
            </div>
            <div class="stat">
              <span class="stat-label">Average</span>
              <span class="stat-val">${r.average.toFixed(3)}</span>
            </div>
            <div class="score-box">
              <span class="stat-label">Score</span>
              <span class="score-val">${r.score.toFixed(2)}</span>
            </div>
          </div>
        </article>
      `;
    })
    .join("");
}

async function loadRanking() {
  const statusEl = document.getElementById("status");
  try {
    const res = await fetch(CSV_PATH, { cache: "no-store" });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const text = await res.text();
    const riders = parseCSV(text);

    renderRiders(riders);
    statusEl.textContent = `Riders in ranking: ${riders.length} · Source: ${CSV_PATH}`;
  } catch (err) {
    statusEl.textContent = `Failed to load ranking data (${err.message}). Check path ${CSV_PATH}.`;
  }
}

loadRanking();