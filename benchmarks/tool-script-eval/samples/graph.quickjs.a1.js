function main() {
  const graph = callTool("graph", {});
  const nodes = new Map();
  const heap = [];
  const order = [];

  function push(id) {
    let i = heap.length;
    heap.push(id);
    while (i > 0) {
      const p = (i - 1) >> 1;
      if (!(id < heap[p])) break;
      heap[i] = heap[p];
      i = p;
    }
    heap[i] = id;
  }

  function pop() {
    const first = heap[0];
    const last = heap.pop();
    if (heap.length > 0) {
      let i = 0;
      while (true) {
        let c = 2 * i + 1;
        if (c >= heap.length) break;
        if (c + 1 < heap.length && heap[c + 1] < heap[c]) c++;
        if (!(heap[c] < last)) break;
        heap[i] = heap[c];
        i = c;
      }
      heap[i] = last;
    }
    return first;
  }

  for (const node of graph) {
    nodes.set(node.id, { remaining: node.deps.length, dependents: [] });
  }
  for (const node of graph) {
    for (const dep of node.deps) {
      nodes.get(dep).dependents.push(node.id);
    }
    if (node.deps.length === 0) push(node.id);
  }

  while (heap.length > 0) {
    const id = pop();
    order.push(id);
    for (const dependent of nodes.get(id).dependents) {
      const state = nodes.get(dependent);
      state.remaining--;
      if (state.remaining === 0) push(dependent);
    }
  }
  return { order: order, cycle: order.length !== graph.length };
}