const project = 'pfsense-nexus-acceptance';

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
        const timestamp = Date.parse(expiry);
        if (tags.AcceptanceVpc !== vpcId || !expiry || !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/.test(expiry) ||
          !Number.isFinite(timestamp) || new Date(timestamp).toISOString() !== expiry.replace('Z', '.000Z')) {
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

export async function handler() {
  const commands = await import('@aws-sdk/client-ec2');
  const ec2 = new commands.EC2Client({});
  const count = await terminateExpired(ec2, commands, process.env.ACCEPTANCE_VPC_ID, Date.now());
  console.log(`Terminated ${count} expired acceptance instances`);
}
