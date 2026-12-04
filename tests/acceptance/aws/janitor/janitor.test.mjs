import assert from 'node:assert/strict';
import test from 'node:test';
import { cleanupSsm, terminateExpired } from './index.mjs';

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

class ListDocumentsCommand {
  constructor(input) { this.input = input; }
}
class DescribeParametersCommand {
  constructor(input) { this.input = input; }
}
class ListTagsForResourceCommand {
  constructor(input) { this.input = input; }
}
class DeleteDocumentCommand {
  constructor(input) { this.input = input; }
}
class DeleteParameterCommand {
  constructor(input) { this.input = input; }
}
const ssmCommands = {
  ListDocumentsCommand, DescribeParametersCommand, ListTagsForResourceCommand,
  DeleteDocumentCommand, DeleteParameterCommand,
};
const documentPrefix = 'pfsense-nexus-acceptance-branch-';
const parameterPrefix = '/pfsense-nexus-acceptance/branch/';
const now = Date.parse('2026-12-03T11:00:00Z');

function ssmTags(overrides = {}) {
  return Object.entries({
    Project: 'pfsense-nexus-acceptance',
    AcceptanceVpc: 'vpc-test',
    RunId: '123-1',
    ExpiresAt: '2026-12-03T10:00:00Z',
    ...overrides,
  }).filter(([, value]) => value !== undefined).map(([Key, Value]) => ({ Key, Value }));
}

function document(name, type = 'Session') { return { Name: name, DocumentType: type }; }
function parameter(name, type = 'SecureString') { return { Name: name, Type: type }; }

test('cleans only expired session documents and SecureStrings across all pages', async () => {
  const calls = [];
  const ssm = { async send(command) {
    calls.push(command);
    if (command instanceof ListDocumentsCommand) return command.input.NextToken
      ? { DocumentIdentifiers: [document(`${documentPrefix}124-1`)] }
      : { DocumentIdentifiers: [document(`${documentPrefix}123-1`), document('other')], NextToken: 'next' };
    if (command instanceof DescribeParametersCommand) return command.input.NextToken
      ? { Parameters: [parameter(`${parameterPrefix}124-1`)] }
      : { Parameters: [parameter(`${parameterPrefix}123-1`), parameter('/other')], NextToken: 'next' };
    if (command instanceof ListTagsForResourceCommand) return {
      TagList: ssmTags(command.input.ResourceId.endsWith('124-1')
        ? { RunId: '124-1', ExpiresAt: '2026-12-03T12:00:00Z' }
        : { ExpiresAt: '2026-12-03T11:00:00Z' }),
    };
    return {};
  } };
  assert.deepEqual(await cleanupSsm(ssm, ssmCommands, 'vpc-test', now), { documents: 1, parameters: 1 });
  assert.deepEqual(calls.filter(call => call instanceof DeleteDocumentCommand).map(call => call.input.Name),
    [`${documentPrefix}123-1`]);
  assert.deepEqual(calls.filter(call => call instanceof DeleteParameterCommand).map(call => call.input.Name),
    [`${parameterPrefix}123-1`]);
  assert.deepEqual(calls.filter(call => call instanceof ListTagsForResourceCommand &&
    call.input.ResourceType === 'Parameter').map(call => call.input.ResourceId),
    [`${parameterPrefix}123-1`, `${parameterPrefix}124-1`]);
  assert.equal(calls.filter(call => call instanceof ListTagsForResourceCommand).length, 4);
  assert.equal(calls.filter(call => call instanceof ListDocumentsCommand).length, 2);
  assert.equal(calls.filter(call => call instanceof DescribeParametersCommand).length, 2);
  assert.deepEqual(calls.find(call => call instanceof ListDocumentsCommand).input.Filters, [
    { Key: 'Owner', Values: ['Self'] }, { Key: 'DocumentType', Values: ['Session'] },
  ]);
  assert.deepEqual(calls.find(call => call instanceof DescribeParametersCommand).input.ParameterFilters, [
    { Key: 'Name', Option: 'BeginsWith', Values: [parameterPrefix] },
    { Key: 'Type', Option: 'Equals', Values: ['SecureString'] },
  ]);
});

test('does not trust namespace prefixes alone or delete other resource types', async () => {
  const calls = [];
  const ssm = { async send(command) {
    calls.push(command);
    if (command instanceof ListDocumentsCommand) return { DocumentIdentifiers: [
      document(documentPrefix), document(`${documentPrefix}wrong`, 'Command'),
      document('pfsense-nexus-acceptance-branch'),
    ] };
    if (command instanceof DescribeParametersCommand) return { Parameters: [
      parameter(parameterPrefix), parameter(`${parameterPrefix}wrong`, 'String'),
      parameter('/pfsense-nexus-acceptance/branches/other'),
    ] };
    throw new Error('unexpected resource action');
  } };
  assert.deepEqual(await cleanupSsm(ssm, ssmCommands, 'vpc-test', now), { documents: 0, parameters: 0 });
  assert.equal(calls.length, 2);
});

test('rejects unsafe tags and still deletes independently safe resources', async () => {
  const unsafe = [
    { Project: undefined }, { Project: 'another-project' }, { AcceptanceVpc: undefined },
    { AcceptanceVpc: 'vpc-other' }, { RunId: undefined }, { RunId: '' }, { RunId: '123-abc' },
    { ExpiresAt: undefined }, { ExpiresAt: '2026-02-31T10:00:00Z' }, { ExpiresAt: '2026-12-03' },
  ];
  const deleted = [];
  const ssm = { async send(command) {
    if (command instanceof ListDocumentsCommand) return {
      DocumentIdentifiers: unsafe.map((_, index) => document(`${documentPrefix}${index}-1`)),
    };
    if (command instanceof DescribeParametersCommand) return { Parameters: [parameter(`${parameterPrefix}123-1`)] };
    if (command instanceof ListTagsForResourceCommand) {
      const index = Number(command.input.ResourceId.slice(documentPrefix.length).split('-')[0]);
      return {
        TagList: command.input.ResourceType === 'Document'
          ? ssmTags({ RunId: `${index}-1`, ...unsafe[index] }) : ssmTags(),
      };
    }
    deleted.push(command.input.Name);
    return {};
  } };
  await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', now), /missing or invalid safety tags/);
  assert.deepEqual(deleted, [`${parameterPrefix}123-1`]);
});

test('rejects duplicate or malformed tags and requires a VPC and time', async () => {
  const ssm = { async send(command) {
    if (command instanceof ListDocumentsCommand) return {
      DocumentIdentifiers: [document(`${documentPrefix}duplicate`), document(`${documentPrefix}missing`)],
    };
    if (command instanceof DescribeParametersCommand) return {};
    if (command.input.ResourceId.endsWith('duplicate')) return { TagList: [...ssmTags(), ssmTags()[0]] };
    return {};
  } };
  await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', now), /invalid safety tags/);
  await assert.rejects(cleanupSsm(ssm, ssmCommands, '', now), /Missing janitor VPC/);
  await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', NaN), /current time/);
});

test('reports list, tag and deletion errors while processing other resources', async () => {
  for (const failure of ['list', 'tags', 'delete']) {
    const deleted = [];
    const ssm = { async send(command) {
      if (command instanceof ListDocumentsCommand) {
        if (failure === 'list') throw new Error('list denied');
        return { DocumentIdentifiers: [document(`${documentPrefix}122-1`), document(`${documentPrefix}123-1`)] };
      }
      if (command instanceof DescribeParametersCommand) return { Parameters: [parameter(`${parameterPrefix}123-1`)] };
      if (command instanceof ListTagsForResourceCommand) {
        if (failure === 'tags' && command.input.ResourceId.endsWith('122-1')) throw new Error('tags denied');
        return { TagList: ssmTags({ RunId: command.input.ResourceId.endsWith('122-1') ? '122-1' : '123-1' }) };
      }
      if (failure === 'delete' && command.input.Name.endsWith('122-1')) throw new Error('delete denied');
      deleted.push(command.input.Name);
      return {};
    } };
    await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', now), new RegExp(`${failure} denied`));
    assert.ok(deleted.includes(`${parameterPrefix}123-1`));
    if (failure !== 'list') assert.ok(deleted.includes(`${documentPrefix}123-1`));
  }
});

test('continues document cleanup when parameter listing fails', async () => {
  const deleted = [];
  const ssm = { async send(command) {
    if (command instanceof ListDocumentsCommand) return { DocumentIdentifiers: [document(`${documentPrefix}123-1`)] };
    if (command instanceof DescribeParametersCommand) throw new Error('parameter list denied');
    if (command instanceof ListTagsForResourceCommand) return { TagList: ssmTags() };
    deleted.push(command.input.Name);
    return {};
  } };
  await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', now), /parameter list denied/);
  assert.deepEqual(deleted, [`${documentPrefix}123-1`]);
});

test('preserves documents and parameters whose names do not match their RunId tags', async () => {
  const deleted = [];
  const ssm = { async send(command) {
    if (command instanceof ListDocumentsCommand) return { DocumentIdentifiers: [
      document(`${documentPrefix}124-1`), document(`${documentPrefix}123-1-extra`),
      document(`${documentPrefix}123-1`),
    ] };
    if (command instanceof DescribeParametersCommand) return { Parameters: [
      parameter(`${parameterPrefix}124-1`), parameter(`${parameterPrefix}123-1/child`),
      parameter(`${parameterPrefix}123-1`),
    ] };
    if (command instanceof ListTagsForResourceCommand) return { TagList: ssmTags() };
    deleted.push(command.input.Name);
    return {};
  } };
  await assert.rejects(cleanupSsm(ssm, ssmCommands, 'vpc-test', now), /missing or invalid safety tags/);
  assert.deepEqual(deleted.sort(), [`${documentPrefix}123-1`, `${parameterPrefix}123-1`].sort());
});
