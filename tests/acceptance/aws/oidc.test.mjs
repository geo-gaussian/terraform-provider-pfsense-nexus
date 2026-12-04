import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, symlinkSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import test from 'node:test';

const expected = {
  repository_id: '123',
  run_id: '456',
  run_attempt: '2',
  sub: 'repo:owner@1/repository@123:repository_id:123:run_id:456:run_attempt:2',
};

function verify(claims) {
  const payload = Buffer.from(JSON.stringify(claims)).toString('base64url');
  return spawnSync('jq', [
    '-er', '--arg', 'repository_id', '123', '--arg', 'run_id', '456', '--arg', 'run_attempt', '2',
    '-f', 'scripts/acceptance-oidc-subject.jq',
  ], { input: JSON.stringify({ value: `header.${payload}.signature` }), encoding: 'utf8' });
}

test('requires a run-specific GitHub subject', () => {
  const result = verify(expected);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout.trim(), expected.sub);
});

test('rejects default, other-run and non-unique subjects', () => {
  for (const claims of [
    { ...expected, sub: 'repo:owner/repository:ref:refs/heads/main' },
    { ...expected, run_id: '457' },
    { ...expected, sub: 'repo:owner@1/repository@123:repository_id:123:run_id:457:run_attempt:2' },
    { ...expected, sub: `${expected.sub}:run_id:457` },
    { ...expected, repository_id: '124' },
  ]) {
    assert.notEqual(verify(claims).status, 0);
  }
});

test('accepts GitHub runner OIDC hosts and rejects unsafe authorities', (t) => {
  const bin = mkdtempSync(join(tmpdir(), 'oidc-curl-'));
  t.after(() => rmSync(bin, { recursive: true, force: true }));
  symlinkSync(resolve('tests/acceptance/aws/testdata/curl-oidc.sh'), join(bin, 'curl'));
  const payload = Buffer.from(JSON.stringify(expected)).toString('base64url');
  const env = {
    ...process.env,
    PATH: `${bin}:${process.env.PATH}`,
    ACTIONS_ID_TOKEN_REQUEST_TOKEN: 'test',
    GITHUB_REPOSITORY_ID: '123',
    GITHUB_RUN_ID: '456',
    GITHUB_RUN_ATTEMPT: '2',
    GITHUB_ENV: '',
    OIDC_MOCK_RESPONSE: JSON.stringify({ value: `header.${payload}.signature` }),
  };
  for (const host of [
    'pipelines.actions.githubusercontent.com',
    'token.actions.githubusercontent.com',
    'run-actions-1-azure-eastus.actions.githubusercontent.com',
  ]) {
    const result = spawnSync('scripts/acceptance-oidc-subject.sh', [], {
      env: { ...env, ACTIONS_ID_TOKEN_REQUEST_URL: `https://${host}/token?x=1` }, encoding: 'utf8',
    });
    assert.equal(result.status, 0, result.stderr);
    assert.equal(result.stdout.trim(), expected.sub);
  }
  for (const url of [
    'http://run-actions-1.actions.githubusercontent.com/token',
    'https://run-actions-1.actions.githubusercontent.com.evil.invalid/token',
    'https://run-actions-1@evil.invalid/actions.githubusercontent.com/token',
    'https://run-actions-1.actions.githubusercontent.com:443/token',
  ]) {
    const result = spawnSync('scripts/acceptance-oidc-subject.sh', [], {
      env: { ...env, ACTIONS_ID_TOKEN_REQUEST_URL: url }, encoding: 'utf8',
    });
    assert.notEqual(result.status, 0, url);
    assert.match(result.stderr, /Unexpected GitHub OIDC endpoint/);
  }
});

test('session document exposes only the local forwarding port', () => {
  const result = spawnSync('jq', [
    '-n', '--arg', 'host', 'appliance.example.invalid', '-f', 'scripts/acceptance-ssm-document.jq',
  ], { encoding: 'utf8' });
  assert.equal(result.status, 0, result.stderr);
  const document = JSON.parse(result.stdout);
  assert.deepEqual(Object.keys(document.parameters), ['localPortNumber']);
  assert.equal(document.properties.host, 'appliance.example.invalid');
  assert.equal(document.properties.portNumber, '8443');
});
