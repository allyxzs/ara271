package main

// Página: preto profundo, gradiente colorido, linha de pulso como herói.
const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 271 · Diversidade &amp; Pertencimento</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#fafafa;background:#050505;min-height:100vh}
.faixa{height:8px;background:linear-gradient(90deg,#f43f5e,#f59e0b,#84cc16,#06b6d4,#8b5cf6,#ec4899)}
header{display:flex;align-items:center;gap:14px;padding:22px 32px;flex-wrap:wrap}
.logo{width:52px;height:52px;border-radius:16px;display:grid;place-items:center;font-weight:900;color:#050505;
background:linear-gradient(135deg,#f59e0b,#ec4899 55%,#06b6d4);font-size:18px}
h1{margin:0;font-size:27px}h1 span{background:linear-gradient(90deg,#f43f5e,#f59e0b,#84cc16,#06b6d4,#8b5cf6);
-webkit-background-clip:text;background-clip:text;color:transparent}
.sub{color:#a3a3a3;margin:2px 0 0}
.pills{margin-left:auto;display:flex;gap:8px;flex-wrap:wrap}
.pill{border:1px solid #404040;background:rgba(255,255,255,.05);color:#e5e5e5;
padding:8px 16px;border-radius:999px;font-size:14px}
.pill.on{background:#fafafa;color:#050505;font-weight:700}
main{padding:6px 32px 40px;max-width:1180px;margin:auto}
.vidro{background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.13);
border-radius:26px;padding:24px;backdrop-filter:blur(8px)}
.heroi{display:grid;grid-template-columns:.85fr 1.15fr;gap:18px;margin:14px 0 22px}
@media(max-width:760px){.heroi{grid-template-columns:1fr}}
.numero{font-size:80px;font-weight:900;line-height:1}
.rotulo{color:#a3a3a3;text-transform:uppercase;letter-spacing:.12em;font-size:12px}
.pulso{width:100%;height:110px}
.pulso polyline{fill:none;stroke:url(#grad);stroke-width:5;stroke-linejoin:round;stroke-linecap:round;
stroke-dasharray:1200;animation:bater 3.2s linear infinite}
@keyframes bater{from{stroke-dashoffset:1200}to{stroke-dashoffset:0}}
h2{margin:28px 0 12px;font-size:20px}
.dim{display:flex;align-items:center;gap:16px;padding:13px 0;border-bottom:1px solid rgba(255,255,255,.09)}
.dim b{min-width:215px}.barra{flex:1;height:14px;background:#262626;border-radius:99px;overflow:hidden}
.barra i{display:block;height:100%;border-radius:99px}
.leitura{font-size:12px;font-weight:700;padding:3px 11px;border-radius:99px;background:#262626;color:#d4d4d4;white-space:nowrap}
.praticas{display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:14px}
.pratica{border-radius:20px;padding:18px;background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.12)}
.pratica.pendente{opacity:.62;border-style:dashed}
.chip{display:inline-block;font-size:12px;font-weight:700;padding:3px 10px;border-radius:99px;margin-bottom:8px;color:#050505}
.alerta{background:rgba(244,63,94,.12);border:1px solid rgba(244,63,94,.45);border-radius:16px;padding:12px 16px;margin:8px 0}
.rec{padding:10px 0;border-bottom:1px solid rgba(255,255,255,.08)}
footer{color:#737373;font-size:13px;padding:0 32px 28px;max-width:1180px;margin:auto}
</style></head><body>
<div class="faixa"></div>
<header><div class="logo">271</div>
<div><h1>Diversidade &amp; <span>Pertencimento</span></h1>
<p class="sub" id="comunidade">comunidades inclusivas e acolhedoras · local e privado</p></div>
<nav class="pills"><span class="pill on">pulso</span><span class="pill">dimensões</span>
<span class="pill">práticas</span><span class="pill">recomendações</span></nav></header>
<main>
<section class="heroi">
<div class="vidro"><div class="rotulo">pulso de pertencimento</div>
<div class="numero" id="indice">–</div>
<p class="sub" id="resumo"></p></div>
<div class="vidro"><div class="rotulo">o batimento da comunidade</div>
<svg class="pulso" viewBox="0 0 600 110" preserveAspectRatio="none">
<defs><linearGradient id="grad" x1="0" y1="0" x2="1" y2="0">
<stop offset="0" stop-color="#f43f5e"/><stop offset=".25" stop-color="#f59e0b"/>
<stop offset=".5" stop-color="#84cc16"/><stop offset=".75" stop-color="#06b6d4"/>
<stop offset="1" stop-color="#8b5cf6"/></linearGradient></defs>
<polyline id="linha" points=""/></svg>
<p class="sub">cada pico é uma dimensão do pulso — a mais baixa pede cuidado primeiro</p></div>
</section>
<h2>Dimensões</h2><section class="vidro" id="dimensoes"></section>
<h2>Práticas inclusivas</h2><section class="praticas" id="praticas"></section>
<h2>Alertas</h2><section id="alertas"></section>
<h2>Recomendações</h2><section class="vidro" id="recomendacoes"></section>
</main>
<footer>ARA 271 roda só em 127.0.0.1:2710. O pulso resume percepções de quem respondeu —
ele não substitui escuta qualitativa nem mede quem já saiu da comunidade.</footer>
<script>
const cores=["#f43f5e","#f59e0b","#84cc16","#06b6d4","#8b5cf6","#ec4899"];
const esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
fetch("/api/demo").then(r=>r.json()).then(d=>{
  document.getElementById("indice").textContent=d.indice_pulso.toFixed(1);
  document.getElementById("comunidade").textContent=d.comunidade+" · local e privado";
  document.getElementById("resumo").textContent=
    d.total_respostas+" respostas · práticas adotadas "+d.praticas_pct.toFixed(0)+
    "% · mais forte: "+d.dimensao_mais_forte+" · mais fraca: "+d.dimensao_mais_fraca;
  const pts=d.dimensoes.map((dim,i)=>{
    const x=20+i*(560/(d.dimensoes.length-1)), y=100-dim.pulso_pct*0.9;
    return (x-28)+",58 "+x+","+y.toFixed(0)+" "+(x+28)+",58";
  }).join(" ");
  document.getElementById("linha").setAttribute("points","0,58 "+pts+" 600,58");
  document.getElementById("dimensoes").innerHTML=d.dimensoes.map((dim,i)=>
    '<div class="dim"><b>'+esc(dim.nome)+'</b>'+
    '<div class="barra"><i style="width:'+dim.pulso_pct+'%;background:'+cores[i%6]+'"></i></div>'+
    '<b>'+dim.nota.toFixed(1)+'/5</b><span class="leitura">'+esc(dim.leitura)+'</span>'+
    '<span class="sub">'+dim.respostas+' respostas</span></div>').join("");
  const catCor={}; let ci=0;
  document.getElementById("praticas").innerHTML=d.praticas.map(p=>{
    if(!(p.categoria in catCor)) catCor[p.categoria]=cores[ci++%6];
    return '<article class="pratica '+(p.adotada?"":"pendente")+'">'+
    '<span class="chip" style="background:'+catCor[p.categoria]+'">'+esc(p.categoria)+'</span>'+
    '<div>'+(p.adotada?"✓":"○")+' '+esc(p.nome)+'</div>'+
    '<p class="sub">'+(p.adotada?"adotada":"ainda não adotada")+'</p></article>';}).join("");
  document.getElementById("alertas").innerHTML=d.alertas.length
    ? d.alertas.map(a=>'<div class="alerta">! '+esc(a)+'</div>').join("")
    : '<p class="sub">Nenhuma dimensão abaixo de 3/5.</p>';
  document.getElementById("recomendacoes").innerHTML=
    d.recomendacoes.map(r=>'<div class="rec">→ '+esc(r)+'</div>').join("");
});
</script></body></html>
`
