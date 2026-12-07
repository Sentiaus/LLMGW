import http from 'k6/http';
import { check } from 'k6';
import { Trend, Counter } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const LABEL = __ENV.LABEL || 'run';
const VUS = 10;
const MAX_TOKENS = 200;

export const options = {
  scenarios: {
    burst: { executor: 'per-vu-iterations', vus: VUS, iterations: 1, maxDuration: '10m' },
  },
};

const requestMs = new Trend('request_ms', true);
const queueMs = new Trend('queue_ms', true);
const promptMs = new Trend('prompt_ms', true);
const generateMs = new Trend('generate_ms', true);
const completionTokens = new Counter('completion_tokens');

// ignore_eos + max_tokens: every request generates exactly MAX_TOKENS, so runs are comparable
const body = JSON.stringify({
  messages: [{ role: 'user', content: 'Explain how a load balancer works. /no_think' }],
  max_tokens: MAX_TOKENS,
  temperature: 0,
  ignore_eos: true,
});

export default function () {
  const res = http.post(`${BASE_URL}/v1/chat/completions`, body, {
    headers: { 'Content-Type': 'application/json' },
    timeout: '10m',
  });
  const ok = check(res, { 'status 200': (r) => r.status === 200 });
  if (!ok) {
    console.log(`vu=${__VU} status=${res.status} body=${res.body}`);
    return;
  }

  const json = res.json();
  const total = res.timings.duration;
  const prompt = json.timings.prompt_ms;
  const generate = json.timings.predicted_ms;
  const queue = total - prompt - generate;

  requestMs.add(total);
  queueMs.add(queue);
  promptMs.add(prompt);
  generateMs.add(generate);
  completionTokens.add(json.usage.completion_tokens);

  console.log(`vu=${__VU} total=${(total / 1000).toFixed(1)}s queue=${(queue / 1000).toFixed(1)}s generate=${(generate / 1000).toFixed(1)}s`);
}

export function handleSummary(data) {
  const wallS = data.state.testRunDurationMs / 1000;
  const m = data.metrics;
  const tokens = m.completion_tokens ? m.completion_tokens.values.count : 0;
  const s = (name, stat) => (m[name] ? (m[name].values[stat] / 1000).toFixed(1) + 's' : '-');

  const result = {
    label: LABEL,
    base_url: BASE_URL,
    time: new Date().toISOString(),
    vus: VUS,
    max_tokens: MAX_TOKENS,
    succeeded: m.checks ? m.checks.values.passes : 0,
    wall_s: Number(wallS.toFixed(2)),
    total_tokens: tokens,
    throughput_tok_s: Number((tokens / wallS).toFixed(1)),
    request_s: { min: s('request_ms', 'min'), avg: s('request_ms', 'avg'), max: s('request_ms', 'max') },
    queue_s: { min: s('queue_ms', 'min'), avg: s('queue_ms', 'avg'), max: s('queue_ms', 'max') },
    generate_s: { avg: s('generate_ms', 'avg') },
  };

  const text = `
${LABEL} -> ${BASE_URL}
  succeeded        ${result.succeeded}/${VUS}
  all 10 done in   ${result.wall_s}s
  per request      min ${result.request_s.min}  avg ${result.request_s.avg}  max ${result.request_s.max}
  waiting in queue min ${result.queue_s.min}  avg ${result.queue_s.avg}  max ${result.queue_s.max}
  generating       avg ${result.generate_s.avg}
  throughput       ${result.throughput_tok_s} tok/s (${tokens} tokens)
`;

  const file = `bench/results/${LABEL}-${result.time.replace(/[:.]/g, '-')}.json`;
  return { stdout: text, [file]: JSON.stringify(result, null, 2) };
}
