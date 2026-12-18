package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1932 — Preserves and Jam Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#4ade8038,transparent),radial-gradient(820px 520px at 112% 112%,#facc152e,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#4ade80,#facc15);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:780px;line-height:1.55}
.layout{display:grid;gap:18px;margin-top:20px;grid-template-columns:1.2fr .8fr}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:22px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.hero{background:linear-gradient(150deg,#4ade8024,rgba(255,255,255,.04) 55%)}
.hero svg{width:100%;height:auto;display:block}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
label{display:flex;flex-direction:column;gap:6px;color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.06em;min-width:0}
input,select{border-radius:14px;border:1px solid rgba(255,255,255,.22);background:#050a12;color:#eef4fb;padding:12px;font-size:16px;min-width:0;width:100%}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#4ade80,#facc15);color:#0a0e16;cursor:pointer;margin-top:16px;font-size:16px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #4ade80}
.row.warn{border-left-color:#f87171}.row b{overflow-wrap:anywhere}.row span{color:#a9bccd}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
@media(max-width:760px){.layout{grid-template-columns:1fr!important}.wrap{padding:14px}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1932</strong><span style="padding:8px 4px;color:#a9bccd" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="layout">
<section class="card hero"><h2 data-i18n="hero"></h2><div id="hero"></div></section>
<section class="card"><h2 data-i18n="plan"></h2><form id="form"><label><span data-i18n="f_fruit"></span><select id="in-fruit"><option value="strawberry" selected>strawberry</option><option value="apple">apple</option><option value="orange">orange</option><option value="plum">plum</option><option value="fig">fig</option><option value="pineapple">pineapple</option></select></label><label><span data-i18n="f_fruit_g"></span><input id="in-fruit_g" type="number" step="100" value="1000"></label><label><span data-i18n="f_sugar_ratio"></span><input id="in-sugar_ratio" type="number" step="0.05" value="0.65"></label><label><span data-i18n="f_pectin"></span><select id="in-pectin"><option value="none">none</option><option value="regular" selected>regular</option><option value="low-sugar">low-sugar</option></select></label><label><span data-i18n="f_jar_ml"></span><input id="in-jar_ml" type="number" step="50" value="250"></label></form>
<button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
</div>
<div class="kpis"><div class="kpi"><span data-i18n="k_sugar_g"></span><b id="k-sugar_g">–</b></div><div class="kpi"><span data-i18n="k_yield_g"></span><b id="k-yield_g">–</b></div><div class="kpi"><span data-i18n="k_jars"></span><b id="k-jars">–</b></div><div class="kpi"><span data-i18n="k_set_temp_c"></span><b id="k-set_temp_c">–</b></div></div>
<section class="card" style="margin-top:18px"><h2 data-i18n="results"></h2><div id="rows"></div>
<h2 data-i18n="warnings" style="margin-top:22px"></h2><div id="warns"></div></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en": {"title": "Preserves and Jam Planner", "subtitle": "Fruit, sugar and pectin ratios with jar math — a pantry shelf on your machine only.", "hero": "Jam jar shelf", "plan": "Plan the batch", "results": "Notebook rows", "run": "Plan preserves", "ok": "Plan updated locally.", "err": "Check the values and try again.", "limits": "Food-safety note: ratios here are planning estimates and do not replace tested recipes or official canning guidance (e.g. USDA / local extension). Use tested recipes, correct headspace and processing times for shelf-stable jars; when in doubt, refrigerate or freeze.", "warnings": "Honest warnings", "local": "127.0.0.1 · offline · EN / PT / ES", "f_fruit": "Fruit", "f_fruit_g": "Fruit (g)", "f_sugar_ratio": "Sugar ratio", "f_pectin": "Pectin", "f_jar_ml": "Jar (ml)", "k_sugar_g": "Sugar", "k_yield_g": "Yield", "k_jars": "Jars", "k_set_temp_c": "Set point"}, "pt": {"title": "Planejador de Geleias e Conservas", "subtitle": "Proporções de fruta, açúcar e pectina com conta de potes — uma prateleira de despensa só na sua máquina.", "hero": "Prateleira de potes", "plan": "Planeje o lote", "results": "Linhas do caderno", "run": "Planejar geleia", "ok": "Plano atualizado localmente.", "err": "Confira os valores e tente de novo.", "limits": "Nota de segurança alimentar: as proporções aqui são estimativas de planejamento e não substituem receitas testadas nem orientação oficial de conservas (ex.: USDA / extensão local). Use receitas testadas, espaço de cabeça e tempos de processamento corretos para potes de prateleira; na dúvida, refrigere ou congele.", "warnings": "Avisos honestos", "local": "127.0.0.1 · offline · EN / PT / ES", "f_fruit": "Fruta", "f_fruit_g": "Fruta (g)", "f_sugar_ratio": "Proporção de açúcar", "f_pectin": "Pectina", "f_jar_ml": "Pote (ml)", "k_sugar_g": "Açúcar", "k_yield_g": "Rendimento", "k_jars": "Potes", "k_set_temp_c": "Ponto de gel"}, "es": {"title": "Planificador de Mermeladas y Conservas", "subtitle": "Proporciones de fruta, azúcar y pectina con cálculo de frascos — una estante de despensa solo en tu máquina.", "hero": "Estante de frascos", "plan": "Planifica el lote", "results": "Filas del cuaderno", "run": "Planificar mermelada", "ok": "Plan actualizado localmente.", "err": "Revisa los valores e inténtalo otra vez.", "limits": "Nota de seguridad alimentaria: las proporciones aquí son estimaciones de planificación y no sustituyen recetas probadas ni la guía oficial de conservas (p. ej. USDA / extensión local). Usa recetas probadas, espacio de cabeza y tiempos de proceso correctos para frascos de estante; ante la duda, refrigera o congela.", "warnings": "Avisos honestos", "local": "127.0.0.1 · offline · EN / PT / ES", "f_fruit": "Fruta", "f_fruit_g": "Fruta (g)", "f_sugar_ratio": "Proporción de azúcar", "f_pectin": "Pectina", "f_jar_ml": "Frasco (ml)", "k_sugar_g": "Azúcar", "k_yield_g": "Rendimiento", "k_jars": "Frascos", "k_set_temp_c": "Punto de gel"}};
let lang=localStorage.getItem("ara1932-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function el(id){return document.getElementById(id);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data;
 [["sugar_g", "g"], ["yield_g", "g"], ["jars", ""], ["set_temp_c", "\u00b0C"]].forEach(function(kv){el("k-"+kv[0]).textContent=(d[kv[0]]===undefined?"–":d[kv[0]])+(kv[1]?" "+kv[1]:"");});
 el("rows").innerHTML=(d.rows||[]).map(function(r){return '<div class="row"><b>'+r.label+'</b><span>'+r.value+'</span><span>'+(r.note||"")+'</span></div>';}).join("");
 el("warns").innerHTML=(d.warnings||[]).map(function(w){return '<div class="row warn"><b>'+w+'</b></div>';}).join("");
 el("hero").innerHTML=heroSVG(d);}
function heroSVG(d){const cols=["#dc2626","#f97316","#a855f7","#4ade80","#facc15","#38bdf8","#f472b6","#fb923c"];
 const count=Math.max(1,Math.min(8,d.jars||4));
 let s='<svg viewBox="0 0 520 340" role="img">';
 [150,292].forEach(function(y,shelf){s+='<rect x="30" y="'+y+'" width="460" height="12" rx="4" fill="#92400e"/>';
  for(let i=0;i<4;i++){const x=52+i*116;const c=cols[(i+shelf*3)%8];
   s+='<rect x="'+x+'" y="'+(y-96)+'" width="84" height="96" rx="13" fill="'+c+'" opacity="0.9"/>';
   s+='<rect x="'+(x-4)+'" y="'+(y-114)+'" width="92" height="20" rx="7" fill="#facc15"/>';
   s+='<rect x="'+(x+18)+'" y="'+(y-66)+'" width="48" height="38" rx="6" fill="#0b1220"/>';
   s+='<circle cx="'+(x+42)+'" cy="'+(y-47)+'" r="10" fill="#4ade80"/>';}});
 s+='<text x="260" y="332" text-anchor="middle" fill="#c8d6e4" font-size="16" font-weight="700">'+d.fruit+' · '+count+' jars</text></svg>';
 return s;}
function val(id){const e=el("in-"+id);return e.type==="number"?parseFloat(e.value):e.value;}
function buildReq(){return {fruit:val("fruit"),fruit_g:val("fruit_g"),sugar_ratio:val("sugar_ratio"),pectin:val("pectin"),jar_ml:val("jar_ml")};}
async function load(){try{const r=await fetch("/api/demo");data=await r.json();render();}catch(e){}}
el("run").addEventListener("click",async function(){
 try{const r=await fetch("/api/jam",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(buildReq())});
  const j=await r.json(); if(!r.ok)throw new Error(j.error||"bad"); data=j; render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}});
document.querySelectorAll("[data-lang]").forEach(b=>b.addEventListener("click",function(){lang=b.dataset.lang;localStorage.setItem("ara1932-lang",lang);apply();}));
apply(); load();
</script></body></html>
`
