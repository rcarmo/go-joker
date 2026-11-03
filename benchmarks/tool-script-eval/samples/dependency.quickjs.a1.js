function main() {
  const targets = callTool("targets", {});
  const seen = new Set();
  const result = [];
  for (const id of targets) {
    if (seen.has(id)) continue;
    seen.add(id);
    const status = callTool("status", {id});
    if (status.ready) {
      const deployment = callTool("deploy", {id, token: status.token});
      result.push({id, version: deployment.version});
    }
  }
  return result;
}