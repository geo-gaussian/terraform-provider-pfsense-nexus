import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import test from 'node:test';

const root = resolve('.');

function readPids(path) {
  let contents;
  try { contents = readFileSync(path, 'utf8').trim(); } catch (error) {
    if (error.code === 'ENOENT') return [];
    throw error;
  }
  if (!contents) return [];
  return contents.split('\n').map((value) => {
    assert.match(value, /^[0-9]+$/);
    const pid = Number(value);
    assert.ok(Number.isSafeInteger(pid) && pid > 1);
    return pid;
  });
}

function runForwarding(goFixture, verify, extraEnv = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'acceptance-forwarding-'));
  const pids = join(dir, 'pids');
  const calls = join(dir, 'test-calls');
  const selectors = join(dir, 'test-selectors');
  try {
    const bin = join(dir, 'bin');
    mkdirSync(bin);
    for (const [source, target] of [
      ['aws-forward.sh', 'aws'], ['noop.sh', 'curl'], [goFixture, 'go'],
    ]) {
      copyFileSync(join(root, 'tests/acceptance/aws/testdata', source), join(bin, target));
      chmodSync(join(bin, target), 0o700);
    }
    const result = spawnSync(join(root, 'scripts/acceptance-live.sh'), [], {
      cwd: root,
      encoding: 'utf8',
      timeout: 10000,
      env: {
        ...process.env, PATH: `${bin}:${process.env.PATH}`, MOCK_PLUGIN_PIDS: pids, MOCK_TEST_CALLS: calls,
        MOCK_TEST_SELECTORS: selectors,
        RUNNER_TEMP: dir, PFSENSE_RELAY_ID: 'relay', PFSENSE_FIREWALL_IP: 'firewall',
        ...extraEnv,
      },
    });
    const children = readPids(pids);
    verify(result, children, calls, selectors);
    for (const pid of children) {
      assert.throws(() => process.kill(pid, 0), { code: 'ESRCH' });
    }
  } finally {
    for (const pid of readPids(pids)) {
      try { process.kill(pid, 'SIGTERM'); } catch (error) {
        if (error.code !== 'ESRCH') throw error;
      }
    }
    rmSync(dir, { recursive: true, force: true });
  }
}

test('stops Session Manager plugin processes when switching and closing tunnels', () => {
  runForwarding('noop.sh', (result, children) => {
    assert.equal(result.status, 0, result.stderr);
    assert.equal(children.length, 2);
  });
});

test('bootstrap-only mode closes its tunnel without running branch tests', () => {
  runForwarding('noop.sh', (result, children, calls) => {
    assert.equal(result.status, 0, result.stderr);
    assert.equal(children.length, 1);
    assert.throws(() => readFileSync(calls), { code: 'ENOENT' });
  }, { ACCEPTANCE_BOOTSTRAP_ONLY: '1' });
});

test('stops the Session Manager plugin after bootstrap fails', () => {
  runForwarding('go-fail.sh', (result, children) => {
    assert.equal(result.status, 42, result.stderr);
    assert.equal(children.length, 1);
  });
});

test('runs discovery after a lifecycle failure and reports failure', () => {
  runForwarding('go-root-fail.sh', (result, children, calls, selectors) => {
    assert.equal(result.status, 1, result.stderr);
    assert.equal(children.length, 2);
    assert.deepEqual(readFileSync(calls, 'utf8').trim().split('\n'), ['.', './internal/provider']);
    const rootSelector = readFileSync(selectors, 'utf8').trim().split('\n')[0];
    assert.match('TestAccFirewallLimiterLifecycle', new RegExp(rootSelector));
  });

});

test('setup failure stops tests and closes the Nexus tunnel', () => {
  runForwarding('go-setup-fail.sh', (result, children, calls) => {
    assert.equal(result.status, 42, result.stderr);
    assert.equal(children.length, 2);
    assert.throws(() => readFileSync(calls), { code: 'ENOENT' });
  });
});
