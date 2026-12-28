// Controleert de JavaScript-syntaxis van index.html en sw.js.
// Los te draaien: node .claude/controleer.js
// Als hook (--hook) doet hij alleen iets bij een git commit; exitcode 2 houdt die commit tegen.
const fs = require('fs'), path = require('path'), vm = require('vm');
const root = path.join(__dirname, '..');

if (process.argv.includes('--hook')) {
  const { command = '' } = JSON.parse(fs.readFileSync(0, 'utf8')).tool_input || {};
  if (!/\bgit\b[^;&|\n]*\scommit\b/.test(command)) process.exit(0);
}

const fouten = [];
const controleer = (code, filename, lineOffset = 0) => {
  try { new vm.Script(code, { filename, lineOffset }); }
  catch (e) { fouten.push(e.stack.split('\n    at ')[0]); }
};

const html = fs.readFileSync(path.join(root, 'index.html'), 'utf8');
let aantal = 0;
for (const m of html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi)) {
  if (/\b(src|type)\s*=/i.test(m[1])) continue; // shortcut: slaat type="module" over, aanpassen zodra de app modules gebruikt
  aantal++;
  const begin = m.index + m[0].indexOf('>') + 1;
  controleer(m[2], 'index.html', html.slice(0, begin).split('\n').length - 1);
}
if (!aantal) fouten.push('Geen script gevonden in index.html.');
controleer(fs.readFileSync(path.join(root, 'sw.js'), 'utf8'), 'sw.js');

if (fouten.length) {
  console.error('Syntaxiscontrole mislukt:\n' + fouten.join('\n\n'));
  process.exit(2);
}
console.log('Syntaxis in orde.');
