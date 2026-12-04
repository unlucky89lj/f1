# F1 Live Tracker

Live timing-dashboard voor de Formule 1: baankaart met auto's, tijdentoren, vlaggen, weer- en regenradar, boardradio (met tekst) en WK-stand.

Open: https://unlucky89lj.github.io/f1/

## F2 live

De knop **F2 live** toont de Formule 2, rechtstreeks uit de officiële F2 live timing. Daar is geen account of extra programma voor nodig, dus het werkt ook op de telefoon.

- Tijdentoren met snelste en laatste ronde, gaten, teamkleuren, weer, commentaar en vlaggen (safety car, VSC, rode vlag, finish).
- De F2-feed geeft geen GPS. De plek van elke auto op de baan is daarom geschat uit zijn sectortijden.
- Alleen live. Na een sessie toont het de uitslag van de laatste sessie. Er is geen terugkijken, en geen banden, telemetrie of boardradio.
- WK-stand met titelstrijd voor de slotronde in Abu Dhabi. De F2-site laat zijn stand niet door een browser lezen, dus de stand van na de kwalificatie staat in de app. De uitslagen van de sprintrace en de hoofdrace worden onthouden zodra je F2 live opent nadat die race klaar is.

## Titelstrijd

In het tabblad WK-stand staat bovenaan wie nog kampioen kan worden, hoeveel punten er nog te verdienen zijn en, bij één race te gaan, welke uitslagen daarvoor nodig zijn. Tijdens de race staat erbij hoe het zou aflopen als de race nu stopt.

## Echte posities met je F1 TV-account

Zonder account schat het dashboard tijdens een F1-sessie de plek van elke auto uit de mini-sectoren. Met een eigen F1 TV-abonnement kan het hulpprogramma **F1 Koppeling** (map `helper`, alleen op een computer) de echte posities en telemetrie bij F1 ophalen.

1. Start F1 Koppeling en open http://127.0.0.1:10102/.
2. Plak daar je F1 TV-token (de waarde van het cookie `login-session` op f1tv.formula1.com). Het token blijft op je eigen computer en gaat alleen naar F1. Het is ongeveer 4 dagen geldig.
3. Klik in het dashboard op **Live**. De eerste keer op een circuit tekent het dashboard de baan eerst uit één echte ronde.

Dit is geen officiële koppeling van F1. Zonder token werkt alles zoals eerst.

## Boardradio als tekst

Klik bij Boardradio op **Tekst**. Een spraakmodel in je browser schrijft de berichten uit (Engels); de tekst blijft op je apparaat. Werkt ook op de telefoon. F1 laat een website de geluidsbestanden niet zelf lezen, dus een klein doorgeefluik op Netlify (map `netlify-radio`, https://f1-radio-w1s9.netlify.app) haalt alleen de boardradiobestanden van F1 op en geeft ze door. Draait F1 Koppeling 1.3 op je computer, dan gaat het via die. Het spraakmodel laadt eenmalig: ca. 80 MB, of ca. 290 MB op een computer met videokaart (dan sneller).

Data: OpenF1, Jolpica, FIA Formula 2 live timing, RainViewer, Esri, Open-Meteo. Circuitlijnen: bacinger/f1-circuits (MIT).

Ideeën voor het inhaalfilter, de titelstrijd, het racetempo per band en de pitstopvergelijking komen uit [RowanFlynnPilot/f1-dashboard](https://github.com/RowanFlynnPilot/f1-dashboard) (MIT-licentie, © 2026 RowanFlynnPilot). De code is zelf geschreven voor dit dashboard; er is geen code uit dat project overgenomen.
