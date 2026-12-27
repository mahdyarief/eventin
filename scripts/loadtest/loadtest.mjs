#!/usr/bin/env node
// Skrip uji beban ringan Eventin tanpa dependensi eksternal (Node.js >= 22).
// Skenario: register, last-quota, scan, all.

import { randomUUID } from 'node:crypto';
import { performance } from 'node:perf_hooks';

const DEFAULT_BASE_URL = 'http://localhost:8080';

function parseArgs(argv) {
  const opts = {
    scenario: 'all',
    baseUrl: process.env.EVENTIN_BASE_URL || DEFAULT_BASE_URL,
    slug: process.env.EVENTIN_SLUG || 'kajian-demo-keluarga',
    lastQuotaSlug: process.env.EVENTIN_LAST_QUOTA_SLUG || 'uji-beban-kuota-terakhir',
    eventId: process.env.EVENTIN_EVENT_ID || '',
    token: process.env.EVENTIN_TICKET_TOKEN || '',
    code: process.env.EVENTIN_TICKET_CODE || '',
    cookie: process.env.EVENTIN_AUTH_COOKIE || '',
    area: (process.env.EVENTIN_AREA || '').trim().toLowerCase(),
    concurrency: Number(process.env.EVENTIN_CONCURRENCY || 10),
    requests: Number(process.env.EVENTIN_REQUESTS || 20),
    dryRun: false,
  };

  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === '--dry-run') {
      opts.dryRun = true;
      continue;
    }
    const next = argv[i + 1];
    if (!arg.startsWith('--') || next === undefined) {
      continue;
    }
    i += 1;
    switch (arg) {
      case '--scenario':
        opts.scenario = next;
        break;
      case '--base-url':
        opts.baseUrl = next.replace(/\/$/, '');
        break;
      case '--slug':
        opts.slug = next;
        break;
      case '--last-quota-slug':
        opts.lastQuotaSlug = next;
        break;
      case '--event-id':
        opts.eventId = next;
        break;
      case '--token':
        opts.token = next;
        break;
      case '--code':
        opts.code = next;
        break;
      case '--cookie':
        opts.cookie = next;
        break;
      case '--area':
        opts.area = next.trim().toLowerCase();
        break;
      case '--concurrency':
        opts.concurrency = Number(next);
        break;
      case '--requests':
        opts.requests = Number(next);
        break;
      default:
        throw new Error(`Opsi tidak dikenal: ${arg}`);
    }
  }
  return opts;
}

function summarize(name, results, totalMs) {
  const counts = new Map();
  const latencies = [];
  for (const r of results) {
    const key = String(r.status);
    counts.set(key, (counts.get(key) || 0) + 1);
    latencies.push(r.ms);
  }
  latencies.sort((a, b) => a - b);
  const pick = (p) => {
    if (latencies.length === 0) return 0;
    const idx = Math.min(latencies.length - 1, Math.ceil((p / 100) * latencies.length) - 1);
    return Number(latencies[idx].toFixed(1));
  };
  return {
    scenario: name,
    requests: results.length,
    totalMs: Number(totalMs.toFixed(1)),
    statuses: Object.fromEntries(counts),
    p50Ms: pick(50),
    p95Ms: pick(95),
    maxMs: pick(100),
  };
}

async function runPool(total, concurrency, task) {
  const results = new Array(total);
  let cursor = 0;
  const started = performance.now();
  const workers = Array.from({ length: Math.max(1, Math.min(concurrency, total)) }, async () => {
    while (true) {
      const idx = cursor;
      cursor += 1;
      if (idx >= total) return;
      results[idx] = await task(idx);
    }
  });
  await Promise.all(workers);
  return { results, totalMs: performance.now() - started };
}

async function postJSON(url, body, headers = {}) {
  const started = performance.now();
  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...headers },
      body: JSON.stringify(body),
    });
    return { status: res.status, ms: performance.now() - started };
  } catch (err) {
    return { status: `ERR:${err.name}`, ms: performance.now() - started };
  }
}

function pickArea(areaMode, idx) {
  if (areaMode === 'both') return idx % 2 === 0 ? 'ikhwan' : 'akhwat';
  if (areaMode === 'ikhwan' || areaMode === 'akhwat') return areaMode;
  return '';
}

async function resolveAutoArea(baseUrl, slug, requestedArea, preferSingle = false) {
  if (requestedArea) return requestedArea;
  try {
    const res = await fetch(`${baseUrl}/api/v1/events/${encodeURIComponent(slug)}`);
    if (res.ok) {
      const payload = await res.json();
      const event = payload?.data;
      if (event?.enable_area_quota) {
        const ikhwanRem = event.ikhwan_capacity == null ? Infinity : event.ikhwan_capacity - (event.ikhwan_registered || 0);
        const akhwatRem = event.akhwat_capacity == null ? Infinity : event.akhwat_capacity - (event.akhwat_registered || 0);
        if (!preferSingle && ikhwanRem > 0 && akhwatRem > 0) return 'both';
        if (ikhwanRem > 0) return 'ikhwan';
        if (akhwatRem > 0) return 'akhwat';
        return 'ikhwan';
      }
      return '';
    }
  } catch {
    // Abaikan kegagalan deteksi otomatis; gunakan fallback bila diperlukan.
  }
  return slug === 'kajian-demo-keluarga' ? 'ikhwan' : '';
}

async function scenarioRegister(opts) {
  const runId = randomUUID().slice(0, 8);
  const url = `${opts.baseUrl}/api/v1/events/${encodeURIComponent(opts.slug)}/registrations`;
  const areaMode = await resolveAutoArea(opts.baseUrl, opts.slug, opts.area);
  const { results, totalMs } = await runPool(opts.requests, opts.concurrency, (i) => {
    const area = pickArea(areaMode, i);
    return postJSON(url, {
      name: `Peserta Uji ${runId}-${i}`,
      email: `loadtest-${runId}-${i}@eventin.example`,
      phone: `0800${String(i).padStart(8, '0')}`,
      ...(area ? { area } : {}),
    });
  });
  return { ...summarize('register', results, totalMs), area: areaMode || 'none' };
}

async function scenarioLastQuota(opts) {
  const runId = randomUUID().slice(0, 8);
  const url = `${opts.baseUrl}/api/v1/events/${encodeURIComponent(opts.lastQuotaSlug)}/registrations`;
  const areaMode = await resolveAutoArea(opts.baseUrl, opts.lastQuotaSlug, opts.area, true);
  const total = Math.max(2, opts.concurrency);
  const { results, totalMs } = await runPool(total, total, (i) => {
    const area = pickArea(areaMode, i);
    return postJSON(url, {
      name: `Pemburu Kuota ${runId}-${i}`,
      email: `quota-${runId}-${i}@eventin.example`,
      phone: `080099${String(i).padStart(6, '0')}`,
      ...(area ? { area } : {}),
    });
  });
  const summary = { ...summarize('last-quota', results, totalMs), area: areaMode || 'none' };
  const created = summary.statuses['201'] || 0;
  summary.assertion = created === 1 ? 'PASS (tepat 1 tiket 201)' : `CHECK (dapat ${created} status 201)`;
  return summary;
}

async function scenarioScan(opts) {
  if (!opts.eventId || !opts.cookie || (!opts.token && !opts.code)) {
    return {
      scenario: 'scan',
      skipped: true,
      reason: 'Butuh --event-id, --cookie, dan salah satu --token atau --code.',
    };
  }
  const url = `${opts.baseUrl}/api/v1/events/${encodeURIComponent(opts.eventId)}/checkins`;
  const body = opts.token ? { token: opts.token } : { code: opts.code };
  const total = Math.max(2, opts.concurrency);
  const { results, totalMs } = await runPool(total, total, () =>
    postJSON(url, body, {
      Cookie: opts.cookie,
      'X-Idempotency-Key': randomUUID(),
    }),
  );
  const summary = summarize('scan', results, totalMs);
  const created = summary.statuses['201'] || 0;
  const conflict = summary.statuses['409'] || 0;
  summary.assertion =
    created === 1 && conflict === total - 1
      ? 'PASS (1 diterima 201, sisanya 409 already_checked_in)'
      : `CHECK (201=${created}, 409=${conflict})`;
  return summary;
}

async function main() {
  const opts = parseArgs(process.argv.slice(2));
  const valid = new Set(['register', 'last-quota', 'scan', 'all']);
  if (!valid.has(opts.scenario)) {
    throw new Error(`Skenario tidak valid: ${opts.scenario}. Pilih register | last-quota | scan | all.`);
  }
  const validAreas = new Set(['', 'ikhwan', 'akhwat', 'both']);
  if (!validAreas.has(opts.area)) {
    throw new Error(`Area tidak valid: ${opts.area}. Pilih ikhwan | akhwat | both.`);
  }
  if (opts.dryRun) {
    console.log(JSON.stringify({ dryRun: true, options: { ...opts, cookie: opts.cookie ? '<redacted>' : '' } }, null, 2));
    return;
  }

  const reports = [];
  if (opts.scenario === 'register' || opts.scenario === 'all') {
    reports.push(await scenarioRegister(opts));
  }
  if (opts.scenario === 'last-quota' || opts.scenario === 'all') {
    reports.push(await scenarioLastQuota(opts));
  }
  if (opts.scenario === 'scan' || opts.scenario === 'all') {
    reports.push(await scenarioScan(opts));
  }
  console.log(JSON.stringify(reports, null, 2));
}

main().catch((err) => {
  console.error(err.message);
  process.exit(1);
});
