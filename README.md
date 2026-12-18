# ARA 1408 · Dark Sky Finder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**How dark is your sky, really?**

## What it does

Dark Sky Finder estimates the Bortle dark-sky class of an observing site from sky-brightness (SQM) or naked-eye limiting magnitude readings, explains what you should expect to see, and builds a practical checklist for the trip — moon phase, altitude and light-dome awareness included.

- Bortle 1–9 estimate from SQM or NELM, with the scale explained
- Dark-sky score, Milky Way expectation and trip checklist
- Trilingual EN/PT/ES interface, CLI and local JSON API

## Demo

`./bin/ara1408 demo` — deterministic, offline, fixed reference data:

```json
{
  "site": "Serra do Cipó lookout",
  "bortle": 4,
  "bortleLabel": "Rural/suburban transition",
  "basis": "SQM 21.40 mag/arcsec^2 (NELM 6.4 suggests class 4)",
  "score": 59.3,
  "milkyWay": "Milky Way clearly visible with structure, especially overhead",
  "expectedNelm": 6.3,
  "effectiveBortleTonight": 4,
  "checklist": [
    "Arrive before astronomical dusk and let your eyes adapt 30 minutes",
    "Red torch only; dim phone screens and car lights",
    "Check cloud cover, humidity and wind for the exact hours",
    "Plan Milky Way core timing and a wide-field photo",
    "Bring binoculars: dark skies reward sweeping the galactic plane",
    "Moon is kind tonight: deep-sky targets are on",
    "Altitude helps transparency but nights get cold: layers, hat, warm drink",
    "Tell someone where you are; check local access rules and leave no trace"
  ],
  "notes": [
    "Bortle 4 = Rural/suburban transition",
    "Bortle is a subjective visual scale; thresholds here are published approximations"
  ]
}
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```sh
./bin/ara1408 demo
./bin/ara1408 estimate exemplo/site.json
./bin/ara1408 serve   # http://127.0.0.1:14080
make check
```

The web interface is complete in English (default), Portuguese and Spanish — use the EN/PT/ES selector; your preference is saved locally. CLI accepts `--lang en|pt|es`.

## Local API

`GET /api/health` · `GET /api/demo` · `POST /api/estimate` (JSON in, JSON out).

## Tests

`make check` runs the full test suite (core logic, trilingual UI dictionaries with identical keys, README links), regenerates `assets/grafico.svg` and diffs it byte-for-byte, then runs the demo and the main command on the bundled example.

## Privacy

Local-first and private: the server binds only to `127.0.0.1:14080`, no external network, no CDN, no telemetry, zero dependencies (standard library only). Your inputs never leave your machine.

## Honest limits

The Bortle scale is a subjective visual scale; this estimate converts your readings with published approximate thresholds and cannot replace being there. Moonlight, haze, humidity and nearby light domes can shift the effective class by one or more levels on a given night. Always check local rules, weather and safety before a night trip.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
