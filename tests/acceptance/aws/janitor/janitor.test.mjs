import assert from 'node:assert/strict';
import test from 'node:test';
import { terminateExpired } from './index.mjs';

class DescribeInstancesCommand {
  constructor(input) { this.input = input; }
}
class TerminateInstancesCommand {
  constructor(input) { this.input = input; }
}
const commands = { DescribeInstancesCommand, TerminateInstancesCommand };

function instance(id, expiry, overrides = {}) {
  return {
    InstanceId: id,
    VpcId: 'vpc-test',
    Tags: [
      { Key: 'Project', Value: 'pfsense-nexus-acceptance' },
      { Key: 'AcceptanceVpc', Value: 'vpc-test' },
      { Key: 'ExpiresAt', Value: expiry },
    ],
    ...overrides,
  };
}

test('terminates only expired instances across pages', async () => {
  const calls = [];
  const ec2 = { async send(command) {
    calls.push(command);
    if (command instanceof TerminateInstancesCommand) return {};
    if (!command.input.NextToken) return {
      Reservations: [{ Instances: [instance('i-old', '2026-12-03T10:00:00Z')] }], NextToken: 'next',
    };
    return { Reservations: [{ Instances: [instance('i-new', '2026-12-03T12:00:00Z')] }] };
  } };
  const count = await terminateExpired(ec2, commands, 'vpc-test', Date.parse('2026-12-03T11:00:00Z'));
  assert.equal(count, 1);
  assert.deepEqual(calls[2].input.InstanceIds, ['i-old']);
  assert.deepEqual(calls[0].input.Filters[0], { Name: 'vpc-id', Values: ['vpc-test'] });
});

test('rejects missing expiry or an unexpected VPC without terminating anything', async () => {
  for (const value of [
    instance('i-invalid', ''),
    instance('i-other', '2026-12-03T10:00:00Z', { VpcId: 'vpc-other' }),
  ]) {
    const calls = [];
    const ec2 = { async send(command) {
      calls.push(command);
      return { Reservations: [{ Instances: [value] }] };
    } };
    await assert.rejects(terminateExpired(ec2, commands, 'vpc-test', Date.now()));
    assert.equal(calls.length, 1);
  }
});

test('propagates termination failures', async () => {
  const ec2 = { async send(command) {
    if (command instanceof TerminateInstancesCommand) throw new Error('denied');
    return { Reservations: [{ Instances: [instance('i-old', '2026-12-03T10:00:00Z')] }] };
  } };
  await assert.rejects(terminateExpired(ec2, commands, 'vpc-test', Date.now()), /denied/);
});

test('cleans valid expired instances even when another expiry is invalid', async () => {
  const calls = [];
  const ec2 = { async send(command) {
    calls.push(command);
    if (command instanceof TerminateInstancesCommand) return {};
    return { Reservations: [{ Instances: [
      instance('i-old', '2026-12-03T10:00:00Z'), instance('i-invalid', '2026-02-31T10:00:00Z'),
    ] }] };
  } };
  await assert.rejects(terminateExpired(ec2, commands, 'vpc-test', Date.now()), /invalid expiry/);
  assert.deepEqual(calls[1].input.InstanceIds, ['i-old']);
});
