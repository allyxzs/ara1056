package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1056 — Recycling Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4a3208,transparent),radial-gradient(820px 520px at 112% 112%,#33240a,transparent),#120e08;color:#fff4e0}
.wrap{max-width:1160px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,179,64,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#f3e2c7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ffb340,#ff8a3d);color:#2a1802}
.brand{padding:8px 12px;font-weight:800;letter-spacing:.04em}
h1{font-size:clamp(32px,5.4vw,56px);margin:20px 0 4px;line-height:1.05}.sub{color:#d8b98a;max-width:760px;line-height:1.55}
.kiosk{background:rgba(255,255,255,.06);border:1px solid rgba(255,179,64,.4);border-radius:30px;padding:26px;margin-top:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45)}
.kiosk h2{margin:0 0 14px;font-size:clamp(22px,3.4vw,32px)}
.searchrow{display:flex;flex-wrap:wrap;gap:12px}
.searchrow input{flex:1 1 260px;min-width:0;border-radius:999px;border:2px solid rgba(255,179,64,.55);background:#1c150a;color:#fff4e0;padding:16px 22px;font-size:19px;outline:none}
.searchrow input:focus{border-color:#ffb340;box-shadow:0 0 0 4px rgba(255,179,64,.25)}
.btn{border:0;border-radius:999px;padding:14px 28px;font-weight:800;font-size:16px;background:linear-gradient(90deg,#ffb340,#ff8a3d);color:#2a1802;cursor:pointer}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}
.chip{border:1px solid rgba(255,179,64,.45);background:rgba(255,179,64,.1);color:#ffe1b0;border-radius:999px;padding:7px 14px;cursor:pointer;font-size:14px}
.chip:hover{background:rgba(255,179,64,.28)}
.answer{display:none;margin-top:22px;border-radius:24px;padding:22px;background:rgba(0,0,0,.32);border:1px solid rgba(255,255,255,.14);border-left:10px solid #ffb340}
.answer.show{display:block}
.dest{font-size:clamp(28px,4.6vw,46px);font-weight:900;line-height:1.1}
.dest.recycle{color:#34d399}.dest.special{color:#f87171}.dest.compost{color:#a3e635}.dest.trash{color:#cbd5e1}.dest.reuse{color:#ffb340}.dest.unknown{color:#facc15}
.itemname{color:#f3e2c7;font-size:18px;margin-top:4px}
.steps{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:14px;margin-top:16px}
.step{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:18px;padding:16px;line-height:1.55}
.step b{display:block;color:#ffb340;text-transform:uppercase;letter-spacing:.08em;font-size:12px;margin-bottom:6px}
.bins{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin-top:18px}
.bin{border-radius:22px;padding:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);cursor:pointer;text-align:left;color:inherit;font:inherit}
.bin .lid{height:12px;border-radius:6px;margin-bottom:12px}
.bin b{font-size:30px;display:block}.bin span{color:#d8b98a;font-size:13px;text-transform:uppercase;letter-spacing:.07em}
.bin.sel{outline:2px solid #ffb340}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(250px,1fr));gap:14px;margin-top:16px}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:20px;padding:18px;cursor:pointer}
.card h3{margin:0 0 6px;font-size:17px}.card p{color:#e8d3ae;line-height:1.5;font-size:14px;margin:6px 0}
.tag{display:inline-block;border-radius:999px;padding:3px 11px;font-size:12px;font-weight:800;color:#1c1206}
.tag.recycle{background:#34d399}.tag.special{background:#f87171}.tag.compost{background:#a3e635}.tag.trash{background:#cbd5e1}.tag.reuse{background:#ffb340}
section.block{margin-top:26px}section.block h2{font-size:24px}
textarea{width:100%;min-height:110px;border-radius:18px;border:1px solid rgba(255,179,64,.4);background:#1c150a;color:#fff4e0;padding:14px;font-family:monospace}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:11px 15px;border-radius:14px;background:rgba(255,255,255,.06);margin-top:9px}
.note{color:#c9a877;font-size:14px;line-height:1.6;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><span class="brand">ARA 1056</span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<div class="kiosk">
<h2 data-i18n="where"></h2>
<div class="searchrow"><input id="q" type="search" autocomplete="off"><button class="btn" id="go" data-i18n="search"></button></div>
<div class="chips" id="chips"></div>
<div class="answer" id="answer">
<div class="dest" id="dest"></div>
<div class="itemname" id="itemname"></div>
<div class="steps">
<div class="step"><b data-i18n="prep"></b><span id="prep"></span></div>
<div class="step"><b data-i18n="caution"></b><span id="caution"></span></div>
</div></div>
<p class="note" id="msg"></p>
</div>

<section class="block"><h2 data-i18n="bins"></h2><div class="bins" id="bins"></div></section>

<section class="block"><h2 data-i18n="catalog"></h2><p class="note" data-i18n="cataloghint"></p>
<div class="grid" id="catalog"></div></section>

<section class="block"><h2 data-i18n="batch"></h2><p class="note" data-i18n="batchhint"></p>
<textarea id="batch"></textarea><br><button class="btn" id="runbatch" data-i18n="checklist"></button>
<div id="batchout"></div></section>

<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Recycling Guide",subtitle:"A local kiosk that answers “where do I throw this?” — destination, preparation and cautions for everyday items, in English, Portuguese and Spanish. Private and offline.",where:"Where do I throw this?",search:"Find destination",placeholder:"Type an item: pizza box, battery, garrafa pet…",prep:"How to prepare",caution:"Watch out",bins:"The five destinations (tap to filter)",catalog:"Item catalog",cataloghint:"Tap a card to see its full guidance. Search accepts names in EN, PT and ES, with or without accents.",batch:"Check a whole list",batchhint:"One item per line — any mix of EN, PT and ES names.",checklist:"Check list",limits:"Honest limits: generic guidance only. Local rules vary a lot by city and building, and this guide does not replace your municipality, collection service or an official hazardous-waste program. When in doubt, check the local rule before discarding.",recycle:"Recycle",special:"Special drop-off",compost:"Compost",trash:"Trash",reuse:"Reuse / donate",unknown:"Unknown — check local rules",items:"items",known:"known",err:"Could not check that. Try another item name.",material:"Material"},
pt:{title:"Guia de Reciclagem",subtitle:"Um quiosque local que responde “onde descarto isto?” — destino, preparo e cuidados para itens do dia a dia, em inglês, português e espanhol. Privado e offline.",where:"Onde descarto isto?",search:"Ver destino",placeholder:"Digite um item: caixa de pizza, pilha, plastic bottle…",prep:"Como preparar",caution:"Atenção",bins:"Os cinco destinos (toque para filtrar)",catalog:"Catálogo de itens",cataloghint:"Toque num cartão para ver a orientação completa. A busca aceita nomes em EN, PT e ES, com ou sem acento.",batch:"Confira uma lista inteira",batchhint:"Um item por linha — qualquer mistura de nomes em EN, PT e ES.",checklist:"Conferir lista",limits:"Limites honestos: orientação genérica. As regras locais variam muito por cidade e condomínio, e este guia não substitui sua prefeitura, serviço de coleta ou programa oficial de resíduos perigosos. Na dúvida, confira a regra local antes de descartar.",recycle:"Reciclar",special:"Coleta especial",compost:"Compostar",trash:"Lixo comum",reuse:"Reutilizar / doar",unknown:"Desconhecido — confira a regra local",items:"itens",known:"conhecidos",err:"Não consegui conferir. Tente outro nome de item.",material:"Material"},
es:{title:"Guía de Reciclaje",subtitle:"Un quiosco local que responde «¿dónde tiro esto?» — destino, preparación y cuidados para artículos cotidianos, en inglés, portugués y español. Privado y sin conexión.",where:"¿Dónde tiro esto?",search:"Ver destino",placeholder:"Escribe un artículo: caja de pizza, pila, plastic bottle…",prep:"Cómo preparar",caution:"Atención",bins:"Los cinco destinos (toca para filtrar)",catalog:"Catálogo de artículos",cataloghint:"Toca una tarjeta para ver la guía completa. La búsqueda acepta nombres en EN, PT y ES, con o sin acentos.",batch:"Revisa una lista completa",batchhint:"Un artículo por línea, en cualquier mezcla de nombres EN, PT y ES.",checklist:"Revisar lista",limits:"Límites honestos: orientación genérica. Las normas locales varían mucho por ciudad y edificio, y esta guía no sustituye a tu municipio, servicio de recogida ni programa oficial de residuos peligrosos. Ante la duda, revisa la norma local antes de descartar.",recycle:"Reciclar",special:"Punto especial",compost:"Compostar",trash:"Basura común",reuse:"Reutilizar / donar",unknown:"Desconocido — revisa la norma local",items:"artículos",known:"conocidos",err:"No pude revisarlo. Prueba otro nombre de artículo.",material:"Material"}};
const CATS=["recycle","special","compost","trash","reuse"];
const COLORS={"recycle":"#34d399","special":"#f87171","compost":"#a3e635","trash":"#cbd5e1","reuse":"#ffb340","unknown":"#facc15"};
let lang=localStorage.getItem("ara1056-lang")||"en"; if(!I18N[lang])lang="en";
let catalog=[],counts={},filter=null,last=null;
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.getElementById("q").placeholder=I18N[lang].placeholder;
 renderBins();renderCatalog();renderChips();
 if(last)show(last);}
function renderBins(){document.getElementById("bins").innerHTML=CATS.map(c=>
 '<button class="bin'+(filter===c?" sel":"")+'" data-cat="'+c+'"><div class="lid" style="background:'+COLORS[c]+'"></div><b>'+(counts[c]||0)+'</b><span>'+esc(I18N[lang][c])+'</span></button>').join("");
 document.querySelectorAll("[data-cat]").forEach(b=>b.onclick=()=>{filter=filter===b.dataset.cat?null:b.dataset.cat;renderBins();renderCatalog();});}
function renderChips(){const pop=catalog.slice(0,8);
 document.getElementById("chips").innerHTML=pop.map(i=>'<button class="chip" data-name="'+esc(i.name)+'">'+esc(i.name)+'</button>').join("");
 document.querySelectorAll(".chip").forEach(b=>b.onclick=()=>{document.getElementById("q").value=b.dataset.name;lookup(b.dataset.name);});}
function renderCatalog(){const list=catalog.filter(i=>!filter||i.category===filter);
 document.getElementById("catalog").innerHTML=list.map(i=>
 '<article class="card" data-name="'+esc(i.name)+'"><span class="tag '+i.category+'">'+esc(I18N[lang][i.category])+'</span><h3>'+esc(i.name)+'</h3><p>'+esc(i.prep)+'</p></article>').join("");
 document.querySelectorAll(".card").forEach(c=>c.onclick=()=>{document.getElementById("q").value=c.dataset.name;lookup(c.dataset.name);window.scrollTo({top:0,behavior:"smooth"});});}
function show(r){last=r;const t=I18N[lang];
 const a=document.getElementById("answer");a.classList.add("show");a.style.borderLeftColor=COLORS[r.category];
 const d=document.getElementById("dest");d.textContent=t[r.category];d.className="dest "+r.category;
 document.getElementById("itemname").textContent=r.name+(r.material?" · "+t.material+": "+r.material:"");
 document.getElementById("prep").textContent=r.prep;
 document.getElementById("caution").textContent=r.caution;}
async function lookup(q){if(!q.trim())return;
 try{const r=await fetch("/api/check",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({items:[q],lang:lang})});
  if(!r.ok)throw 0;const d=await r.json();show(d.results[0]);document.getElementById("msg").textContent="";}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}}
async function loadCatalog(){const r=await fetch("/api/catalog?lang="+lang);const d=await r.json();
 catalog=d.items;counts=d.counts;apply();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1056-lang",lang);loadCatalog();});
document.getElementById("go").onclick=()=>lookup(document.getElementById("q").value);
document.getElementById("q").addEventListener("keydown",e=>{if(e.key==="Enter")lookup(e.target.value);});
document.getElementById("runbatch").onclick=async()=>{
 const items=document.getElementById("batch").value.split("\n").map(s=>s.trim()).filter(Boolean);
 try{const r=await fetch("/api/check",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({items:items,lang:lang})});
  if(!r.ok)throw 0;const d=await r.json();const t=I18N[lang];
  document.getElementById("batchout").innerHTML='<p class="note">'+d.total+" "+t.items+" · "+d.known+" "+t.known+"</p>"+
   d.results.map(x=>'<div class="row"><strong>'+esc(x.query)+'</strong><span class="tag '+(x.category==="unknown"?"trash":x.category)+'">'+esc(t[x.category])+'</span></div>').join("");}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("batch").value="plastic bottle\ncaixa de pizza\npilha\nbanana peel\ncamiseta\nmystery gadget xyz";
loadCatalog();
</script></body></html>`
