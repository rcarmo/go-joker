function main() {
  const orders = callTool("orders", {});
  const totals = new Map();
  for (const order of orders) {
    if (!order.paid) continue;
    totals.set(order.customerId, (totals.get(order.customerId) ?? 0) + order.totalCents);
  }
  const result = [];
  for (const [customerId, totalCents] of totals) {
    const customer = callTool("customer", { id: customerId });
    if (customer.region === "EU") {
      result.push({ customerId, name: customer.name, totalCents });
    }
  }
  result.sort((a, b) => a.customerId < b.customerId ? -1 : a.customerId > b.customerId ? 1 : 0);
  return result;
}