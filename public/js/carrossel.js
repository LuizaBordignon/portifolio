// Carrossel que dá a volta sem fim e gira sozinho. A rolagem é a do próprio
// navegador, então arrastar com o dedo funciona sem código extra.
const INTERVALO = 2.5; // segundos em cada projeto
const INICIO = 0.6; // espera antes do primeiro giro

export function iniciaCarrossel(semMovimento) {
  const trilho = document.querySelector('#trilho');
  const pontos = document.querySelector('.pontos');
  const botaoGirar = document.querySelector('#girar');

  let cartoes = []; // na ordem em que o servidor mandou
  let girando = !semMovimento;
  let naTela = false;
  let parado = 0; // até quando esperar, no relógio do navegador

  const passo = () => trilho.children[1].offsetLeft - trilho.children[0].offsetLeft;
  const atual = () => Math.round(trilho.scrollLeft / passo());
  const limite = () => Math.floor((trilho.scrollWidth - trilho.clientWidth) / passo() + 0.02);
  const espera = segundos => { parado = Math.max(parado, performance.now() + segundos * 1000); };

  // Passa n cartões da frente para o fim (n negativo: do fim para a frente)
  // sem mexer no que está aparecendo.
  function roda(n) {
    const posicao = trilho.scrollLeft - n * passo();
    for (; n > 0; n--) trilho.append(trilho.firstElementChild);
    for (; n < 0; n++) trilho.prepend(trilho.lastElementChild);
    trilho.scrollLeft = posicao;
  }

  function anda(direcao) {
    const destino = atual() + direcao;
    if (destino < 0) roda(-1);
    else if (destino > limite()) roda(Math.max(1, atual()));
    trilho.scrollTo({ left: (atual() + direcao) * passo(), behavior: semMovimento ? 'auto' : 'smooth' });
  }

  function marcaPonto() {
    const i = cartoes.indexOf(trilho.children[atual()]);
    [...pontos.children].forEach((ponto, j) => ponto.classList.toggle('atual', i === j));
  }

  function carrega() {
    cartoes = [...trilho.children];
    pontos.replaceChildren(...cartoes.map(() => document.createElement('i')));
    trilho.scrollLeft = 0;
    marcaPonto();
  }

  function rotula() {
    botaoGirar.setAttribute('aria-label', girando ? 'Pausar o carrossel' : 'Girar o carrossel');
    botaoGirar.classList.toggle('parado', !girando);
  }

  const clique = direcao => () => { espera(5); anda(direcao); };
  document.querySelector('#anterior').addEventListener('click', clique(-1));
  document.querySelector('#proximo').addEventListener('click', clique(1));
  botaoGirar.addEventListener('click', () => {
    girando = !girando;
    parado = 0;
    rotula();
  });
  trilho.addEventListener('keydown', e => {
    const direcao = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
    if (!direcao || e.target !== trilho) return;
    e.preventDefault();
    clique(direcao)();
  });

  trilho.addEventListener('scroll', marcaPonto, { passive: true });
  new ResizeObserver(marcaPonto).observe(trilho);
  // o HTMX trocou os projetos ao escolher um tema
  trilho.addEventListener('htmx:afterSwap', e => {
    if (e.target !== trilho) return; // uma simulação dentro de um cartão também avisa
    espera(5);
    carrega();
  });

  // espera quem está lendo, clicando ou arrastando
  for (const evento of ['pointerdown', 'touchmove']) {
    trilho.addEventListener(evento, () => espera(6), { passive: true });
  }
  // só conta o mouse que se mexeu: parado em cima depois de rolar a página, não segura
  let mouse = '';
  trilho.addEventListener('pointermove', e => {
    const onde = `${e.screenX},${e.screenY}`;
    if (mouse && mouse !== onde) espera(3);
    mouse = onde;
  }, { passive: true });
  document.addEventListener('click', e => {
    const id = e.target.closest?.('a[href^="#"]')?.hash.slice(1);
    if (id && cartoes.some(c => c.id === id)) espera(15);
  });
  new IntersectionObserver(([e]) => {
    if (e.isIntersecting && !naTela) espera(INICIO);
    naTela = e.isIntersecting;
  }, { threshold: 0.3 }).observe(trilho);

  setInterval(() => {
    if (!girando || !naTela || document.hidden || performance.now() < parado) return;
    if (trilho.querySelector(':focus-visible')) return espera(1.5);
    espera(INTERVALO);
    anda(1);
  }, 250);

  carrega();
  rotula();
}
