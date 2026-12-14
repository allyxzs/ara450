package main

// Interface-objeto: observatório astronômico noturno.
// Cúpula de cobre aberta com fenda, telescópio refrator de latão
// apontado para a carta celeste (cada sinal é uma estrela ligada
// em constelação) e, ao lado, o caderno de observação pautado onde
// cada ponto da nota é anotado com sua evidência.
// Fontes do sistema (Georgia / Courier New), zero CDN, zero rede.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 450 · Cúpula — observatório do repositório</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 22px 18px 34px;
    font-family: Georgia, "Times New Roman", serif;
    color: #ece2c8;
    background:
      radial-gradient(1.5px 1.5px at 12% 8%, #cfd8ff 50%, transparent 51%),
      radial-gradient(1px 1px at 32% 18%, #fff3cf 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 58% 6%, #cfd8ff 50%, transparent 51%),
      radial-gradient(1px 1px at 76% 14%, #ffffff 50%, transparent 51%),
      radial-gradient(2px 2px at 90% 9%, #ffe9a8 50%, transparent 51%),
      radial-gradient(1px 1px at 44% 26%, #aebadd 50%, transparent 51%),
      radial-gradient(1px 1px at 6% 34%, #aebadd 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 96% 30%, #cfd8ff 50%, transparent 51%),
      linear-gradient(#0a0f28 0%, #0d1434 46%, #070b1c 100%);
    min-height: 100vh;
  }
  .placa {
    max-width: 1120px; margin: 0 auto 16px; text-align: center;
    background: linear-gradient(#2a2113, #1c150b);
    border: 2px solid #c9a45c; border-radius: 6px;
    box-shadow: inset 0 0 0 3px #120d06, 0 10px 28px rgba(0,0,0,.55);
    padding: 14px 20px 12px; position: relative;
  }
  .placa::before, .placa::after {
    content: ""; position: absolute; top: 8px; width: 9px; height: 9px; border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #f4dc9a, #8a6a2f 70%);
  }
  .placa::before { left: 10px; } .placa::after { right: 10px; }
  .placa h1 { margin: 0; font-size: 30px; letter-spacing: .14em; color: #f2e2b6; font-variant: small-caps; }
  .placa p { margin: 4px 0 0; font-style: italic; color: #cdbd8f; }
  .placa .sub { font-family: "Courier New", monospace; font-style: normal; font-size: 12px; color: #8f9cc4; letter-spacing: .04em; }
  .mesa { max-width: 1120px; margin: 0 auto; display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(320px, .9fr); gap: 18px; align-items: start; }
  @media (max-width: 880px) { .mesa { grid-template-columns: 1fr; } }
  .carta {
    background: linear-gradient(#101a44, #0a1130 70%);
    border: 2px solid #31427e; border-radius: 10px;
    box-shadow: inset 0 0 60px rgba(20,34,92,.8), 0 12px 30px rgba(0,0,0,.5);
    padding: 10px 12px 4px; position: relative; overflow: hidden;
  }
  .carta h2 { margin: 2px 4px 0; font-size: 15px; letter-spacing: .22em; font-variant: small-caps; color: #aebadd; font-weight: normal; }
  .carta .legenda { margin: 0 4px 6px; font-family: "Courier New", monospace; font-size: 11.5px; color: #7d8fc9; }
  svg.cena { width: 100%; height: auto; display: block; }
  .estrela { cursor: pointer; }
  .estrela circle.nucleo { transition: r .5s ease, opacity .5s ease; }
  .estrela:hover circle.nucleo, .estrela.ativa circle.nucleo { stroke: #fff6da; stroke-width: 2; }
  .estrela text { pointer-events: none; }
  @keyframes cintilar { 0%,100% { opacity: .35; } 50% { opacity: 1; } }
  .fundo-estrela { animation: cintilar 3.4s ease-in-out infinite; }
  #telescopio { transform-origin: 196px 352px; transition: transform 1.1s cubic-bezier(.3,.7,.3,1); }
  .caderno {
    background:
      linear-gradient(90deg, transparent 34px, rgba(180,84,74,.55) 34px, rgba(180,84,74,.55) 36px, transparent 36px),
      repeating-linear-gradient(#f4ecd4 0 27px, #ddd0ab 27px 28px);
    color: #33302a; border-radius: 4px 10px 10px 4px;
    border: 1px solid #b7a678; border-left: 10px solid #5d4632;
    box-shadow: 0 14px 32px rgba(0,0,0,.55);
    padding: 16px 18px 18px 48px; position: relative;
  }
  .caderno::before {
    content: "caderno de observação noturna"; position: absolute; top: -11px; right: 16px;
    background: #efe3bd; border: 1px solid #b7a678; padding: 1px 10px;
    font-family: "Courier New", monospace; font-size: 11px; color: #6b5a33; transform: rotate(-1.2deg);
  }
  .caderno h2 { margin: 2px 0 0; font-size: 21px; font-variant: small-caps; letter-spacing: .06em; }
  .caderno .fonte { font-family: "Courier New", monospace; font-size: 11.5px; color: #6e675a; margin: 2px 0 8px; word-break: break-all; }
  .nota-linha { display: flex; align-items: baseline; gap: 12px; flex-wrap: wrap; }
  .nota { font-size: 52px; line-height: 1; color: #24315e; }
  .nota small { font-size: 18px; color: #6e675a; }
  .conceito {
    font-family: "Courier New", monospace; font-weight: bold; letter-spacing: .12em;
    border: 2px solid #3c5a3c; color: #3c5a3c; padding: 2px 10px; border-radius: 3px;
    transform: rotate(-2deg); text-transform: uppercase; font-size: 13px;
  }
  .conceito.alerta { border-color: #9a6a1f; color: #9a6a1f; }
  .conceito.ruim { border-color: #9a3b2e; color: #9a3b2e; }
  .veredito { font-style: italic; margin: 8px 0 4px; }
  form.observar { display: flex; gap: 8px; margin: 14px 0 6px; flex-wrap: wrap; }
  form.observar input {
    flex: 1 1 190px; font-family: "Courier New", monospace; font-size: 14px;
    padding: 8px 10px; border: 1px solid #a08c5a; border-radius: 3px;
    background: #fffaf0; color: #33302a;
  }
  button {
    font-family: Georgia, serif; font-variant: small-caps; letter-spacing: .08em;
    background: linear-gradient(#e8c87e, #c9a45c); color: #2a2113;
    border: 1px solid #8a6a2f; border-radius: 3px; padding: 8px 14px;
    cursor: pointer; box-shadow: 0 2px 0 #8a6a2f;
  }
  button:active { transform: translateY(2px); box-shadow: none; }
  button.discreto { background: #efe3bd; box-shadow: 0 2px 0 #b7a678; }
  .erro { color: #9a3b2e; font-family: "Courier New", monospace; font-size: 13px; min-height: 18px; margin: 4px 0; }
  .entrada { border-top: 1px dashed #b7a678; padding: 8px 0 4px; cursor: pointer; }
  .entrada.ativa { background: rgba(232,200,126,.28); }
  .entrada .cab { display: flex; justify-content: space-between; gap: 10px; align-items: baseline; }
  .entrada .nome { font-variant: small-caps; letter-spacing: .05em; font-size: 17px; }
  .entrada .nome .astro { color: #8a6a2f; font-style: italic; font-variant: normal; font-size: 13.5px; }
  .entrada .valor { font-family: "Courier New", monospace; font-size: 13px; white-space: nowrap; }
  .barra { height: 8px; background: rgba(51,48,42,.14); border: 1px solid #b7a678; border-radius: 4px; margin: 5px 0 3px; overflow: hidden; }
  .barra i { display: block; height: 100%; background: linear-gradient(90deg, #31427e, #c9a45c); transition: width .7s ease; }
  .entrada .resumo { font-size: 13.5px; color: #55503f; font-style: italic; }
  .verificacoes { display: none; margin: 6px 0 4px; padding: 0; list-style: none; font-size: 13.5px; }
  .entrada.aberta .verificacoes { display: block; }
  .verificacoes li { padding: 3px 0 3px 22px; position: relative; line-height: 1.35; }
  .verificacoes li::before { content: "✦"; position: absolute; left: 2px; color: #8a6a2f; }
  .verificacoes li.falta::before { content: "·"; color: #9a3b2e; font-weight: bold; }
  .verificacoes .pts { font-family: "Courier New", monospace; font-size: 12px; color: #6e675a; }
  .verificacoes .ev { display: block; font-family: "Courier New", monospace; font-size: 11.5px; color: #6e675a; }
  .rodape { max-width: 1120px; margin: 16px auto 0; text-align: center; font-family: "Courier New", monospace; font-size: 12px; color: #7d8fc9; }
</style>
</head>
<body>
<header class="placa">
  <h1>ARA 450 · Cúpula</h1>
  <p>“Cada sinal, uma estrela.”</p>
  <p class="sub">observatório local da saúde do repositório · 127.0.0.1:4500 · sem rede, github nunca consultado</p>
</header>

<main class="mesa">
  <section class="carta" aria-label="Carta celeste dos sinais">
    <h2>Carta celeste da noite</h2>
    <p class="legenda">brilho e tamanho da estrela = nota do sinal · clique numa estrela para abrir a anotação</p>
    <svg class="cena" viewBox="0 0 680 470" role="img" aria-label="Cúpula aberta, telescópio apontado e constelação dos seis sinais">
      <defs>
        <linearGradient id="ceu" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#16215c"/><stop offset="1" stop-color="#0a1130"/>
        </linearGradient>
        <linearGradient id="cobre" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stop-color="#3f6b5e"/><stop offset=".55" stop-color="#2c4f45"/><stop offset="1" stop-color="#1d362f"/>
        </linearGradient>
        <linearGradient id="latao" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#e8c87e"/><stop offset=".5" stop-color="#b98f45"/><stop offset="1" stop-color="#8a6a2f"/>
        </linearGradient>
      </defs>
      <rect width="680" height="470" fill="url(#ceu)"/>
      <g id="fundo"></g>
      <circle cx="618" cy="58" r="21" fill="#f2e7c9"/>
      <circle cx="609" cy="51" r="18" fill="#141f52"/>
      <g id="linhas"></g>
      <g id="estrelas"></g>
      <!-- cúpula de cobre aberta, com fenda e rebites -->
      <path d="M28 430 L28 372 A132 118 0 0 1 196 262 L238 430 Z" fill="url(#cobre)" stroke="#c9a45c" stroke-width="2"/>
      <path d="M196 262 A132 118 0 0 1 292 372 L292 430 L238 430 Z" fill="#24423a" stroke="#c9a45c" stroke-width="2" opacity=".92"/>
      <path d="M196 262 L238 430" stroke="#0d1f1a" stroke-width="7"/>
      <g fill="#c9a45c" opacity=".85">
        <circle cx="52" cy="410" r="3"/><circle cx="92" cy="410" r="3"/><circle cx="132" cy="410" r="3"/>
        <circle cx="172" cy="410" r="3"/><circle cx="212" cy="410" r="3"/><circle cx="252" cy="410" r="3"/>
        <circle cx="62" cy="352" r="3"/><circle cx="88" cy="316" r="3"/><circle cx="128" cy="288" r="3"/>
      </g>
      <rect x="18" y="424" width="288" height="14" fill="#1c150b" stroke="#c9a45c"/>
      <rect x="86" y="386" width="34" height="38" fill="#120d06" stroke="#c9a45c"/>
      <circle cx="112" cy="406" r="3" fill="#e8c87e"/>
      <!-- telescópio refrator de latão sobre montagem equatorial -->
      <g id="telescopio">
        <path d="M196 352 L352 196 L378 222 L228 378 Z" fill="url(#latao)" stroke="#6e5320" stroke-width="2"/>
        <path d="M330 218 L352 196 L378 222 L356 244 Z" fill="#8a6a2f"/>
        <ellipse cx="365" cy="209" rx="19" ry="19" fill="#bcd2ff" stroke="#e8c87e" stroke-width="4" transform="rotate(-45 365 209)"/>
        <ellipse cx="365" cy="209" rx="8" ry="8" fill="#eaf1ff" transform="rotate(-45 365 209)"/>
        <path d="M212 366 L176 402 L192 416 L228 380 Z" fill="#6e5320"/>
        <circle cx="186" cy="410" r="9" fill="none" stroke="#c9a45c" stroke-width="3"/>
        <path d="M252 300 L300 252 L312 264 L264 312 Z" fill="#31427e" stroke="#c9a45c"/>
      </g>
      <path d="M196 352 L158 430 M196 352 L238 430 M196 352 L198 430" stroke="#8a6a2f" stroke-width="7" stroke-linecap="round"/>
      <circle cx="196" cy="352" r="13" fill="#2a2113" stroke="#c9a45c" stroke-width="3"/>
      <rect x="0" y="438" width="680" height="32" fill="#070b1c"/>
      <path d="M0 438 Q170 424 340 436 T680 432 L680 470 L0 470 Z" fill="#0a1130"/>
      <g fill="#16204a"><path d="M470 438 l14-30 14 30Z"/><path d="M520 440 l11-24 11 24Z"/><path d="M600 438 l15-34 15 34Z"/></g>
    </svg>
  </section>

  <section class="caderno" aria-label="Caderno de observação">
    <h2 id="projeto">apontando o telescópio…</h2>
    <p class="fonte" id="fonte"></p>
    <div class="nota-linha">
      <span class="nota" id="nota">–<small>/100</small></span>
      <span class="conceito" id="conceito">observando</span>
    </div>
    <p class="veredito" id="veredito"></p>
    <form class="observar" id="form">
      <input id="pasta" type="text" placeholder="pasta local, ex.: /home/voce/meu-projeto" autocomplete="off" spellcheck="false">
      <button type="submit">Observar</button>
      <button type="button" class="discreto" id="demo">Demo</button>
      <button type="button" class="discreto" id="baixar">Baixar JSON</button>
    </form>
    <p class="erro" id="erro" role="alert"></p>
    <div id="entradas"></div>
  </section>
</main>
<p class="rodape">pesos: readme 20 · testes 20 · ci 15 · licença 15 · changelog 10 · git local 20 — cada ponto tem evidência no caderno</p>

<script>
"use strict";
var POS = [[120,150],[225,96],[338,142],[448,84],[548,140],[612,222]];
var relatorioAtual = null;
var fundo = document.getElementById("fundo");
for (var i = 0; i < 110; i++) {
  var c = document.createElementNS("http://www.w3.org/2000/svg", "circle");
  c.setAttribute("cx", (i * 137 + 41) % 680);
  c.setAttribute("cy", (i * 89 + 23) % 330);
  c.setAttribute("r", 0.7 + (i % 3) * 0.5);
  c.setAttribute("fill", "#dfe6ff");
  c.setAttribute("class", "fundo-estrela");
  c.style.animationDelay = ((i % 17) * 0.23) + "s";
  fundo.appendChild(c);
}
function fmt(x) { return String(Math.round(x * 10) / 10).replace(".", ",").replace(",0", ""); }
function cor(nota) { return nota >= 75 ? "#ffe9a8" : (nota >= 50 ? "#f5c97b" : "#e08a7a"); }
function esc(s) { var d = document.createElement("div"); d.textContent = s; return d.innerHTML; }

function desenhar(rel) {
  relatorioAtual = rel;
  document.getElementById("projeto").textContent = rel.projeto;
  document.getElementById("fonte").textContent = rel.origem + " · " + rel.observado;
  document.getElementById("nota").innerHTML = fmt(rel.nota) + "<small>/100</small>";
  var conc = document.getElementById("conceito");
  conc.textContent = rel.conceito;
  conc.className = "conceito" + (rel.nota >= 75 ? "" : (rel.nota >= 50 ? " alerta" : " ruim"));
  document.getElementById("veredito").textContent = rel.veredito;
  // o telescópio gira (slew) conforme a nota: céu melhor, mira mais alta
  var giro = -14 + (rel.nota / 100) * 22;
  document.getElementById("telescopio").style.transform = "rotate(" + giro.toFixed(1) + "deg)";

  var linhas = "", estrelas = "";
  rel.sinais.forEach(function (s, idx) {
    if (idx + 1 < rel.sinais.length) {
      linhas += '<line x1="' + POS[idx][0] + '" y1="' + POS[idx][1] + '" x2="' + POS[idx+1][0] + '" y2="' + POS[idx+1][1] +
        '" stroke="#7d8fc9" stroke-width="1.2" stroke-dasharray="4 4" opacity="0.75"/>';
    }
    var r = 4 + s.nota / 100 * 10, op = 0.35 + s.nota / 100 * 0.65, alcance = r * (1.6 + s.nota / 100);
    estrelas += '<g class="estrela" data-id="' + s.id + '" tabindex="0" role="button" aria-label="' + esc(s.nome) + " " + fmt(s.nota) + '">' +
      '<circle cx="' + POS[idx][0] + '" cy="' + POS[idx][1] + '" r="' + (r * 2.1).toFixed(1) + '" fill="' + cor(s.nota) + '" opacity="' + (op * 0.22).toFixed(2) + '"/>' +
      '<path d="M' + (POS[idx][0] - alcance) + " " + POS[idx][1] + " H" + (POS[idx][0] + alcance) +
      " M" + POS[idx][0] + " " + (POS[idx][1] - alcance) + " V" + (POS[idx][1] + alcance) +
      '" stroke="' + cor(s.nota) + '" stroke-width="1.4" opacity="' + (op * 0.8).toFixed(2) + '"/>' +
      '<circle class="nucleo" cx="' + POS[idx][0] + '" cy="' + POS[idx][1] + '" r="' + r.toFixed(1) + '" fill="' + cor(s.nota) + '" opacity="' + op.toFixed(2) + '"/>' +
      '<text x="' + POS[idx][0] + '" y="' + (POS[idx][1] + r + 19) + '" text-anchor="middle" font-family="Georgia, serif" font-size="14" fill="#f2e7c9">' + esc(s.estrela) + "</text>" +
      '<text x="' + POS[idx][0] + '" y="' + (POS[idx][1] + r + 35) + '" text-anchor="middle" font-family="Courier New, monospace" font-size="11.5" fill="#aebadd">' + esc(s.nome) + " " + fmt(s.nota) + "</text></g>";
  });
  document.getElementById("linhas").innerHTML = linhas;
  document.getElementById("estrelas").innerHTML = estrelas;

  var html = "";
  rel.sinais.forEach(function (s) {
    html += '<article class="entrada" data-id="' + s.id + '"><div class="cab">' +
      '<span class="nome">' + esc(s.nome) + ' <span class="astro">★ ' + esc(s.estrela) + "</span></span>" +
      '<span class="valor">' + fmt(s.nota) + "/100 · peso " + fmt(s.peso) + " → +" + fmt(s.contribuicao) + "</span></div>" +
      '<div class="barra"><i style="width:' + s.nota + '%"></i></div>' +
      '<div class="resumo">' + esc(s.resumo) + " — clique para ver as verificações</div><ul class=\"verificacoes\">";
    s.verificacoes.forEach(function (v) {
      html += '<li class="' + (v.ok ? "" : "falta") + '">' + esc(v.nome) +
        ' <span class="pts">' + fmt(v.pontos) + "/" + fmt(v.maximo) + "</span>" +
        '<span class="ev">' + esc(v.evidencia) + "</span></li>";
    });
    html += "</ul></article>";
  });
  document.getElementById("entradas").innerHTML = html;

  function ativar(id, abrir) {
    document.querySelectorAll(".estrela").forEach(function (el) { el.classList.toggle("ativa", el.dataset.id === id); });
    document.querySelectorAll(".entrada").forEach(function (el) {
      var eh = el.dataset.id === id;
      el.classList.toggle("ativa", eh);
      if (eh && abrir) { el.classList.add("aberta"); el.scrollIntoView({ behavior: "smooth", block: "nearest" }); }
    });
  }
  document.querySelectorAll(".estrela").forEach(function (el) {
    el.addEventListener("click", function () { ativar(el.dataset.id, true); });
  });
  document.querySelectorAll(".entrada").forEach(function (el) {
    el.addEventListener("click", function () { el.classList.toggle("aberta"); ativar(el.dataset.id, false); });
  });
}
function mostrarErro(msg) { document.getElementById("erro").textContent = msg || ""; }
function buscar(url, opcoes) {
  mostrarErro("");
  return fetch(url, opcoes).then(function (r) {
    return r.json().then(function (dados) {
      if (!r.ok) { throw new Error(dados.erro || ("HTTP " + r.status)); }
      desenhar(dados);
    });
  }).catch(function (e) { mostrarErro("⚠ " + e.message); });
}
document.getElementById("form").addEventListener("submit", function (ev) {
  ev.preventDefault();
  var pasta = document.getElementById("pasta").value.trim();
  if (!pasta) { mostrarErro("⚠ escreva a pasta local no caderno antes de observar."); return; }
  buscar("/api/scan", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ path: pasta }) });
});
document.getElementById("demo").addEventListener("click", function () { buscar("/api/demo"); });
document.getElementById("baixar").addEventListener("click", function () {
  if (!relatorioAtual) { return; }
  var blob = new Blob([JSON.stringify(relatorioAtual, null, 2)], { type: "application/json" });
  var a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = "ara450-" + relatorioAtual.projeto + ".json";
  a.click();
  URL.revokeObjectURL(a.href);
});
buscar("/api/demo");
</script>
</body>
</html>
`
