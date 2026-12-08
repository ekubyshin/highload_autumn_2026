import redis from 'k6/experimental/redis';
import exec from 'k6/execution';
import { Counter, Trend } from 'k6/metrics';

const client = new redis.Client('redis://redis:6379');
const key = 'hw3:test:leaderboard';
const n = Number(__ENV.REDIS_USERS);
const expectedTop = Array.from({ length: 20 }, (_, i) => String(n - Math.floor(i / 2)));
const iterations = Number(__ENV.REDIS_ITERATIONS);
const commands = ['zadd', 'zrevrange'];
const metrics = {};
const thresholds = {};
for (const name of commands) {
  metrics[name] = [new Counter(name + '_ops'), new Counter(name + '_errors'), new Trend(name + '_ms', true)];
  thresholds[name + '_ops'] = ['count==' + iterations];
  thresholds[name + '_errors'] = ['count==0'];
}
export const options = { vus: Number(__ENV.REDIS_VUS), iterations, thresholds, summaryTrendStats: ['p(95)'] };

async function measure(name, args, valid) {
  const [ops, errors, latency] = metrics[name];
  const start = Date.now();
  let failed = true;
  try {
    failed = !valid(await client.sendCommand(name, ...args));
  } catch (e) {
    if (__ITER === 0) console.error(name, String(e));
  } finally {
    latency.add(Date.now() - start);
    ops.add(1);
    errors.add(failed ? 1 : 0);
  }
}

export default async function () {
  const id = 1 + exec.scenario.iterationInTest % n;
  await measure('zadd', [key, id, String(id)], result => result === 0);
  await measure('zrevrange', [key, 0, 9, 'WITHSCORES'], result =>
      Array.isArray(result) && result.length === expectedTop.length && expectedTop.every((value, i) => result[i] === value));
}

export function handleSummary(data) {
  const lines = ['command     operations  errors    ops/s    p95(ms)'];
  for (const name of commands) {
    const ops = data.metrics[name + '_ops'].values;
    lines.push([name.padEnd(12), String(ops.count).padEnd(12), String(data.metrics[name + '_errors'].values.count).padEnd(10), ops.rate.toFixed(1).padEnd(9), data.metrics[name + '_ms'].values['p(95)'].toFixed(2)].join(''));
  }
  return { stdout: lines.join('\n') + '\n' };
}
