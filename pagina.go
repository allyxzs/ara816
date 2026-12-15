// pagina.go — a MESA DE COLAGEM do ARA 816: papel kraft, recortes com
// borda rasgada, fita adesiva translúcida, polaroids tortas e post-its.
// HTML/CSS/JS inline, sem CDN e sem fonte externa.
package main

// PaginaHTML devolve a página completa da mesa de colagem.
func PaginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 816 — Social Criativo · mesa de colagem</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, 'Times New Roman', serif; color:#3a2c1c;
    background:
      radial-gradient(circle at 15% 20%, rgba(255,255,255,.25), transparent 40%),
      repeating-linear-gradient(0deg, rgba(90,64,40,.05) 0 2px, transparent 2px 26px),
      #c9a876; }
  .mesa { max-width:1180px; margin:0 auto; padding:34px 22px 60px; position:relative; }
  .fita { position:absolute; width:130px; height:30px; background:rgba(242,193,78,.55);
    box-shadow:0 1px 3px rgba(60,40,10,.25); backdrop-filter:none;
    clip-path:polygon(2% 12%, 98% 0, 100% 88%, 0 100%); }
  .rasgado { background:#fffdf6; padding:26px 30px 22px; position:relative;
    clip-path:polygon(0 1.5%, 4% 0, 18% 1.2%, 37% 0, 55% 1.4%, 74% 0, 92% 1.1%, 100% 0,
      99.4% 30%, 100% 62%, 99.3% 100%, 80% 98.8%, 58% 100%, 36% 98.9%, 15% 100%, 0 98.7%, .6% 55%);
    box-shadow:0 10px 24px rgba(70,45,15,.35); }
  h1 { margin:0; font-size:42px; color:#173f35; letter-spacing:.5px; }
  h1 .n { color:#e76f51; }
  .slogan { margin:4px 0 0; font-style:italic; font-size:18px; color:#6b5136; }
  .paleta { display:flex; gap:8px; margin-top:16px; align-items:center; flex-wrap:wrap; }
  .sw { width:44px; height:30px; border:2px solid #fffdf6; box-shadow:0 2px 5px rgba(60,40,10,.3);
    transform:rotate(-2deg); }
  .sw:nth-child(even){ transform:rotate(2.5deg); }
  .paleta span { font-size:13px; font-family:ui-monospace, monospace; }
  .palco { display:grid; grid-template-columns: 380px 1fr; gap:34px; margin-top:36px; align-items:start; }
  @media (max-width:860px){ .palco{ grid-template-columns:1fr; } }
  .polaroid { background:#fff; padding:16px 16px 54px; box-shadow:0 14px 30px rgba(70,45,15,.45);
    transform:rotate(-2.4deg); position:relative; transition:transform .25s; }
  .polaroid:hover { transform:rotate(0deg) scale(1.015); }
  .polaroid img { width:100%; display:block; background:#173f35; }
  .polaroid figcaption { position:absolute; left:0; right:0; bottom:12px; text-align:center;
    font-family:'Segoe Print','Comic Sans MS',cursive; font-size:17px; color:#4a3826; }
  .recorte { background:#f4e9d8; padding:22px 24px; transform:rotate(.6deg); position:relative;
    clip-path:polygon(0 2%, 12% 0, 45% 1.4%, 78% 0, 100% 1.8%, 99.2% 45%, 100% 98%, 70% 100%,
      38% 98.6%, 8% 100%, 0 97%, .8% 50%);
    box-shadow:0 10px 22px rgba(70,45,15,.35); }
  label { font-variant:small-caps; letter-spacing:1px; font-size:14px; color:#6b5136; }
  textarea { width:100%; margin:6px 0 14px; padding:12px; font:inherit; font-size:19px;
    border:none; border-bottom:2px dashed #b08d5f; background:rgba(255,253,246,.7); resize:vertical; }
  .formatos { display:flex; gap:12px; margin:8px 0 16px; }
  .fmt { cursor:pointer; border:2px solid #b08d5f; background:#fffdf6; padding:8px 10px 6px;
    font:inherit; text-align:center; transform:rotate(-1.5deg); }
  .fmt:nth-child(2){ transform:rotate(1.2deg); } .fmt:nth-child(3){ transform:rotate(-.6deg); }
  .fmt i { display:block; margin:0 auto 5px; background:#2a9d8f; }
  .fmt.sel { border-color:#e76f51; background:#fdeee7; box-shadow:0 4px 10px rgba(70,45,15,.3); }
  .colar { font:inherit; font-size:18px; cursor:pointer; border:none; color:#fffdf6;
    background:#e76f51; padding:12px 26px; transform:rotate(-1deg);
    clip-path:polygon(1% 8%, 99% 0, 100% 92%, 0 100%); }
  .colar:hover { background:#d85a3c; }
  .selo { display:inline-block; margin-left:14px; padding:6px 12px; border:2px dashed #173f35;
    color:#173f35; transform:rotate(2deg); font-size:15px; background:rgba(255,253,246,.8); }
  .legenda { margin-top:18px; font-size:16px; line-height:1.55; }
  .legenda b { color:#173f35; }
  .tags { color:#2a7d6f; font-family:ui-monospace, monospace; font-size:14px; }
  h2 { color:#173f35; margin:44px 0 6px; font-size:28px; transform:rotate(-.5deg); }
  .semana { display:grid; grid-template-columns:repeat(7,1fr); gap:14px; margin-top:16px; }
  @media (max-width:860px){ .semana{ grid-template-columns:repeat(2,1fr); } }
  .postit { padding:30px 12px 16px; min-height:150px; position:relative; font-size:14px;
    box-shadow:0 8px 16px rgba(70,45,15,.35); }
  .postit::before { content:""; position:absolute; top:-9px; left:50%; margin-left:-34px;
    width:68px; height:20px; background:rgba(255,255,255,.5);
    clip-path:polygon(2% 15%, 98% 0, 100% 85%, 0 100%); }
  .postit b { display:block; font-size:16px; margin-bottom:6px; text-transform:capitalize; }
  .postit .hora { font-family:ui-monospace, monospace; }
  footer { margin-top:46px; font-style:italic; color:#5a4632; transform:rotate(-.4deg); }
</style>
</head>
<body>
<div class="mesa">
  <div class="fita" style="top:18px;left:60px;transform:rotate(-7deg)"></div>
  <div class="fita" style="top:26px;right:70px;transform:rotate(6deg)"></div>
  <header class="rasgado">
    <h1><span class="n">ARA 816</span> · Social Criativo</h1>
    <p class="slogan">conteúdo visual para redes com identidade própria — recortado e colado aqui, sem sair da sua máquina.</p>
    <div class="paleta" id="paleta"></div>
  </header>

  <div class="palco">
    <figure class="polaroid">
      <img id="arte" alt="arte gerada">
      <figcaption id="legendaPolaroid">peça 4:5 · Ateliê Aurora</figcaption>
    </figure>

    <section class="recorte">
      <div class="fita" style="top:-12px;left:38%;transform:rotate(-3deg)"></div>
      <label for="texto">texto da peça</label>
      <textarea id="texto" rows="2">Sua marca merece ser reconhecida de longe</textarea>
      <label>formato do recorte</label>
      <div class="formatos" id="formatos"></div>
      <button class="colar" id="colar">recortar e colar</button>
      <span class="selo" id="selo">contraste …</span>
      <div class="legenda" id="legenda"></div>
    </section>
  </div>

  <h2>semana colada na parede</h2>
  <div class="semana" id="semana"></div>

  <footer>mesa de colagem local · 127.0.0.1:8160 · nenhuma arte, legenda ou calendário sai desta máquina</footer>
</div>
<script>
var formatoAtual = "4:5";
var coresPostit = ["#f7e08b","#f6c6a5","#bfe3d0","#f9d5e5","#cfe0f4","#f7e08b","#e6d7f2"];
function esc(s){ return s.replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
function desenharFormatos(){
  var dims = {"1:1":[34,34],"4:5":[30,38],"9:16":[24,44]};
  var html = "";
  ["1:1","4:5","9:16"].forEach(function(f){
    html += '<button class="fmt' + (f===formatoAtual?" sel":"") + '" data-f="' + f + '">' +
      '<i style="width:' + dims[f][0] + 'px;height:' + dims[f][1] + 'px"></i>' + f + '</button>';
  });
  document.getElementById("formatos").innerHTML = html;
  var botoes = document.querySelectorAll(".fmt");
  for (var i=0;i<botoes.length;i++) botoes[i].onclick = function(){
    formatoAtual = this.getAttribute("data-f"); desenharFormatos(); gerar();
  };
}
function gerar(){
  var texto = document.getElementById("texto").value;
  var q = "texto=" + encodeURIComponent(texto) + "&formato=" + encodeURIComponent(formatoAtual);
  document.getElementById("arte").src = "/api/arte?" + q;
  document.getElementById("legendaPolaroid").textContent = "peça " + formatoAtual + " · Ateliê Aurora";
  fetch("/api/analise?" + q).then(function(r){ return r.json(); }).then(function(a){
    document.getElementById("selo").textContent =
      "fonte " + a.ajuste.tamanho + "px · " + a.ajuste.linhas.length + " linhas · contraste " +
      a.contraste.toFixed(2) + ":1 (" + a.nivel + ")";
  });
}
document.getElementById("colar").onclick = gerar;
fetch("/api/demo").then(function(r){ return r.json(); }).then(function(d){
  var html = "";
  d.perfil.paleta.forEach(function(c){
    html += '<div class="sw" style="background:' + c + '"></div><span>' + c + '</span>';
  });
  html += '<span style="margin-left:10px">' + esc(d.perfil.nome) + ' · ' + esc(d.perfil.fonte) + '</span>';
  document.getElementById("paleta").innerHTML = html;
  document.getElementById("legenda").innerHTML =
    "<b>legenda sugerida (" + esc(d.legenda.tema) + "):</b> " + esc(d.legenda.texto) +
    '<br><span class="tags">' + d.legenda.hashtags.join(" ") + "</span>";
  var semana = "";
  d.calendario.forEach(function(dia, i){
    semana += '<div class="postit" style="background:' + coresPostit[i] +
      ';transform:rotate(' + (i%2 ? 1.6 : -1.8) + 'deg)"><b>' + esc(dia.dia) + '</b>' +
      '<span class="hora">' + dia.horario + '</span> · ' + dia.formato + '<br>' +
      esc(dia.pilar) + '<br><i>tema: ' + esc(dia.tema) + '</i></div>';
  });
  document.getElementById("semana").innerHTML = semana;
});
desenharFormatos(); gerar();
</script>
</body>
</html>
`
}
