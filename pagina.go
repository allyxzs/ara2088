package main

// Trilingual page for ARA 2088 (EN default, PT, ES).
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2088 — Synthetic Biology Futures Atlas</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#c084fc55,transparent),radial-gradient(820px 520px at 112% 112%,#38bdf855,transparent),#070b14;color:#f1f5f9}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#c084fc,#38bdf8);color:#0b1020}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}.sub{color:#cbd5e1;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:1.2fr 1fr;gap:18px;margin-top:22px}@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);min-width:0}
.hero{border-radius:14px;background-image:linear-gradient(rgba(255,255,255,.05) 1px,transparent 1px),linear-gradient(90deg,rgba(255,255,255,.05) 1px,transparent 1px);background-size:34px 34px;overflow:hidden}.node{cursor:pointer}.node circle{fill:#c084fc;stroke:#fff;stroke-width:2}.node text{fill:#f8fafc;font:600 13px system-ui}.node.sel circle{fill:#38bdf8}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(135px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#cbd5e1;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.row{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:12px 15px;border-radius:15px;background:rgba(255,255,255,.06);margin-top:9px;cursor:pointer;border:1px solid transparent}
.row.sel{border-color:#c084fc}.bar{height:8px;border-radius:99px;background:rgba(255,255,255,.14);margin-top:8px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#c084fc,#38bdf8)}
textarea{width:100%;min-height:125px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050914;color:#f1f5f9;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#c084fc,#38bdf8);color:#0b1020;cursor:pointer;margin-top:12px}
.note{color:#aebdd2;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 2088</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card hero"><h2 data-i18n="hero"></h2>
<svg viewBox="0 0 640 430" style="width:100%;height:auto" role="img"><g stroke="#c084fc" stroke-width="4" opacity=".55" fill="none"><path d="M40 80 H240 V190 H430"/><path d="M40 330 H200 V230 H520"/><path d="M120 40 V300 H360 V390"/><path d="M560 50 V260 H300"/></g><g id="nodes"></g></svg>
<p class="note" data-i18n="heroHint"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="k1"></span><b id="k1">–</b></div>
<div class="kpi"><span data-i18n="k2"></span><b id="k2">–</b></div>
<div class="kpi"><span data-i18n="k3"></span><b id="k3">–</b></div>
<div class="kpi"><span data-i18n="k4"></span><b id="k4">–</b></div></div>
<h2 data-i18n="cards"></h2><div id="cards"></div></section></div>
<section class="card" style="margin-top:18px"><h2 data-i18n="tryIt"></h2><p class="note" data-i18n="tryHint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Synthetic Biology Futures Atlas", "subtitle": "A DNA circuit board of engineered-organism applications — benefit, containment, biosafety and governance, private and offline.", "hero": "DNA circuit board", "heroHint": "Each chip node is an application; select one to inspect its priority and flags.", "indicators": "Atlas indicators", "k1": "Applications", "k2": "Avg benefit", "k3": "Avg biosafety", "k4": "Governance flags", "cards": "Application cards", "tryIt": "Atlas your applications", "tryHint": "Paste JSON like the example ({\"applications\":[...]}) and analyze locally.", "analyze": "Analyze atlas", "ok": "Atlas updated.", "err": "Invalid JSON or applications.", "limits": "Honest limits: a local planning atlas with no protocols or instructions for creating organisms. It does not replace biosafety committees, institutional review or regulators.", "score": "priority", "detail": "benefit · biosafety · containment"}, "pt": {"title": "Atlas de Futuros da Biologia Sintética", "subtitle": "Placa de circuito de DNA de aplicações de organismos engenheirados — benefício, contenção, biossegurança e governança, privado e offline.", "hero": "Placa de circuito de DNA", "heroHint": "Cada nó-chip é uma aplicação; selecione um para ver prioridade e alertas.", "indicators": "Indicadores do atlas", "k1": "Aplicações", "k2": "Benefício médio", "k3": "Biossegurança média", "k4": "Alertas de governança", "cards": "Cartões de aplicações", "tryIt": "Mapeie suas aplicações", "tryHint": "Cole JSON como o exemplo ({\"applications\":[...]}) e analise localmente.", "analyze": "Analisar atlas", "ok": "Atlas atualizado.", "err": "JSON ou aplicações inválidos.", "limits": "Limites honestos: atlas local de planejamento, sem protocolos nem instruções para criar organismos. Não substitui comitês de biossegurança, revisão institucional nem reguladores.", "score": "prioridade", "detail": "benefício · biossegurança · contenção"}, "es": {"title": "Atlas de Futuros de la Biología Sintética", "subtitle": "Placa de circuito de ADN de aplicaciones de organismos diseñados — beneficio, contención, bioseguridad y gobernanza, privado y sin conexión.", "hero": "Placa de circuito de ADN", "heroHint": "Cada nodo-chip es una aplicación; selecciona uno para ver prioridad y alertas.", "indicators": "Indicadores del atlas", "k1": "Aplicaciones", "k2": "Beneficio medio", "k3": "Bioseguridad media", "k4": "Alertas de gobernanza", "cards": "Fichas de aplicaciones", "tryIt": "Mapea tus aplicaciones", "tryHint": "Pega JSON como el ejemplo ({\"applications\":[...]}) y analiza localmente.", "analyze": "Analizar atlas", "ok": "Atlas actualizado.", "err": "JSON o aplicaciones no válidos.", "limits": "Límites honestos: atlas local de planificación, sin protocolos ni instrucciones para crear organismos. No sustituye a comités de bioseguridad, revisión institucional ni reguladores.", "score": "prioridad", "detail": "beneficio · bioseguridad · contención"}};
let lang=localStorage.getItem("ara2088-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
const XY=[[90,300],[210,190],[330,310],[450,180],[550,300],[160,110],[500,95],[300,90]];
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 ["k1","k2","k3","k4"].forEach(k=>document.getElementById(k).textContent=data[k]);
 document.getElementById("nodes").innerHTML=data.items.map((p,i)=>{const xy=XY[i%XY.length];
  return '<g class="node'+(i===sel?" sel":"")+'" data-i="'+i+'"><line x1="'+xy[0]+'" y1="60" x2="'+xy[0]+'" y2="'+xy[1]+'" stroke="rgba(255,255,255,.25)"/><circle cx="'+xy[0]+'" cy="'+xy[1]+'" r="13"/><text x="'+(xy[0]+18)+'" y="'+(xy[1]+4)+'">'+esc(p.name)+'</text></g>';}).join("");
 document.getElementById("cards").innerHTML=data.items.map((p,i)=>'<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><div style="flex:1;min-width:180px"><strong>'+esc(p.name)+'</strong><div class="note" style="margin:3px 0">'+esc(p.meta)+' · '+t.detail+': '+esc(p.detail)+'</div><div class="bar"><i style="width:'+Math.max(0,Math.min(100,p.score))+'%"></i></div></div><b>'+p.score+' '+t.score+'</b></div>').join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara2088-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"applications": [{"name": "Nitrogen-fixing soil microbes", "sector": "agriculture", "chassis": "soil bacteria", "containment": 2, "benefit": 88, "maturity": 6, "biosafety": 81, "dual_use": 24}]},null,2);
apply();
</script></body></html>
`
