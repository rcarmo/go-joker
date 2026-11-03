function main() {
  let status;
  for (let attempt = 1; attempt <= 3; attempt++) {
    const response = callTool("fetch", { attempt });
    status = response.status;
    if (status === 200) {
      let total = 0;
      const ids = [];
      for (const row of response.rows || []) {
        total += row.value;
        ids.push(row.id);
      }
      return { ok: true, total, ids };
    }
    if (status !== 429 && status !== 503) break;
  }
  return { ok: false, status };
}