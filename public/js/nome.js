// Abertura: o nome em pontos que fogem do cursor, sobre código dos meus
// repositórios. O código vem de /codigo e é desenhado em fundo-codigo.js.
import { criaFundo } from './fundo-codigo.js';

const CORAL = '#ff6250';
const RAIO_CURSOR = 95;
const FORA = -999;

export async function iniciaNome(topo, semMovimento) {
  const tela = topo.querySelector('canvas');
  const ctx = tela.getContext('2d');
  const titulo = topo.querySelector('h1');
  const cursor = { x: FORA, y: FORA };

  let largura = 0, altura = 0, densidade = 1;
  let pontos = [], raio = 2;
  let rodando = false, quadro = 0;

  // sem a fonte certa os pontos sairiam com outra letra, mas não dá para esperar para sempre
  const fonte = Promise.race([
    document.fonts.load('800 80px Unbounded', 'luiza'),
    new Promise(ok => setTimeout(ok, 2500)),
  ]).catch(() => {});
  const [fundo] = await Promise.all([criaFundo(semMovimento), fonte]);

  function monta() {
    const area = topo.getBoundingClientRect();
    largura = area.width;
    altura = area.height;
    densidade = Math.min(devicePixelRatio || 1, 2);
    tela.width = largura * densidade;
    tela.height = altura * densidade;
    fundo.monta(largura, altura, densidade);
    if (!semMovimento && largura && altura) montaPontos(area);
  }

  // Escreve o h1 em um canvas escondido e guarda um ponto para cada pedaço pintado.
  function montaPontos(area) {
    const rascunho = document.createElement('canvas');
    rascunho.width = largura;
    rascunho.height = altura;
    const r = rascunho.getContext('2d', { willReadFrequently: true });
    const estilo = getComputedStyle(titulo);
    const corpo = parseFloat(estilo.fontSize);
    r.font = `800 ${corpo}px ${estilo.fontFamily}`;
    for (const palavra of titulo.querySelectorAll('span')) {
      const caixa = palavra.getBoundingClientRect();
      const { fontBoundingBoxAscent: sobe, fontBoundingBoxDescent: desce } = r.measureText(palavra.textContent);
      r.fillStyle = palavra.className ? '#f00' : '#fff';
      r.fillText(palavra.textContent, caixa.left - area.left, caixa.top - area.top + (caixa.height - sobe - desce) / 2 + sobe);
    }

    const pixels = r.getImageData(0, 0, rascunho.width, rascunho.height).data;
    const espaco = Math.max(2.5, corpo / 29);
    const antigos = pontos;
    raio = espaco * 0.43;
    pontos = [];
    for (let y = 0; y < altura; y += espaco) {
      for (let x = 0; x < largura; x += espaco) {
        const i = ((y | 0) * rascunho.width + (x | 0)) * 4;
        if (pixels[i + 3] <= 120) continue;
        const de = antigos[pontos.length];
        pontos.push({
          alvoX: x, alvoY: y,
          x: de ? de.x : x + (Math.random() - 0.5) * 220,
          y: de ? de.y : y + (Math.random() - 0.5) * 220,
          vx: 0, vy: 0,
          coral: pixels[i + 1] < 100,
        });
      }
    }
    titulo.classList.toggle('em-pontos', pontos.length > 0);
  }

  function movePontos() {
    for (const p of pontos) {
      const dx = p.x - cursor.x, dy = p.y - cursor.y;
      const distancia = Math.hypot(dx, dy) || 1;
      if (distancia < RAIO_CURSOR) {
        const forca = (1 - distancia / RAIO_CURSOR) * 3.4;
        p.vx += dx / distancia * forca;
        p.vy += dy / distancia * forca;
      }
      // mola que puxa o ponto de volta, com atrito
      p.vx = (p.vx + (p.alvoX - p.x) * 0.035) * 0.84;
      p.vy = (p.vy + (p.alvoY - p.y) * 0.035) * 0.84;
      p.x += p.vx;
      p.y += p.vy;
    }
  }

  function desenha() {
    fundo.desenha(ctx, cursor.x === FORA ? null : cursor);
    movePontos();
    for (const coral of [false, true]) {
      ctx.fillStyle = coral ? CORAL : '#f4ffff';
      ctx.beginPath();
      for (const p of pontos) {
        if (p.coral !== coral) continue;
        ctx.moveTo(p.x + raio, p.y);
        ctx.arc(p.x, p.y, raio, 0, 7);
      }
      ctx.fill();
    }
  }

  function anima() {
    if (!rodando) return;
    desenha();
    quadro = requestAnimationFrame(anima);
  }

  const segue = e => {
    const area = topo.getBoundingClientRect();
    cursor.x = e.clientX - area.left;
    cursor.y = e.clientY - area.top;
  };
  const solta = () => { cursor.x = cursor.y = FORA; };
  topo.addEventListener('pointermove', segue);
  topo.addEventListener('pointerleave', solta);
  topo.addEventListener('pointercancel', solta);
  topo.addEventListener('pointerup', e => { if (e.pointerType !== 'mouse') solta(); });
  topo.addEventListener('pointerdown', e => {
    segue(e);
    for (const p of pontos) { // explosão do clique
      const dx = p.x - cursor.x, dy = p.y - cursor.y;
      const distancia = Math.hypot(dx, dy) || 1;
      const forca = Math.max(0, 1 - distancia / 420) * 26;
      p.vx += dx / distancia * forca;
      p.vy += dy / distancia * forca;
    }
  });

  monta();
  desenha();

  let espera = 0;
  new ResizeObserver(() => {
    clearTimeout(espera);
    espera = setTimeout(() => {
      if (topo.clientWidth === Math.round(largura) && topo.clientHeight === Math.round(altura)) return;
      monta();
      desenha();
    }, 120);
  }).observe(topo);

  // fora da tela não gasta bateria
  new IntersectionObserver(([e]) => {
    rodando = e.isIntersecting && !semMovimento;
    cancelAnimationFrame(quadro);
    anima();
  }).observe(topo);
}
