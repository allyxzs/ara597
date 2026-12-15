package main

// UI-objeto: arquivo histórico — estante de madeira escura com caixas de
// papelão etiquetadas à mão, fita adesiva, lupa sobre a ficha aberta e
// linha do tempo riscada a lápis na base. Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 597 — História &amp; Patrimônio · Arquivo</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#3b2a1c;background-image:repeating-linear-gradient(90deg,#3b2a1c 0 118px,#332416 118px 122px);font-family:Georgia,'Times New Roman',serif;color:#4a3421;padding:26px 14px 40px}
.placa{max-width:980px;margin:0 auto 16px;background:#f3ead8;border:4px double #8a6d4b;padding:16px 22px;text-align:center;box-shadow:0 10px 26px rgba(0,0,0,.5)}
.placa h1{margin:0;font-size:32px;letter-spacing:2px;font-variant:small-caps}
.placa p{margin:4px 0 0;color:#7a5c3e;font-style:italic}
.busca{max-width:980px;margin:0 auto 14px;display:flex;gap:10px;align-items:center;color:#f3ead8}
.busca input{flex:1;font-family:inherit;font-size:16px;padding:9px 12px;border:2px solid #8a6d4b;border-radius:4px;background:#fdf6e3}
.estante{max-width:980px;margin:0 auto;display:grid;grid-template-columns:repeat(auto-fill,minmax(215px,1fr));gap:18px;padding:20px;background:linear-gradient(#5a4030,#4a3421);border:6px solid #2e1f12;box-shadow:inset 0 0 0 3px #6b4e33,0 14px 34px rgba(0,0,0,.55)}
.caixa{background:linear-gradient(160deg,#c8a06a,#b78d52);border:2px solid #8a6d4b;border-radius:3px;padding:26px 14px 14px;position:relative;cursor:pointer;min-height:168px;box-shadow:0 6px 12px rgba(0,0,0,.4)}
.caixa:hover{transform:translateY(-3px)}
.caixa::before{content:"";position:absolute;top:0;left:50%;transform:translateX(-50%);width:86px;height:20px;background:rgba(240,225,180,.75);border-left:1px dashed #a98d5f;border-right:1px dashed #a98d5f}
.etiqueta{background:#fdf6e3;border:1px solid #a98d5f;padding:8px 10px;transform:rotate(-1.2deg);box-shadow:2px 2px 5px rgba(0,0,0,.25)}
.etiqueta .cod{font-size:12px;letter-spacing:2px;color:#a63a2e;font-weight:bold}
.etiqueta .tit{font-size:15px;line-height:1.3;margin:3px 0}
.etiqueta .meta{font-size:12px;color:#7a5c3e;font-style:italic}
.estado{position:absolute;right:10px;bottom:10px;font-size:11px;letter-spacing:1px;text-transform:uppercase;padding:3px 8px;border:2px solid;border-radius:3px;transform:rotate(-4deg);font-weight:bold}
.e-bom{color:#4e7a3a}.e-regular{color:#8a6420}.e-fragil{color:#c26d2d}.e-critico{color:#a63a2e}
.mesa{max-width:980px;margin:18px auto 0;background:#f3ead8;border:4px double #8a6d4b;padding:20px 24px;position:relative;box-shadow:0 10px 26px rgba(0,0,0,.5)}
.lupa{position:absolute;top:-34px;right:26px;width:104px;height:104px;border:9px solid #6b4e33;border-radius:50%;background:radial-gradient(circle at 34% 30%,rgba(255,255,255,.55),rgba(210,225,235,.18) 60%);box-shadow:4px 6px 14px rgba(0,0,0,.45);pointer-events:none}
.lupa::after{content:"";position:absolute;right:-44px;bottom:-30px;width:58px;height:15px;background:#6b4e33;border-radius:8px;transform:rotate(42deg)}
.mesa h2{margin:0 120px 8px 0;font-variant:small-caps;letter-spacing:1px}
.mesa table{width:100%;border-collapse:collapse}
.mesa td{padding:6px 8px;border-bottom:1px dotted #a98d5f;vertical-align:top}
.mesa td:first-child{width:170px;font-variant:small-caps;letter-spacing:1px;color:#7a5c3e}
.tempo{max-width:980px;margin:18px auto 0;background:#fdf6e3;border:2px solid #8a6d4b;padding:18px 22px 8px;box-shadow:0 10px 26px rgba(0,0,0,.5)}
.tempo h2{margin:0 0 6px;font-variant:small-caps;letter-spacing:1px;font-size:19px}
.eixo{position:relative;height:96px;border-top:3px solid #8a6d4b;margin-top:34px}
.marco{position:absolute;top:-9px;transform:translateX(-50%);text-align:center;width:92px}
.marco i{display:block;width:13px;height:13px;margin:0 auto;background:#a0522d;border:2px solid #fdf6e3;border-radius:50%}
.marco b{display:block;font-size:13px;margin-top:4px}
.marco span{font-size:11px;color:#7a5c3e}
.rodape{max-width:980px;margin:14px auto 0;color:#d8c9a8;font-size:13px;font-style:italic;text-align:center}
.oculta{display:none}
</style></head><body>
<header class="placa"><h1>Arquivo Histórico</h1>
<p>ARA 597 — História &amp; Patrimônio · caixas etiquetadas do acervo de exemplo (fictício). Clique numa caixa para abrir a ficha sob a lupa.</p>
<p id="resumo">carregando o acervo…</p></header>
<div class="busca"><label for="q">Procurar na estante:</label><input id="q" type="search" placeholder="título, código, tipo, caixa…"></div>
<main class="estante" id="estante"></main>
<section class="mesa"><div class="lupa" aria-hidden="true"></div>
<h2 id="ficha-titulo">Ficha do item</h2><table id="ficha"></table>
<p id="ressalva" style="font-style:italic;color:#7a5c3e"></p></section>
<section class="tempo"><h2>Linha do tempo (riscada a lápis)</h2><div class="eixo" id="eixo"></div></section>
<p class="rodape">Arquivo gerado localmente pelo ARA 597 · 127.0.0.1:5970 · nenhum dado sai da máquina.</p>
<script>
var itens=[];
function classeEstado(e){return 'e-'+e.normalize('NFD').replace(/[\u0300-\u036f]/g,'')}
function abrir(it){
  document.getElementById('ficha-titulo').textContent=it.codigo+' — '+it.titulo;
  var linhas=[['Tipo',it.tipo],['Ano de origem',it.ano],['Origem',it.origem],['Fonte / procedência',it.fonte||'⚠ não registrada — confirmar'],['Estado registrado',it.estado],['Localização',it.localizacao],['Descrição',it.descricao||'—']];
  document.getElementById('ficha').innerHTML=linhas.map(function(l){return '<tr><td>'+l[0]+'</td><td>'+l[1]+'</td></tr>'}).join('');
}
fetch('/api/demo').then(function(r){return r.json()}).then(function(d){
  itens=d.itens;var r=d.resumo;
  document.getElementById('resumo').textContent=r.nome+' · '+r.totalItens+' itens · '+r.anoMaisAntigo+'–'+r.anoMaisRecente+' · preservação registrada '+String(r.indicePreservacao).replace('.',',')+'% (bom+regular) · '+r.prioritarios.length+' prioritário(s)';
  document.getElementById('ressalva').textContent=r.ressalva;
  var est=document.getElementById('estante');
  est.innerHTML=itens.map(function(it,i){
    return '<article class="caixa" data-i="'+i+'" tabindex="0"><div class="etiqueta"><div class="cod">'+it.codigo+' · '+it.ano+'</div><div class="tit">'+it.titulo+'</div><div class="meta">'+it.tipo+' · '+it.localizacao+'</div></div><span class="estado '+classeEstado(it.estado)+'">'+it.estado+'</span></article>';
  }).join('');
  est.querySelectorAll('.caixa').forEach(function(c){
    function go(){abrir(itens[Number(c.dataset.i)])}
    c.addEventListener('click',go);c.addEventListener('keydown',function(e){if(e.key==='Enter')go()});
  });
  abrir(itens[2]);
  var min=r.anoMaisAntigo,max=r.anoMaisRecente,span=Math.max(1,max-min);
  document.getElementById('eixo').innerHTML=r.linhaDoTempo.map(function(m){
    var x=4+(m.ano-min)/span*92;
    return '<div class="marco" style="left:'+x+'%"><i></i><b>'+m.ano+'</b><span>'+m.codigo+' · séc. '+m.seculo+'</span></div>';
  }).join('');
});
document.getElementById('q').addEventListener('input',function(e){
  var q=e.target.value.toLowerCase();
  document.querySelectorAll('.caixa').forEach(function(c){
    var it=itens[Number(c.dataset.i)];
    var texto=(it.codigo+' '+it.titulo+' '+it.tipo+' '+it.localizacao+' '+it.estado).toLowerCase();
    c.classList.toggle('oculta',q&&texto.indexOf(q)<0);
  });
});
</script></body></html>
`
