# ARA 1408 · Dark Sky Finder

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**¿Qué tan oscuro es tu cielo, en serio?**

## Qué hace

Dark Sky Finder estima la clase de cielo oscuro de Bortle de un lugar de observación desde el brillo del cielo (SQM) o la magnitud límite a simple vista, explica qué esperar ver y arma una lista práctica del viaje — Luna, altitud y cúpula de luz incluidas.

- Estimación Bortle 1–9 por SQM o magnitud límite, con la escala explicada
- Nota de cielo oscuro, expectativa de la Vía Láctea y lista del viaje
- Interfaz trilingüe EN/PT/ES, CLI y API JSON local

## Demostración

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

## Cómo ejecutarlo

```sh
./bin/ara1408 demo
./bin/ara1408 estimate ejemplo/site.json
./bin/ara1408 serve   # http://127.0.0.1:14080
make check
```

The web interface is complete in English (default), Portuguese and Spanish — use the EN/PT/ES selector; your preference is saved locally. CLI accepts `--lang en|pt|es`.

## API local

`GET /api/health` · `GET /api/demo` · `POST /api/estimate` (JSON entra, JSON sale).

## Pruebas

`make check` ejecuta la suite completa (núcleo, diccionarios trilingües de la interfaz con claves idénticas, enlaces de los README), regenera `assets/grafico.svg` y lo compara byte a byte, y luego ejecuta la demo y el comando principal con el ejemplo incluido.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:14080`, sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar). Tus datos nunca salen de tu máquina.

## Límites honestos

La escala de Bortle es visual y subjetiva; esta estimación convierte tus lecturas con umbrales aproximados publicados y no reemplaza estar allí. Luna, bruma, humedad y cúpulas de luz cercanas pueden cambiar la clase efectiva uno o más niveles en una noche. Revisa normas locales, clima y seguridad antes de un viaje nocturno.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
