# Overdracht: F1 Live Tracker

Stand van 28 december 2026. Lees dit eerst; daarna `README.md` voor wat de app doet.

## Wat het is

Een F1-dashboard in één bestand (`index.html`, ca. 316 kB, gewone JavaScript zonder bouwstap):
- baankaart met auto's
- tijdentoren en WK-stand met titelstrijd
- vlaggen en race control
- weer- en regenradar
- boardradio met tekst
- gevechten en inhaalacties
- banden en racetempo
- telemetrie en rondevergelijking
- F2 live

Het staat als installeerbare app (PWA) op GitHub Pages.

- Openen: https://unlucky89lj.github.io/f1/ (de oude link met `f1-live-tracker` werkt niet meer)
- Broncode: https://github.com/unlucky89lj/f1 (branch `main`; heette eerder `f1-live-tracker`)
- De gebruiker is Luuk. Hij heeft F1 TV Pro en MultiViewer op zijn Mac. Die Mac is oud en kan de Claude desktop-app niet draaien.

## Werkafspraken

- Schrijf alles in natuurlijk Nederlands: antwoorden, zichtbare tekst in de app, codecommentaar en foutmeldingen.
- Commit altijd als `unlucky89lj <unlucky89lj@users.noreply.github.com>` (zie `CLAUDE.md`).
- Werk direct in `index.html`. De PWA-regels (manifest, iconen, service worker) staan er al in.
- Hoog bij elke uitgave de cachenaam in `sw.js` op (nu `f1-v41`). Dat ruimt oude offline kopieën op; met internet haalt de app altijd eerst de nieuwste versie op. `/uitgave` doet dit voor je.
- Vraag eerst toestemming voor je in zijn browser of accounts iets doet. Hij wil live meekijken in het Chrome-venster waar hij zelf zit, niet via schermafbeeldingen.
- Wijzigingen gaan rechtstreeks naar `main`; er zijn geen pull requests.

## Mappen

| Map of bestand | Wat |
|---|---|
| `index.html` | De hele app. |
| `sw.js`, `manifest.webmanifest`, `icon-*.png`, `og.png` | PWA en deelplaatje. |
| `helper/` | **F1 Koppeling 1.3**: een klein Go-programma voor op de computer (`main.go`, `f1.go`, `radio.go`) plus de downloads `F1-Koppeling-Mac.zip` en `F1-Koppeling-Windows.zip`. |
| `netlify-radio/` | Doorgeefluik op Netlify (https://f1-radio-w1s9.netlify.app, functie `radio.mjs`). Het haalt alleen de boardradiobestanden van F1 op, zodat de browser ze kan uitschrijven. |

## Databronnen

- **OpenF1**: terugkijken gratis vanaf 2023. Live alleen met een betaald Sponsor-account.
- **Live zonder account**: rechtstreeks uit de F1 live timing. Tijden, banden, race control en weer. De plek op de baan wordt geschat uit de mini-sectoren.
- **Echte posities en telemetrie live**: via F1 Koppeling met Luuks eigen F1 TV-token. Dat plakt hij op http://127.0.0.1:10102/; het is ca. 4 dagen geldig.
- **MultiViewer** (localhost:10101): echte onboards bij gevechten en inhaalacties, gelijk lopen met de video, live data uit de Live Timing van MultiViewer. MultiViewer laat websites niet zelf verbinden, daarom loopt het via F1 Koppeling.
- **F2**: officiële F2 live timing. Alleen live, geen GPS.
- **Overig**: Jolpica (WK-stand als terugval), RainViewer, Open-Meteo, Esri. Circuitlijnen van bacinger/f1-circuits (MIT).

## F1 Koppeling (helper)

- Luistert alleen op `127.0.0.1:10102`.
- Laat alleen `https://unlucky89lj.github.io` toe, plus `localhost` en `127.0.0.1` als exacte naam. Het lek met `null` en voorvoegsels is gedicht.
- Bouwen: `go run bouw.go` in de map `helper`. Dat maakt beide zipbestanden opnieuw, voor Mac (Intel en Apple Silicon in één app) en Windows. Alleen Go is nodig.
- Luuks Mac is een MacBook Pro uit 2015 (Intel) met macOS 12.7.6. Het bouwscript gebruikt daarom vast Go 1.26: Go 1.27 vraagt macOS 13.
- Nieuwe versie: pas het nummer aan in `main.go` en `radio.go`. Het bouwscript stopt als die twee verschillen.
- De Mac waarschuwt bij de eerste keer openen. Dan: Systeeminstellingen → Privacy en beveiliging → **Toch openen**.

## Testen

- `node .claude/controleer.js` controleert de JavaScript-syntaxis. In Claude Code gebeurt dit vanzelf vóór elke commit (`.claude/settings.json`).
- `node .claude/opstarttest.js` kijkt of de app start zonder fouten, zonder internet en zonder kaart of livedata. Hiervoor is Playwright nodig.
- `node .claude/multiviewertest.js` test de koppeling met MultiViewer: de echte app en het echte F1 Koppeling met een nagebootste MultiViewer (velden volgens het schema van MultiViewer 2.15.2). Hiervoor zijn Go en Playwright nodig; het duurt ongeveer een halve minuut.
- `/uitgave` in Claude Code draait de eerste twee, en de MultiViewer-test als die koppeling is gewijzigd. Daarna hoogt hij de cachenaam op, commit en pusht.
- Verdere tests zijn er niet. Eerder werd getest met headless Playwright, waarbij OpenF1, MultiViewer en F1 Koppeling werden nagebootst. Die scripts zijn niet bewaard.

## Open punten

- Kijken via de Live Timing van MultiViewer is alleen met nagebootste data getest. Een herhaling in MultiViewer gebruikt dezelfde code, dus dat kan op elk moment op Luuks Mac getest worden. Daarna nog tijdens een echte sessie.
- Chrome blokkeert F1 Koppeling tot de website toegang tot het lokale netwerk heeft. Is die geweigerd, dan legt het venster Echte beelden uit hoe je dat aanzet.
- F1 Koppeling is voor macOS 12 opnieuw gebouwd, maar nog niet op Luuks Mac geopend.
