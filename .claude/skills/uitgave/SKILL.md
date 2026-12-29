---
name: uitgave
description: Controleert de F1 Live Tracker en zet een nieuwe versie online via main.
disable-model-invocation: true
---

# Nieuwe versie uitgeven

Werk vanuit de hoofdmap van het project. Stop bij de eerste stap die mislukt en meld wat er misging; push dan niets.

1. Bekijk `git status` en `git diff`. Is er niets gewijzigd en niets te pushen, meld dat en stop. Staat er iets tussen wat er niet bij hoort, vraag dan eerst wat ermee moet.
2. Controleer dat je op `main` zit. Draai `git fetch origin main`; loopt `origin/main` voor, haal dat dan eerst binnen.
3. Draai `node .claude/controleer.js` en daarna `node .claude/opstarttest.js`. Is er iets gewijzigd aan MultiViewer in `index.html` of aan de map `helper`, draai dan ook `node .claude/multiviewertest.js`.
4. Is `index.html`, `sw.js`, het manifest of een icoon gewijzigd, hoog dan het nummer in de cachenaam boven in `sw.js` met één op (`f1-v39` wordt `f1-v40`), één keer per uitgave. Pas het nummer in `HANDOFF.md` ook aan.
5. Commit als `unlucky89lj <unlucky89lj@users.noreply.github.com>` met een korte Nederlandse omschrijving van wat de gebruiker merkt. Voeg alleen de bedoelde bestanden toe.
6. Push met `git push origin main`, zonder force.
7. Meld het nieuwe versienummer, wat er is gewijzigd en wat niet getest is. GitHub Pages heeft daarna nog enkele minuten nodig.
