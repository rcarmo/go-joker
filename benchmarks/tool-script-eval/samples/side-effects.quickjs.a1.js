function main() {
  const jobs = callTool("jobs", {});
  const seen = new Set();
  const tickets = [];
  for (const job of jobs) {
    if (!job.enabled || job.owner === null || job.owner === "" || seen.has(job.id)) continue;
    seen.add(job.id);
    tickets.push(callTool("enqueue", { id: job.id }).ticket);
  }
  return tickets;
}