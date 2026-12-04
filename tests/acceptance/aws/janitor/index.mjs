const project = 'pfsense-nexus-acceptance';
const documentPrefix = `${project}-branch-`;
const parameterPrefix = `/${project}/branch/`;

function expiryTime(expiry) {
  if (typeof expiry !== 'string' || !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/.test(expiry)) return NaN;
  const timestamp = Date.parse(expiry);
  return Number.isFinite(timestamp) && new Date(timestamp).toISOString() === expiry.replace('Z', '.000Z')
    ? timestamp : NaN;
}

function safeTags(tagList, vpcId, name, prefix) {
  if (!Array.isArray(tagList)) return NaN;
  const tags = Object.create(null);
  for (const { Key, Value } of tagList) {
    if (typeof Key !== 'string' || typeof Value !== 'string' || Object.hasOwn(tags, Key)) return NaN;
    tags[Key] = Value;
  }
  return tags.Project === project && tags.AcceptanceVpc === vpcId &&
    typeof tags.RunId === 'string' && /^[0-9]+-[0-9]+$/.test(tags.RunId) &&
    name === `${prefix}${tags.RunId}` &&
    Number.isFinite(expiryTime(tags.ExpiresAt)) ? expiryTime(tags.ExpiresAt) : NaN;
}

export async function terminateExpired(ec2, commands, vpcId, now) {
  if (!vpcId || !Number.isFinite(now)) {
    throw new Error('Missing janitor VPC or current time');
  }
  const expired = [];
  const invalid = [];
  let token;
  do {
    const response = await ec2.send(new commands.DescribeInstancesCommand({
      Filters: [
        { Name: 'vpc-id', Values: [vpcId] },
        { Name: 'tag:Project', Values: [project] },
        { Name: 'instance-state-name', Values: ['pending', 'running', 'stopping', 'stopped'] },
      ],
      NextToken: token,
    }));
    for (const reservation of response.Reservations ?? []) {
      for (const instance of reservation.Instances ?? []) {
        const tags = Object.fromEntries((instance.Tags ?? []).map(({ Key, Value }) => [Key, Value]));
        if (instance.VpcId !== vpcId || tags.Project !== project || !instance.InstanceId) {
          throw new Error('Unexpected instance in janitor response');
        }
        const expiry = tags.ExpiresAt;
        const timestamp = expiryTime(expiry);
        if (tags.AcceptanceVpc !== vpcId || !Number.isFinite(timestamp)) {
          invalid.push(instance.InstanceId);
          continue;
        }
        if (timestamp <= now) expired.push(instance.InstanceId);
      }
    }
    token = response.NextToken;
  } while (token);
  for (const instanceId of expired) {
    await ec2.send(new commands.TerminateInstancesCommand({ InstanceIds: [instanceId] }));
  }
  if (invalid.length) throw new Error(`Missing or invalid expiry or VPC tag on ${invalid.join(', ')}`);
  return expired.length;
}

async function listSsmType(ssm, commands, type) {
  const documents = type === 'Document';
  const prefix = documents ? documentPrefix : parameterPrefix;
  const items = [];
  let token;
  do {
    const command = documents
      ? new commands.ListDocumentsCommand({
        Filters: [{ Key: 'Owner', Values: ['Self'] }, { Key: 'DocumentType', Values: ['Session'] }],
        NextToken: token,
      })
      : new commands.DescribeParametersCommand({
        ParameterFilters: [
          { Key: 'Name', Option: 'BeginsWith', Values: [prefix] },
          { Key: 'Type', Option: 'Equals', Values: ['SecureString'] },
        ],
        NextToken: token,
      });
    const response = await ssm.send(command);
    items.push(...(documents ? response.DocumentIdentifiers ?? [] : response.Parameters ?? []));
    token = response.NextToken;
  } while (token);
  return items;
}

async function cleanSsmType(ssm, commands, vpcId, now, type) {
  const documents = type === 'Document';
  const prefix = documents ? documentPrefix : parameterPrefix;
  const items = await listSsmType(ssm, commands, type);
  const failures = [];
  let count = 0;
  for (const item of items) {
    const name = item.Name;
    if (typeof name !== 'string' || !name.startsWith(prefix) || name.length === prefix.length ||
      (documents ? item.DocumentType !== 'Session' : item.Type !== 'SecureString')) continue;
    try {
      const { TagList } = await ssm.send(new commands.ListTagsForResourceCommand({
        ResourceType: type, ResourceId: name,
      }));
      const expiry = safeTags(TagList, vpcId, name, prefix);
      if (!Number.isFinite(expiry)) throw new Error('missing or invalid safety tags');
      if (expiry <= now) {
        await ssm.send(documents
          ? new commands.DeleteDocumentCommand({ Name: name })
          : new commands.DeleteParameterCommand({ Name: name }));
        count++;
      }
    } catch (error) {
      failures.push(`${type} ${name}: ${error.message}`);
    }
  }
  if (failures.length) throw new Error(failures.join('; '));
  return count;
}

export async function cleanupSsm(ssm, commands, vpcId, now) {
  if (!vpcId || !Number.isFinite(now)) throw new Error('Missing janitor VPC or current time');
  const results = await Promise.allSettled([
    cleanSsmType(ssm, commands, vpcId, now, 'Document'),
    cleanSsmType(ssm, commands, vpcId, now, 'Parameter'),
  ]);
  const errors = results.filter(result => result.status === 'rejected').map(result => result.reason.message);
  if (errors.length) throw new Error(errors.join('; '));
  return { documents: results[0].value, parameters: results[1].value };
}

export async function handler() {
  const [ec2Commands, ssmCommands] = await Promise.all([
    import('@aws-sdk/client-ec2'), import('@aws-sdk/client-ssm'),
  ]);
  const now = Date.now();
  const vpcId = process.env.ACCEPTANCE_VPC_ID;
  const results = await Promise.allSettled([
    terminateExpired(new ec2Commands.EC2Client({}), ec2Commands, vpcId, now),
    cleanupSsm(new ssmCommands.SSMClient({}), ssmCommands, vpcId, now),
  ]);
  const errors = results.filter(result => result.status === 'rejected').map(result => result.reason.message);
  if (errors.length) throw new Error(errors.join('; '));
  console.log(`Terminated ${results[0].value} instances and deleted ` +
    `${results[1].value.documents} documents and ${results[1].value.parameters} parameters`);
}
