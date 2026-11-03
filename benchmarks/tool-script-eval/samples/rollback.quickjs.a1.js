function main() {
  const created = [];
  try {
    const resources = callTool("resources", {});
    for (const resource of resources) {
      if (resource.exists) continue;
      callTool("create", {id: resource.id});
      created.push(resource.id);
      callTool("configure", {id: resource.id});
    }
    return {ok: true, created: created};
  } catch (error) {
    const rolledBack = [];
    for (let i = created.length - 1; i >= 0; i--) {
      callTool("delete", {id: created[i]});
      rolledBack.push(created[i]);
    }
    return {ok: false, rolledBack: rolledBack};
  }
}