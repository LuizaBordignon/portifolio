// Colunas de código que rolam devagar, com linhas sendo digitadas e uma luz
// em volta do cursor. Cada coluna é pintada uma vez só; depois a imagem desliza.
const ARQUIVOS = ['systemos-e-tarefas', 'cidadeativa', 'biblioteca', 'contas-e-kubernetes'];
const FONTE = '14px ui-monospace, SFMono-Regular, Menlo, Consolas, monospace';
const LINHA = 21;
const COLUNA = 450;
const LUZ = 190;
const CORAL = '#ff6250';

// grupos: comentário, texto, palavra reservada, número, chamada de função, resto
const PARTES = /(\/\/.*$|^\s*#.*$)|('[^']*'|"[^"]*"|`[^`]*`?)|\b(const|let|return|if|async|await|throw|new|export|class|constructor|function|public|private|var|null|this|use|implements|int|string|void|true|false)\b|\b(\d+)\b|([A-Za-z_$]\w*(?=\())|(\w+|\s+|[^\w\s])/g;
const CORES = ['#8ba5dc', '#f3c64e', CORAL, '#f3c64e', '#6db9ff', '#d6e2ff'];

async function le(nome) {
  try {
    const r = await fetch(`/codigo/${nome}.txt`);
    return r.ok ? (await r.text()).trimEnd().split('\n').concat('') : null;
  } catch {
    return null;
  }
}

export async function criaFundo(semMovimento) {
  const textos = (await Promise.all(ARQUIVOS.map(le))).filter(Boolean); // sem código, fica só o nome
  const luz = document.createElement('canvas');
  const ctxLuz = luz.getContext('2d');
  let colunas = [], largura = 0, altura = 0, densidade = 1;

  function pinta(linhas, w) {
    const imagem = document.createElement('canvas');
    const c = imagem.getContext('2d');
    imagem.width = w * densidade;
    imagem.height = linhas.length * LINHA * densidade;
    c.scale(densidade, densidade);
    c.font = FONTE;
    c.textBaseline = 'middle';
    const letra = c.measureText('m').width;
    linhas.forEach((linha, i) => {
      let x = 20;
      for (const parte of linha.matchAll(PARTES)) {
        c.fillStyle = CORES[parte.slice(1).findIndex(g => g !== undefined)];
        c.fillText(parte[0], x, (i + 0.5) * LINHA);
        x += parte[0].length * letra;
      }
    });
    return { imagem, letra };
  }

  function monta(w, h, d) {
    [largura, altura, densidade] = [w, h, d];
    luz.width = luz.height = LUZ * 2 * d;
    const n = textos.length ? Math.ceil(w / COLUNA) : 0;
    colunas = Array.from({ length: n }, (_, i) => {
      const linhas = textos[i % textos.length];
      return {
        ...pinta(linhas, w / n), linhas,
        x: i * w / n, largura: w / n, altura: linhas.length * LINHA,
        rolagem: i * 137, velocidade: i % 2 ? 0.16 : 0.26,
        digitando: -1, letras: 0,
      };
    });
  }

  function cobre(ctx, dx, dy, h) {
    for (const c of colunas) {
      for (let y = -c.rolagem; y < h + dy; y += c.altura) {
        ctx.drawImage(c.imagem, c.x - dx, y - dy, c.largura, c.altura);
      }
    }
  }

  // deixa o código mais fraco atrás do nome
  function apagaCentro(ctx) {
    ctx.save();
    ctx.globalCompositeOperation = 'destination-out';
    ctx.translate(largura / 2, altura / 2);
    // na tela estreita o nome vai de ponta a ponta, então apaga a largura toda
    ctx.scale(largura < 560 ? largura * 1.1 : Math.max(largura * 0.56, 260), altura * (largura < 560 ? 0.42 : 0.3));
    const v = ctx.createRadialGradient(0, 0, 0, 0, 0, 1);
    v.addColorStop(0, '#000000e6');
    v.addColorStop(0.6, '#000000b8');
    v.addColorStop(1, '#0000');
    ctx.fillStyle = v;
    ctx.fillRect(-1, -1, 2, 2);
    ctx.restore();
  }

  function digita(ctx, c) {
    const posicao = i => ((i * LINHA - c.rolagem) % c.altura + c.altura) % c.altura;
    const linha = c.linhas[c.digitando] ?? '';
    const y = posicao(c.digitando);
    const acabou = c.letras > linha.length + 70 || y > altura || (y > altura * 0.26 && y < altura * 0.78);
    if (c.digitando < 0 || acabou) {
      c.digitando = -1;
      const i = Math.random() * c.linhas.length | 0;
      const novo = posicao(i);
      const longeDoNome = novo < altura - 40 && (novo < altura * 0.22 || novo > altura * 0.8);
      if (c.linhas[i].trim().length > 12 && longeDoNome) {
        c.digitando = i;
        c.letras = c.linhas[i].search(/\S/);
      }
      return;
    }
    c.letras += 0.45;
    const ate = Math.min(c.largura, 20 + Math.min(c.letras, linha.length) * c.letra);
    ctx.drawImage(c.imagem, 0, c.digitando * LINHA * densidade, ate * densidade, LINHA * densidade, c.x, y, ate, LINHA);
    const piscando = c.letras < linha.length || (c.letras / 9 | 0) % 2;
    if (ate < c.largura - 10 && piscando) {
      ctx.fillStyle = CORAL;
      ctx.fillRect(c.x + ate + 2, y + 2, 8, LINHA - 4);
    }
  }

  function ilumina(ctx, { x, y }) {
    ctxLuz.setTransform(densidade, 0, 0, densidade, 0, 0);
    ctxLuz.globalCompositeOperation = 'source-over';
    ctxLuz.clearRect(0, 0, LUZ * 2, LUZ * 2);
    cobre(ctxLuz, x - LUZ, y - LUZ, LUZ * 2);
    ctxLuz.globalCompositeOperation = 'destination-in';
    const v = ctxLuz.createRadialGradient(LUZ, LUZ, 0, LUZ, LUZ, LUZ);
    v.addColorStop(0, '#000');
    v.addColorStop(1, '#0000');
    ctxLuz.fillStyle = v;
    ctxLuz.fillRect(0, 0, LUZ * 2, LUZ * 2);
    ctx.drawImage(luz, x - LUZ, y - LUZ, LUZ * 2, LUZ * 2);
  }

  function desenha(ctx, cursor) {
    ctx.setTransform(densidade, 0, 0, densidade, 0, 0);
    ctx.clearRect(0, 0, largura, altura);
    ctx.globalAlpha = 0.3;
    cobre(ctx, 0, 0, altura);
    ctx.globalAlpha = 1;
    apagaCentro(ctx);
    for (const c of colunas) {
      if (!semMovimento) c.rolagem = (c.rolagem + c.velocidade) % c.altura;
      digita(ctx, c);
    }
    if (cursor) ilumina(ctx, cursor);
  }

  return { monta, desenha };
}
