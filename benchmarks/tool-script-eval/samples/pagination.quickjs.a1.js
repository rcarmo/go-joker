function main() {
  const ids = new Set();
  let cursor = null;
  do {
    const page = callTool("list_issues", { cursor: cursor });
    for (const issue of page.items) {
      if (issue.state === "open" && issue.priority >= 2) {
        ids.add(issue.id);
      }
    }
    cursor = page.nextCursor;
  } while (cursor !== null);
  return Array.from(ids).sort();
}