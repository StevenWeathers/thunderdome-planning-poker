// Runs the UI tests as parallel vitest shards.
//
// Vitest browser mode runs the test files of one browser instance one after another, so `maxWorkers` does not speed
// it up. Each shard is its own vitest process with its own browser, which does.
//
// Usage: npm run test:fast [-- --shards=4] [-- <extra vitest args>]
// The default is one shard per 4 CPUs, between 2 and 8. Coverage is off; use `npm test` for it.
import { spawn, spawnSync } from 'node:child_process';
import { availableParallelism } from 'node:os';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';

const require = createRequire(import.meta.url);
const vitestBin = join(dirname(require.resolve('vitest/package.json')), 'vitest.mjs');

const args = process.argv.slice(2);
const shardArg = args.find(a => a.startsWith('--shards='));
const extra = args.filter(a => a !== shardArg);
const shards = shardArg
  ? Number.parseInt(shardArg.split('=')[1], 10)
  : Math.min(8, Math.max(2, Math.floor(availableParallelism() / 4)));

if (!Number.isInteger(shards) || shards < 1) {
  console.error('--shards must be a positive integer');
  process.exit(2);
}

// every shard would write to, and clear, the same coverage directory
if (extra.some(a => a.startsWith('--coverage'))) {
  console.error('test:fast does not collect coverage, use npm test');
  process.exit(2);
}

// a shard that stalls in the browser never exits on its own
const timeoutMinutes = 15;
const started = Date.now();

// ends the shard's browser along with vitest
function killTree(child) {
  if (process.platform === 'win32') spawnSync('taskkill', ['/T', '/F', '/PID', String(child.pid)]);
  else process.kill(-child.pid, 'SIGKILL');
}

const running = new Set();
// detached shards do not get the terminal's Ctrl+C
for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => {
    running.forEach(killTree);
    process.exit(1);
  });
}

function runShard(index) {
  return new Promise(resolve => {
    const chunks = [];
    const child = spawn(
      process.execPath,
      [vitestBin, 'run', `--shard=${index}/${shards}`, '--reporter=dot', ...extra],
      {
        stdio: ['ignore', 'pipe', 'pipe'],
        detached: process.platform !== 'win32',
        // shards that rebuild one shared dependency cache at the same time corrupt it
        env: { ...process.env, FORCE_COLOR: '0', VITE_CACHE_DIR: `node_modules/.vite-shards/${index}-of-${shards}` },
      },
    );
    running.add(child);
    const timer = setTimeout(() => {
      chunks.push(Buffer.from(`\nShard stopped after ${timeoutMinutes} minutes\n`));
      killTree(child);
    }, timeoutMinutes * 60_000);
    child.stdout.on('data', d => chunks.push(d));
    child.stderr.on('data', d => chunks.push(d));
    child.on('close', code => {
      clearTimeout(timer);
      running.delete(child);
      resolve({ index, code: code ?? 1, output: Buffer.concat(chunks).toString() });
    });
  });
}

console.log(`Running UI tests in ${shards} parallel shards`);
const results = await Promise.all(Array.from({ length: shards }, (_, i) => runShard(i + 1)));

// Output is held back and printed per shard, so it is not interleaved. Passing shards only print their summary.
for (const r of results) {
  const lines = r.output.split('\n');
  const summary = lines.filter(l => /^\s*(Test Files|Tests|Duration)\s/.test(l)).join('\n');
  console.log(`\n--- shard ${r.index}/${shards}: ${r.code === 0 ? 'passed' : 'FAILED'} ---`);
  console.log(r.code === 0 ? summary : r.output);
}

const failed = results.filter(r => r.code !== 0).length;
console.log(`\n${shards - failed}/${shards} shards passed in ${((Date.now() - started) / 1000).toFixed(0)}s`);
process.exit(failed ? 1 : 0);
