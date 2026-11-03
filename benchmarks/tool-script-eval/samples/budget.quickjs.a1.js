function main() {
  const plan = callTool("plan", {});
  const candidates = plan.candidates.filter(c => c.enabled);
  candidates.sort((a, b) => a.risk - b.risk || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
  let remainingCents = plan.budgetCents;
  const approved = [];
  for (const candidate of candidates) {
    if (candidate.costCents <= remainingCents) {
      const result = callTool("approve", {id: candidate.id});
      remainingCents -= candidate.costCents;
      approved.push(result.receipt);
    }
  }
  return {approved, remainingCents};
}