// Opent index.html in een testbrowser zonder internet en kijkt of de app start zonder JavaScript-fouten.
// shortcut: externe bronnen zijn geblokkeerd, dus kaart en livedata blijven ongetest; daarvoor is nagebootste data nodig.
const fs = require('fs'), path = require('path');
const { chromium } = require('playwright');
const root = path.join(__dirname, '..');

(async () => {
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ serviceWorkers: 'block' });
    const fouten = [];
    page.on('pageerror', e => fouten.push(e.message));
    await page.route('**/*', r => {
      const u = new URL(r.request().url());
      const bestand = path.join(root, u.pathname === '/' ? 'index.html' : u.pathname);
      return u.host === 'localhost' && fs.existsSync(bestand) ? r.fulfill({ path: bestand }) : r.abort();
    });
    await page.goto('http://localhost/');
    await page.getByText('Welkom bij de F1 Live Tracker').waitFor({ timeout: 10000 });
    await page.waitForTimeout(3000); // fouten na het laden ook opvangen
    if (fouten.length) throw new Error('JavaScript-fouten:\n' + fouten.join('\n'));
    console.log('App start zonder fouten.');
  } finally { await browser.close(); }
})().catch(e => { console.error('Opstarttest mislukt: ' + e.message); process.exit(1); });
