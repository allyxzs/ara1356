package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Craft Guide</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(1000px 600px at 85% -10%,#57400f,transparent),linear-gradient(160deg,#211809,#130e06 60%,#1c1408);color:#f7f2ea;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:28px 20px 48px}

.top{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.badge{background:linear-gradient(135deg,#e8a33d,#f5d76e);color:#1c1008;font-weight:800;border-radius:999px;padding:8px 16px;letter-spacing:.06em}
h1{font-size:clamp(28px,5vw,52px);margin:0;line-height:1.05}
.sub{color:#e8dccb;opacity:.85;max-width:720px;font-size:17px;line-height:1.5}
.langs{display:flex;gap:8px;flex-wrap:wrap}
.langs button,.pill{border:1px solid rgba(255,255,255,.35);background:rgba(255,255,255,.08);color:#fff;border-radius:999px;padding:9px 18px;font-weight:700;cursor:pointer;backdrop-filter:blur(8px)}
.langs button.on{background:#e8a33d;color:#1c1008;border-color:#e8a33d}
.hero{margin:26px 0;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:28px;padding:26px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);position:relative;overflow:hidden}
.hero h2{margin:0 0 18px;font-size:20px;letter-spacing:.04em;text-transform:uppercase;color:#e8a33d}
.metrics{display:flex;flex-wrap:wrap;gap:16px}
.metric{flex:1 1 180px;background:rgba(0,0,0,.28);border:1px solid rgba(255,255,255,.14);border-radius:20px;padding:18px}
.metric b{display:block;font-size:clamp(34px,6vw,56px);line-height:1;color:#fff}
.metric span{color:#e8dccb;opacity:.85;font-size:14px}
.panel{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.15);border-radius:24px;padding:22px;backdrop-filter:blur(12px)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.25);background:rgba(0,0,0,.35);color:#fff;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.actions{display:flex;flex-wrap:wrap;gap:12px;margin:14px 0}
.actions button{border:0;border-radius:999px;padding:12px 26px;font-weight:800;cursor:pointer;font-size:15px}
#btnDemo{background:linear-gradient(135deg,#e8a33d,#f5d76e);color:#1c1008}
#btnRun{background:rgba(255,255,255,.12);color:#fff;border:1px solid rgba(255,255,255,.35)}
h2.results{margin:30px 0 6px}
.note{color:#e8dccb;opacity:.8;line-height:1.5}
.items{margin-top:16px}
.card{background:linear-gradient(160deg,rgba(255,255,255,.11),rgba(255,255,255,.04));border:1px solid rgba(255,255,255,.17);border-radius:20px;padding:18px;backdrop-filter:blur(10px)}
.card h3{margin:0 0 6px;font-size:19px;overflow-wrap:anywhere}
.card .meta{color:#e8dccb;opacity:.85;font-size:14px;overflow-wrap:anywhere}
.card .val{font-size:40px;font-weight:800;color:#e8a33d;margin:10px 0 2px}
.card .vlab{font-size:13px;text-transform:uppercase;letter-spacing:.08em;opacity:.75}
.card .cnote{margin-top:10px;color:#fff;opacity:.92}
footer{margin-top:36px;opacity:.7;font-size:14px;line-height:1.6}
.trail{position:relative;margin-left:14px;padding-left:34px;border-left:3px dashed rgba(232,163,61,.55);display:flex;flex-direction:column;gap:18px;max-width:820px}
.trail .card{position:relative}
.trail .card::before{content:'';position:absolute;left:-47px;top:26px;width:20px;height:20px;border-radius:50%;background:#e8a33d;border:4px solid #211809;box-shadow:0 0 0 3px rgba(232,163,61,.5)}
@media(max-width:640px){.wrap{padding:18px 14px 36px}.hero,.panel{padding:18px}}
</style>
</head>
<body>

<div class="wrap">
<header class="top">
<div class="brand"><span class="badge">ARA 1356</span><h1 data-i18n="title"></h1></div>
<nav class="langs" aria-label="Language">
<button type="button" data-lang="en">EN</button>
<button type="button" data-lang="pt">PT</button>
<button type="button" data-lang="es">ES</button>
</nav>
</header>
<p class="sub" data-i18n="subtitle"></p>
<section class="hero">
<h2 data-i18n="hero"></h2>
<div class="path"><i></i><i></i><i></i><i></i><i></i></div><style>.path{display:flex;justify-content:space-between;align-items:center;margin:6px 4px 20px;position:relative}.path::before{content:"";position:absolute;left:0;right:0;top:50%;border-top:3px dashed rgba(232,163,61,.6)}.path i{width:22px;height:22px;border-radius:50%;background:#e8a33d;border:4px solid #211809;position:relative;z-index:1}.path i:nth-child(even){background:#f5d76e;transform:translateY(10px)}</style>
<div class="metrics">
<div class="metric"><b id="m1">–</b><span data-i18n="metric1"></span></div>
<div class="metric"><b id="m2">–</b><span data-i18n="metric2"></span></div>
<div class="metric"><b id="m3">–</b><span data-i18n="metric3"></span></div>
</div>
</section>
<section class="panel">
<label for="input" data-i18n="input"></label>
<textarea id="input" spellcheck="false"></textarea>
<div class="actions">
<button type="button" id="btnDemo" data-i18n="demo"></button>
<button type="button" id="btnRun" data-i18n="run"></button>
</div>
<p class="note" data-i18n="note"></p>
</section>
<h2 class="results" data-i18n="results"></h2>
<p class="note" id="status" data-i18n="empty"></p>
<div class="items trail" id="items"></div>
<footer data-i18n="footer"></footer>
</div>
<script>
var I18N={en:{"title":"Craft Guide","subtitle":"Tells craft stories as a route — ordering workshop stops by nearest neighbour, adding travel and visit time, and marking the chapters where the story runs deepest.","demo":"Load demo trail","run":"Plan route","input":"Route JSON (start, speed_kmh, stops with x_km, y_km, visit_min, story)","results":"Workshop trail","empty":"Load the demo or paste stops to plan a route.","metric1":"stops on the trail","metric2":"route length (km)","metric3":"total time (hours)","value":"km from start","note":"Straight-line distances between the coordinates you provide, nearest-neighbour order. Everything runs locally; nothing leaves this machine.","footer":"ARA 1356 · Local and private · 127.0.0.1:13560 · A planning aid — check real roads, opening hours and access before travelling.","loading":"Tracing the trail…","error":"Could not plan that route","hero":"Trail of workshops","note_a":"Story chapter — linger here, the tale is rich.","note_b":"A warm stop with a good story to tell.","note_c":"A brief stop; ask who taught the craft."},pt:{"title":"Guia de Artesanato","subtitle":"Conta histórias de artesanato como um roteiro — ordenando paradas de oficinas pelo vizinho mais próximo, somando deslocamento e visita, e marcando os capítulos onde a história é mais profunda.","demo":"Carregar trilha de demonstração","run":"Planejar roteiro","input":"JSON do roteiro (start, speed_kmh, stops com x_km, y_km, visit_min, story)","results":"Trilha de oficinas","empty":"Carregue a demonstração ou cole paradas para planejar um roteiro.","metric1":"paradas na trilha","metric2":"extensão do roteiro (km)","metric3":"tempo total (horas)","value":"km desde o início","note":"Distâncias em linha reta entre as coordenadas que você fornece, ordem pelo vizinho mais próximo. Tudo roda localmente; nada sai desta máquina.","footer":"ARA 1356 · Local e privado · 127.0.0.1:13560 · Apoio ao planejamento — confira estradas reais, horários e acesso antes de viajar.","loading":"Traçando a trilha…","error":"Não foi possível planejar esse roteiro","hero":"Trilha de oficinas","note_a":"Capítulo de história — demore aqui, o conto é rico.","note_b":"Parada acolhedora, com boa história para contar.","note_c":"Parada breve; pergunte quem ensinou o ofício."},es:{"title":"Guía de Artesanía","subtitle":"Cuenta historias de artesanía como una ruta — ordenando paradas de talleres por vecino más cercano, sumando traslado y visita, y marcando los capítulos donde la historia es más profunda.","demo":"Cargar sendero de demostración","run":"Planificar ruta","input":"JSON de la ruta (start, speed_kmh, stops con x_km, y_km, visit_min, story)","results":"Sendero de talleres","empty":"Carga la demostración o pega paradas para planificar una ruta.","metric1":"paradas en el sendero","metric2":"longitud de la ruta (km)","metric3":"tiempo total (horas)","value":"km desde el inicio","note":"Distancias en línea recta entre las coordenadas que proporcionas, orden por vecino más cercano. Todo corre localmente; nada sale de esta máquina.","footer":"ARA 1356 · Local y privado · 127.0.0.1:13560 · Apoyo a la planificación — verifica carreteras reales, horarios y acceso antes de viajar.","loading":"Trazando el sendero…","error":"No se pudo planificar esa ruta","hero":"Sendero de talleres","note_a":"Capítulo de historia — quédate aquí, el relato es rico.","note_b":"Parada cálida, con una buena historia que contar.","note_c":"Parada breve; pregunta quién enseñó el oficio."}};
var LANG='en';
function t(k){return I18N[LANG][k]||k;}
function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');}
function applyLang(lang){
  LANG=I18N[lang]?lang:'en';
  document.documentElement.lang=LANG==='pt'?'pt-BR':LANG;
  document.title=t('title');
  var nodes=document.querySelectorAll('[data-i18n]');
  for(var i=0;i<nodes.length;i++){nodes[i].textContent=t(nodes[i].getAttribute('data-i18n'));}
  var btns=document.querySelectorAll('[data-lang]');
  for(var j=0;j<btns.length;j++){btns[j].className=btns[j].getAttribute('data-lang')===LANG?'on':'';}
  try{localStorage.setItem('ara1356-lang',LANG);}catch(e){}
  if(window.__last)render(window.__last);
}
function render(data){
  window.__last=data;
  document.getElementById('m1').textContent=data.metrics[0];
  document.getElementById('m2').textContent=data.metrics[1];
  document.getElementById('m3').textContent=data.metrics[2];
  document.getElementById('status').textContent='';
  var html='';
  for(var i=0;i<data.items.length;i++){
    var it=data.items[i];
    html+='<article class="card"><h3>'+esc(it.title)+'</h3><div class="meta">'+esc(it.meta)+'</div>'
      +'<div class="val">'+esc(it.value)+'</div><div class="vlab">'+esc(t('value'))+'</div>'
      +'<p class="cnote">'+esc(t(it.note))+'</p></article>';
  }
  document.getElementById('items').innerHTML=html;
}
function loadDemo(){
  document.getElementById('status').textContent=t('loading');
  fetch('/api/demo').then(function(r){return r.json();}).then(function(d){
    render(d);
    document.getElementById('input').value=JSON.stringify(d.input,null,2);
  }).catch(function(){document.getElementById('status').textContent=t('error');});
}
function run(){
  var payload;
  try{payload=JSON.parse(document.getElementById('input').value);}
  catch(e){document.getElementById('status').textContent=t('error');return;}
  document.getElementById('status').textContent=t('loading');
  fetch('/api/route',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)})
    .then(function(r){return r.json();}).then(function(d){
      if(d.error){document.getElementById('status').textContent=t('error')+': '+d.error;return;}
      render(d);
    }).catch(function(){document.getElementById('status').textContent=t('error');});
}
var btns=document.querySelectorAll('[data-lang]');
for(var i=0;i<btns.length;i++){(function(b){b.addEventListener('click',function(){applyLang(b.getAttribute('data-lang'));});})(btns[i]);}
document.getElementById('btnDemo').addEventListener('click',loadDemo);
document.getElementById('btnRun').addEventListener('click',run);
var saved=null;
try{saved=localStorage.getItem('ara1356-lang');}catch(e){}
applyLang(saved||'en');
loadDemo();
</script>
</body>
</html>
`
