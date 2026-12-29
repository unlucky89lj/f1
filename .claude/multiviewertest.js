// Test de koppeling met MultiViewer: de echte app en het echte F1 Koppeling, met een nagebootste MultiViewer.
// De velden en types volgen het GraphQL-schema van MultiViewer 2.15.2 (uit de Python-bibliotheek mvf1 2.2.0).
// Draaien: node .claude/multiviewertest.js   (Go en Playwright nodig; poort 10101 en 10102 moeten vrij zijn)
// shortcut: de inhoud van de live timing is zelfbedacht; alleen een echte sessie of herhaling bewijst dat die klopt.
const fs = require('fs'), os = require('os'), path = require('path'), http = require('http');
const { execFileSync, spawn } = require('child_process');
const { chromium } = require('playwright');
const root = path.join(__dirname, '..');
const wacht = ms => new Promise(r => setTimeout(r, ms));

// ---------- nagebootste MultiViewer ----------
const VELDEN = new Set('ArchiveStatus AudioStreams CarData ChampionshipPrediction ContentStreams DriverList ExtrapolatedClock Heartbeat LapCount LapSeries PitLaneTimeCollection Position RaceControlMessages SessionData SessionInfo SessionStatus TeamRadio TimingAppData TimingData TimingStats TopThree TrackStatus WeatherData'.split(' '));
const START = Date.parse('2026-12-06T13:00:00Z'), RONDE = 8000; // korte ronden, dan is de baan snel compleet
const mv = { key: 9001, basis: START + 60000, sinds: Date.now(), pauze: false, timing: true, videoTijd: 100, videoTs: Date.now(), spelers: [], aanroepen: [] };
const baantijd = () => mv.basis + (mv.pauze ? 0 : Date.now() - mv.sinds);
const zet = (t, pauze = mv.pauze) => { mv.basis = t; mv.sinds = Date.now(); mv.pauze = pauze; };
const COUREURS = [[1, 'NOR', 'McLaren', 'FF8000'], [3, 'VER', 'Red Bull Racing', '3671C6'], [16, 'LEC', 'Ferrari', 'E80020']];
const sec = ms => (ms / 1000).toFixed(3), iso = t => new Date(t).toISOString();

function toestand() {
  const t = baantijd(), lijnen = {}, app = {}, lijst = {}, batches = [], autos = [];
  COUREURS.forEach(([nr, tla, team, kleur], i) => {
    const duur = RONDE + i * 100, n = Math.max(0, Math.floor((t - START) / duur));
    lijst[nr] = { RacingNumber: String(nr), Tla: tla, FullName: tla, TeamName: team, TeamColour: kleur, Line: i + 1 };
    lijnen[nr] = { Position: String(i + 1), GapToLeader: i ? '+' + (i * 1.5).toFixed(3) : 'LAP ' + (n + 1), IntervalToPositionAhead: { Value: i ? '+1.500' : '' },
      NumberOfLaps: n, LastLapTime: { Value: n ? sec(duur) : '' }, BestLapTime: n ? { Value: sec(duur), Lap: 1 } : { Value: '' }, InPit: false, PitOut: false };
    app[nr] = { Stints: { 0: { Compound: i ? 'HARD' : 'MEDIUM', New: 'true', TotalLaps: n, StartLaps: 0 } } };
  });
  for (let b = Math.floor((t - 1500) / 100) * 100; b <= t; b += 100) {
    const e = {}, c = {};
    COUREURS.forEach(([nr], i) => {
      const h = 2 * Math.PI * (b - START) / (RONDE + i * 100);
      e[nr] = { Status: 'OnTrack', X: Math.round(5000 * Math.cos(h)), Y: Math.round(3000 * Math.sin(h)), Z: 0 };
      c[nr] = { Channels: { 0: 11000, 2: 250 + i, 3: 7, 4: 100, 5: 0, 45: 0 } };
    });
    batches.push({ Timestamp: iso(b), Entries: e }); autos.push({ Utc: iso(b), Cars: c });
  }
  return {
    SessionInfo: { Key: mv.key, Type: 'Race', Name: 'Race', StartDate: '2026-12-06T17:00:00', EndDate: '2026-12-06T19:00:00', GmtOffset: '04:00:00', Path: '2026/Test/Race/',
      Meeting: { Key: 1301, Name: 'Test GP', Location: 'Testbaan', Country: { Name: 'Testland' }, Circuit: { Key: 999, ShortName: 'Testbaan' } } },
    DriverList: lijst, TimingData: { Lines: lijnen }, TimingAppData: { Lines: app }, TrackStatus: { Status: '1', Message: 'AllClear' }, LapCount: { CurrentLap: 1, TotalLaps: 58 },
    WeatherData: { AirTemp: '26.1', TrackTemp: '33.4', Humidity: '55', Pressure: '1015', Rainfall: '0', WindSpeed: '1.2', WindDirection: '90' },
    RaceControlMessages: { Messages: [{ Utc: '2026-12-06T13:00:01', Lap: 1, Category: 'Flag', Flag: 'GREEN', Scope: 'Track', Message: 'GREEN LIGHT' }] },
    TeamRadio: { Captures: [{ Utc: '2026-12-06T13:00:02.1Z', RacingNumber: '3', Path: 'TeamRadio/VER_1.mp3' }] },
    Position: { Position: batches }, CarData: { Entries: autos },
    PitLaneTimeCollection: { PitTimes: { 16: { RacingNumber: '16', Duration: '22.4', Lap: '1' } } },
  };
}

function antwoord({ query, variables = {} }) {
  const m = query.match(/playerCreate|playerDelete|playerSync/);
  if (m) {
    mv.aanroepen.push([m[0], variables]);
    if (m[0] === 'playerCreate') { const id = String(50 + mv.aanroepen.length); mv.spelers.push({ id, type: 'OBC', dn: variables.i.driverNumber }); return { playerCreate: id }; }
    if (m[0] === 'playerDelete') mv.spelers = mv.spelers.filter(p => p.id !== variables.id);
    return { [m[0]]: true };
  }
  const uit = {}, st = query.match(/f1LiveTimingState \{([^}]*)\}/);
  if (st) {
    const velden = st[1].trim().split(/\s+/), fout = velden.find(v => !VELDEN.has(v));
    if (fout) throw new Error(`Cannot query field "${fout}" on type "F1LiveTimingState".`);
    const alles = toestand();
    uit.f1LiveTimingState = mv.timing ? Object.fromEntries(velden.map(v => [v, alles[v] ?? null])) : null;
  }
  // BigInt komt als tekst
  if (query.includes('f1LiveTimingClock')) uit.f1LiveTimingClock = mv.timing ? { paused: mv.pauze, systemTime: String(mv.sinds), trackTime: String(mv.basis), liveTimingStartTime: String(START) } : null;
  if (query.includes('players')) {
    // currentTime is de stand bij de laatste update (ts), interpolatedCurrentTime de stand van nu
    const state = { ts: mv.videoTs, paused: false, currentTime: mv.videoTijd, interpolatedCurrentTime: mv.videoTijd + (Date.now() - mv.videoTs) / 1000 };
    uit.players = [{ id: '7', type: 'ADDITIONAL', state, driverData: null, streamData: { contentId: '1000', meetingKey: '1301', sessionKey: String(mv.key), title: 'Test GP Race' } },
      ...mv.spelers.map(p => ({ id: p.id, type: 'OBC', state, driverData: { driverNumber: p.dn, tla: '' }, streamData: { contentId: '1000', meetingKey: '1301', sessionKey: String(mv.key), title: 'Onboard' } }))];
  }
  return uit;
}
let server;
const startMv = () => new Promise((ok, mis) => {
  server = http.createServer((q, r) => {
    let b = ''; q.on('data', d => b += d); q.on('end', () => {
      let j; try { j = { data: antwoord(JSON.parse(b)) }; } catch (e) { j = { errors: [{ message: e.message }] }; }
      r.setHeader('Content-Type', 'application/json'); r.end(JSON.stringify(j));
    });
  }).on('error', mis).listen(10101, '127.0.0.1', ok);
});
const stopMv = () => new Promise(r => { server.close(r); server.closeAllConnections(); });

// ---------- de test ----------
(async () => {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'mvtest'));
  let helper, browser, mislukt = 0;
  try {
    const exe = path.join(tmp, 'koppeling');
    execFileSync('go', ['build', '-o', exe, 'main.go', 'f1.go', 'radio.go'], { cwd: path.join(root, 'helper'), stdio: 'inherit' });
    await startMv();
    helper = spawn(exe, { env: { ...process.env, HOME: tmp, XDG_CONFIG_HOME: tmp } }); // niet bij een echt F1 TV-token kunnen
    await wacht(500);
    if (helper.exitCode !== null) throw new Error('F1 Koppeling start niet; draait er al een op poort 10102?');

    browser = await chromium.launch();
    const ctx = await browser.newContext({ serviceWorkers: 'block', permissions: [], viewport: { width: 1400, height: 900 } });
    const page = await ctx.newPage(), fouten = [];
    page.on('pageerror', e => fouten.push(e.message));
    // de app staat in een afgesloten blok; geef de test er een kijkluikje in, alleen in deze browser
    const bron = fs.readFileSync(path.join(root, 'index.html'), 'utf8'), app = bron.replace(/\n\}\s*<\/script>/, '\nwindow.kijk=c=>eval(c);$&');
    if (app === bron) throw new Error('het einde van het script in index.html is niet gevonden');
    await page.route('**/*', r => {
      const u = new URL(r.request().url());
      if (u.host === '127.0.0.1:10102') return r.continue();
      if (u.host === 'localhost' && u.pathname === '/') return r.fulfill({ contentType: 'text/html; charset=utf-8', body: app });
      const f = path.join(root, u.pathname);
      return u.host === 'localhost' && fs.existsSync(f) ? r.fulfill({ path: f }) : r.abort();
    });
    await page.goto('http://localhost/');
    const js = code => page.evaluate(c => window.kijk(c), code);
    const stap = async (naam, code, ms = 6000) => {
      const eind = Date.now() + ms; let v;
      do { try { v = typeof code === 'string' ? await js(code) : await code(); } catch (e) { v = null; } if (v === true) break; await wacht(200); } while (Date.now() < eind);
      if (v !== true) mislukt++;
      console.log((v === true ? 'goed   ' : 'MISLUKT') + '  ' + naam);
      return v === true;
    };
    const inPas = async () => Math.abs(await js('S.t') - (baantijd() - 1200)) < 700;

    // Chrome weigert eerst de toegang tot F1 Koppeling, zoals wanneer je op Blokkeren klikt
    await page.getByText('Aan de slag').click();
    await js(`$('mvb').click()`);
    await stap('toegang geblokkeerd: uitleg in beeld', `MV.denied===true&&$('mvbox').innerText.includes('Je browser blokkeert de verbinding')&&!$('mvbox').innerText.includes('draait niet op deze computer')`);
    if (process.argv[2]) await page.locator('#mvbox').screenshot({ path: process.argv[2].replace('.png', '-blok.png') });
    await ctx.grantPermissions(['local-network-access']);
    if (!await stap('verbindt via F1 Koppeling en neemt de Live Timing over', `S.src==='mv'&&S.mode==='live'`)) throw new Error('geen verbinding: ' + await js('MV.err'));
    await stap('uitleg verdwijnt na toestaan', `!/blokkeert|draait niet/.test($('mvbox').innerText)&&$('mvbox').innerText.includes('Verbonden')`);
    await stap('herkent een herhaling (geen live sessie)', `mvReplay()===true`);
    await stap('sessiegegevens en starttijd kloppen', `S.sess.session_key===9001&&S.t0===${START}`);
    await stap('3 coureurs met positie, banden en ronden', `Object.keys(S.drivers).length===3&&S.pos[1].at(-1).p===1&&S.stints[1][0].compound==='MEDIUM'&&S.laps[1].length>0`);
    await stap('gat naar de leider', `S.iv[3].at(-1).gap===1.5`);
    await stap('weer, race control en boardradio', `S.wx.at(-1).air_temperature===26.1&&S.rc[0].message==='GREEN LIGHT'&&S.radio[0].recording_url.endsWith('/2026/Test/Race/TeamRadio/VER_1.mp3')`);
    await stap('telemetrie komt binnen', `MVL.car[3].at(-1).s===251`);
    await stap('pitstop staat op het moment in de herhaling', `S.pits.length===1&&Math.abs(S.pits[0].t-S.t)<60000`);
    await stap('stapt midden in de sessie in, met ronden van daarvoor', `S.laps[1].some(l=>l.d&&l.n>1&&l.s<S.t-30000)`, 0);
    await stap('klok loopt gelijk met MultiViewer', inPas);
    await stap('baan wordt uit een gereden ronde getekend', `S.track.length>50&&Math.max(...S.track.map(p=>p[0]))>4500&&Math.min(...S.track.map(p=>p[0]))<-4500`, 30000);
    await stap('tijdentoren toont de coureurs', `['NOR','VER','LEC'].every(x=>document.body.innerText.includes(x))`);

    zet(baantijd(), true);
    await wacht(2500); const stil = await js('S.t'); await wacht(1500);
    await stap('pauze: dashboard staat stil', async () => Math.abs(await js('S.t') - stil) < 200 && inPas(), 1000);
    zet(baantijd(), false);
    await stap('verder na pauze', inPas);
    zet(START + 5000);
    await stap('terugspoelen', inPas, 10000);
    zet(START + 90000);
    await stap('vooruitspoelen', inPas, 10000);

    await js('mvOnboard(3,true)');
    await stap('opent de onboard van de gekozen rijder', async () => mv.aanroepen.some(([n, v]) => n === 'playerCreate' && v.i.driverNumber === 3 && v.i.contentId === '1000'));
    await stap('zet andere video gelijk met de hoofdvideo', async () => mv.aanroepen.some(([n, v]) => n === 'playerSync' && v.id === '7'));
    await js('mvOnboard(16,true)');
    await stap('ruimt de vorige onboard op', async () => mv.spelers.length === 1 && mv.spelers[0].dn === 16, 8000);

    mv.key = 9002;
    await stap('andere sessie in MultiViewer', `S.sess.session_key===9002&&S.src==='mv'`, 8000);
    await stopMv();
    await stap('MultiViewer dicht: duidelijke melding', `MV.ok===false&&MV.helper===true`, 8000);
    await startMv();
    await stap('MultiViewer weer open: gaat vanzelf verder', async () => await js('MV.ok') && inPas(), 10000);

    // alleen video, zonder Live Timing: de tijd komt dan van de video zelf
    mv.timing = false; mv.videoTs = Date.now() - 30000;
    await stap('videotijd is de stand van nu, niet van de laatste update', async () => { const v = await js('MV.clock===null&&mvVideo().t'); return v !== false && Math.abs(v - (mv.videoTijd * 1000 + Date.now() - mv.videoTs)) < 1000; });

    zet(Date.now() - 3000); mv.timing = true;
    await js('startMvLive()');
    await stap('live sessie wordt niet als herhaling gezien', `S.src==='mv'&&mvReplay()===false`, 8000);
    await stap('geen JavaScript-fouten', async () => fouten.length === 0, 0);
    if (fouten.length) console.log(fouten.join('\n'));
    if (process.argv[2]) await page.screenshot({ path: process.argv[2] });
  } finally {
    if (browser) await browser.close(); if (helper) helper.kill(); if (server) { server.close(); server.closeAllConnections(); }
    fs.rmSync(tmp, { recursive: true, force: true });
  }
  console.log(mislukt ? `\n${mislukt} onderdeel/onderdelen mislukt.` : '\nMultiViewer-koppeling in orde.');
  process.exit(mislukt ? 1 : 0);
})().catch(e => { console.error('Test gestopt: ' + e.message); process.exit(1); });
