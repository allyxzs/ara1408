package main

// paginaHTML is the trilingual (EN/PT/ES) dark-premium interface.
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Dark Sky Finder · ARA 1408</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:#070a14;color:#e8ecf8;min-height:100vh}
.wrap{max-width:1080px;margin:0 auto;padding:20px 16px 40px}
header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(135deg,#818cf8,#1e293b);display:grid;place-items:center;font-weight:800;color:#0b0f1c;font-size:15px}
h1{margin:0;font-size:clamp(22px,4vw,34px)} .sub{color:#9aa7c7;margin:2px 0 0;max-width:620px}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);padding:5px;border-radius:999px;border:1px solid rgba(255,255,255,.12)}
.langs button{border:0;background:transparent;color:#cbd5f5;padding:7px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#818cf8;color:#0b0f1c}
.hero{margin:20px 0;border-radius:24px;padding:22px;background:linear-gradient(160deg,rgba(255,255,255,.09),rgba(255,255,255,.02));border:1px solid rgba(255,255,255,.13);backdrop-filter:blur(10px);overflow:hidden}
.hero .tag{color:#818cf8;font-weight:800;letter-spacing:.14em;text-transform:uppercase;font-size:12px}
.hero svg{width:100%;height:auto;display:block;margin-top:10px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:16px}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.11);border-radius:20px;padding:18px;backdrop-filter:blur(8px)}
.card h2{margin:0 0 14px;font-size:17px}
.field{display:flex;flex-direction:column;gap:6px;margin-bottom:12px;color:#aebadd;font-size:13px;font-weight:600}
input{background:#0d1326;border:1px solid rgba(255,255,255,.16);color:#fff;border-radius:12px;padding:11px 12px;font-size:15px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:6px}
.btn{border:0;border-radius:999px;padding:12px 20px;font-weight:800;cursor:pointer;background:#818cf8;color:#0b0f1c}
.btn.ghost{background:transparent;color:#818cf8;border:1px solid #818cf8}
.big{font-size:52px;font-weight:900;color:#818cf8;line-height:1}
pre{white-space:pre-wrap;word-break:break-word;background:#0a0f20;border-radius:14px;padding:14px;font-size:12.5px;max-height:420px;overflow:auto}
footer{color:#7c89ab;font-size:13px;margin-top:22px;display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}
.pill{display:inline-block;padding:4px 11px;border-radius:999px;border:1px solid #818cf8;color:#818cf8;font-size:12px;font-weight:700}
</style></head><body><div class="wrap">
<header><div class="brand"><div class="logo">1408</div><div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div></div>
<nav class="langs" aria-label="language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><span class="tag" data-i18n="hero"></span><svg viewBox="0 0 900 240" role="img" aria-label="light dome horizon"><path d="M60 210 A390 190 0 0 1 840 210" fill="none" stroke="#818cf8" stroke-width="3" opacity=".45"/><path d="M150 210 A300 145 0 0 1 750 210" fill="none" stroke="#818cf8" stroke-width="3" opacity=".7"/><path d="M250 210 A200 95 0 0 1 650 210" fill="rgba(129,140,248,.18)" stroke="#818cf8" stroke-width="3"/><line x1="30" y1="210" x2="870" y2="210" stroke="#818cf8" stroke-width="4"/><circle cx="450" cy="70" r="9" fill="#e0e7ff"/><circle cx="300" cy="105" r="5" fill="#c7d2fe"/><circle cx="610" cy="95" r="5" fill="#c7d2fe"/><circle cx="180" cy="150" r="4" fill="#a5b4fc"/><circle cx="725" cy="145" r="4" fill="#a5b4fc"/></svg></section>
<div class="grid">
<section class="card"><h2 data-i18n="inputs"></h2>
<label class="field"><span data-i18n="f_site"></span><input id="site" type="text" value="Serra do Cipó lookout"></label>
<label class="field"><span data-i18n="f_sqm"></span><input id="sqm" type="number" step="any" value="21.4"></label>
<label class="field"><span data-i18n="f_nelm"></span><input id="nelm" type="number" step="any" value="6.4"></label>
<label class="field"><span data-i18n="f_moonIllumination"></span><input id="moonIllumination" type="number" step="any" value="18"></label>
<label class="field"><span data-i18n="f_altitudeM"></span><input id="altitudeM" type="number" step="any" value="1250"></label>

<div class="actions"><button class="btn" id="run" data-i18n="run"></button>
<button class="btn ghost" id="demo" data-i18n="demo"></button></div></section>
<section class="card"><h2 data-i18n="result"></h2>
<div class="big" id="score">–</div><p><span class="pill" data-i18n="score"></span>
<span class="pill" id="health" data-i18n="health"></span></p>
<pre id="out"></pre></section></div>
<footer><span data-i18n="footer"></span><span>127.0.0.1:14080 · ARA 1408</span></footer>
</div><script>
const I18N = {"en": {"title": "Dark Sky Finder", "subtitle": "Estimate the Bortle class of a site and build your dark-sky trip checklist.", "hero": "Light-dome horizon", "run": "Estimate Bortle class", "demo": "Run demo", "result": "Result", "inputs": "Your site", "footer": "Local-first · no data leaves this machine", "health": "local server", "score": "dark-sky score / 100", "waiting": "Fill in your site and run the estimate, or load the demo.", "lang": "Language", "f_site": "Site name", "f_sqm": "Sky brightness SQM (mag/arcsec², 0 = unknown)", "f_nelm": "Naked-eye limiting magnitude (0 = unknown)", "f_moonIllumination": "Moon illumination %", "f_altitudeM": "Altitude (m)"}, "pt": {"title": "Dark Sky Finder", "subtitle": "Estime a classe de Bortle de um local e monte seu checklist de viagem para céu escuro.", "hero": "Horizonte da redoma de luz", "run": "Estimar classe de Bortle", "demo": "Rodar demonstração", "result": "Resultado", "inputs": "Seu local", "footer": "Local e privado · nenhum dado sai desta máquina", "health": "servidor local", "score": "nota de céu escuro / 100", "waiting": "Preencha seu local e rode a estimativa, ou carregue a demonstração.", "lang": "Idioma", "f_site": "Nome do local", "f_sqm": "Brilho do céu SQM (mag/arcsec², 0 = desconhecido)", "f_nelm": "Magnitude limite a olho nu (0 = desconhecida)", "f_moonIllumination": "Iluminação da Lua %", "f_altitudeM": "Altitude (m)"}, "es": {"title": "Dark Sky Finder", "subtitle": "Estima la clase de Bortle de un lugar y arma tu lista de viaje de cielo oscuro.", "hero": "Horizonte de la cúpula de luz", "run": "Estimar clase de Bortle", "demo": "Ejecutar demo", "result": "Resultado", "inputs": "Tu lugar", "footer": "Local y privado · ningún dato sale de esta máquina", "health": "servidor local", "score": "nota de cielo oscuro / 100", "waiting": "Completa tu lugar y ejecuta la estimación, o carga la demo.", "lang": "Idioma", "f_site": "Nombre del lugar", "f_sqm": "Brillo del cielo SQM (mag/arcsec², 0 = desconocido)", "f_nelm": "Magnitud límite a simple vista (0 = desconocida)", "f_moonIllumination": "Iluminación de la Luna %", "f_altitudeM": "Altitud (m)"}};
const FIELDS = ["site", "sqm", "nelm", "moonIllumination", "altitudeM"];
const NUMERIC = ["sqm", "nelm", "moonIllumination", "altitudeM"];
let lang = localStorage.getItem("ara1408-lang") || "en";
if (!I18N[lang]) lang = "en";
function apply(l){ lang = l; localStorage.setItem("ara1408-lang", l);
  document.documentElement.lang = l === "pt" ? "pt-BR" : l;
  document.querySelectorAll("[data-i18n]").forEach(el => { el.textContent = I18N[l][el.dataset.i18n] || el.dataset.i18n; });
  document.querySelectorAll(".langs button").forEach(b => b.classList.toggle("on", b.dataset.lang === l));
  if (!document.getElementById("out").textContent) document.getElementById("out").textContent = I18N[l].waiting;
}
document.querySelectorAll(".langs button").forEach(b => b.addEventListener("click", () => apply(b.dataset.lang)));
function show(data){ document.getElementById("out").textContent = JSON.stringify(data, null, 2);
  const s = data.score ?? data.visibleCount ?? data.passesPerDay ?? data.nextScore;
  document.getElementById("score").textContent = (s === undefined || s === null) ? "–" : String(Math.round(s * 10) / 10); }
async function post(path, body){ const r = await fetch(path, {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body||{})}); show(await r.json()); }
document.getElementById("run").addEventListener("click", () => { const body = {};
  FIELDS.forEach(id => { const v = document.getElementById(id).value; body[id] = NUMERIC.includes(id) ? Number(v) : v; });
  post("/api/estimate", body); });
document.getElementById("demo").addEventListener("click", async () => { const r = await fetch("/api/demo"); show(await r.json()); });
fetch("/api/health").then(r => r.json()).then(h => { document.getElementById("health").textContent = "● " + h.agente + " :" + h.porta; }).catch(()=>{});
apply(lang);
</script></body></html>
`
