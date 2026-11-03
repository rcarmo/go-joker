function main() {
  const rows = callTool("metrics", {});
  const groups = new Map();
  for (const row of rows) {
    let group = groups.get(row.service);
    if (group === undefined) {
      group = { service: row.service, count: 0, failures: 0, sum: 0, samples: 0 };
      groups.set(row.service, group);
    }
    group.count++;
    if (row.ok === false) group.failures++;
    if (row.latencyMs !== null) {
      group.sum += row.latencyMs;
      group.samples++;
    }
  }
  return Array.from(groups.values(), group => ({
    service: group.service,
    count: group.count,
    failures: group.failures,
    meanMs: group.samples === 0 ? null : group.sum / group.samples
  })).sort((a, b) => a.service < b.service ? -1 : a.service > b.service ? 1 : 0);
}