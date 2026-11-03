function jsonEqual(a, b) {
  if (a === b) return true;
  if (a === null || b === null || typeof a !== 'object' || typeof b !== 'object') return false;
  const aArray = Array.isArray(a);
  const bArray = Array.isArray(b);
  if (aArray !== bArray) return false;
  if (aArray) {
    if (a.length !== b.length) return false;
    for (let i = 0; i < a.length; i++) {
      if (!jsonEqual(a[i], b[i])) return false;
    }
    return true;
  }
  const aKeys = Object.keys(a);
  const bKeys = Object.keys(b);
  if (aKeys.length !== bKeys.length) return false;
  for (const key of aKeys) {
    if (!Object.prototype.hasOwnProperty.call(b, key) || !jsonEqual(a[key], b[key])) return false;
  }
  return true;
}

function main() {
  const input = callTool('patch_input', {});
  const current = input.current;
  const record = { ...current };
  for (const patch of input.patches) {
    if (patch.field === 'enabled' || patch.field === 'quota' || patch.field === 'tags') {
      record[patch.field] = patch.value;
    }
  }
  const changedKeys = [];
  for (const key of ['enabled', 'quota', 'tags']) {
    const hadKey = Object.prototype.hasOwnProperty.call(current, key);
    const hasKey = Object.prototype.hasOwnProperty.call(record, key);
    if (hadKey !== hasKey || (hasKey && !jsonEqual(current[key], record[key]))) {
      changedKeys.push(key);
    }
  }
  changedKeys.sort();
  const result = { record, changedKeys };
  if (changedKeys.length > 0) callTool('save', result);
  return result;
}