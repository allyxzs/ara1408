# ARA 1408 · Dark Sky Finder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**Quão escuro é o seu céu, de verdade?**

## O que faz

O Dark Sky Finder estima a classe de céu escuro de Bortle de um local de observação a partir do brilho do céu (SQM) ou da magnitude limite a olho nu, explica o que esperar ver e monta um checklist prático da viagem — incluindo Lua, altitude e redoma de luz.

- Estimativa Bortle 1–9 por SQM ou magnitude limite, com a escala explicada
- Nota de céu escuro, expectativa da Via Láctea e checklist da viagem
- Interface trilíngue EN/PT/ES, CLI e API JSON local

## Demonstração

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

## Como rodar

```sh
./bin/ara1408 demo
./bin/ara1408 estimate exemplo/site.json
./bin/ara1408 serve   # http://127.0.0.1:14080
make check
```

The web interface is complete in English (default), Portuguese and Spanish — use the EN/PT/ES selector; your preference is saved locally. CLI accepts `--lang en|pt|es`.

## API local

`GET /api/health` · `GET /api/demo` · `POST /api/estimate` (JSON entra, JSON sai).

## Testes

`make check` roda a suíte completa (núcleo, dicionários trilíngues da interface com chaves idênticas, links dos READMEs), regenera `assets/grafico.svg` e compara byte a byte, depois roda a demo e o comando principal no exemplo incluído.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:14080`, sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão). Suas entradas nunca saem da sua máquina.

## Limites honestos

A escala de Bortle é visual e subjetiva; esta estimativa converte suas leituras com limiares aproximados publicados e não substitui estar no local. Lua, névoa, umidade e redomas de luz próximas podem mudar a classe efetiva em um nível ou mais numa noite. Confira regras locais, previsão e segurança antes de uma viagem noturna.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
