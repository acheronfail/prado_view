// Functional smoke test for generated report JS without a browser or network.
// This checks execution and filter edge cases, not visual layout.
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const html = fs.readFileSync(process.argv[2], 'utf8');
const script = html.split('<script>')[1].split('</script>')[0];
const elements = new Map();
const canvases = ['timings', 'rpm', 'pressure', 'spread', 'ratio', 'temperature', 'battery'];
function element(id = '') {
  const e = {id, style: {}, dataset: {}, children: [], checked: true, value: '',
    append(...v) { this.children.push(...v); },
    replaceChildren(...v) { this.children = v; },
    addEventListener() {},
    getBoundingClientRect() { return {width: 800, height: 260, left: 0}; },
    getContext() { return new Proxy({}, {get: () => () => {}}); },
    querySelectorAll() { return this.children.flatMap(c => c.children || []).filter(c => typeof c === 'object'); }
  };
  return e;
}
for (const id of [...canvases, 'duration','rate','timebase','source','skew','channels','summary','window','tooltip','petrol','gas','mode','start','end','reset','csv','insight']) elements.set(id, element(id));
elements.get('start').value = '0';
elements.get('end').value = '1000';
elements.get('mode').value = 'all';
const context = vm.createContext({document: {
  getElementById: id => elements.get(id), createElement: () => element(),
  querySelectorAll: selector => selector === 'canvas' ? canvases.map(id => elements.get(id)) : []
}, window: {devicePixelRatio: 1, addEventListener() {}}, setTimeout});
vm.runInContext(script, context);
const count = vm.runInContext('samples.length', context);
assert(elements.get('window').textContent.startsWith(count + ' snapshots'));
// A mode absent from the data must show an empty selection, not a substituted sample.
elements.get('mode').value = 'absent-mode';
vm.runInContext('render()', context);
assert(elements.get('window').textContent.startsWith('0 snapshots'));
assert.equal(vm.runInContext('Object.values(plots).every(p=>p===null)', context), true);
elements.get('mode').value = 'all';
vm.runInContext('render()', context);
assert(elements.get('window').textContent.startsWith(count + ' snapshots'));
assert(elements.get('summary').children.length === 10);
console.log(`Report JS passed: ${count} samples, empty-mode handling and reset.`);
