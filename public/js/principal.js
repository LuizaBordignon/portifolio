// O HTMX cuida de tudo que vem do servidor. Aqui fica só o que precisa rodar
// no navegador: a animação do nome, o carrossel e o botão de copiar.
import { iniciaCarrossel } from './carrossel.js';
import { iniciaCopiar } from './copiar.js';
import { iniciaNome } from './nome.js';

const semMovimento = matchMedia('(prefers-reduced-motion: reduce)').matches;
if (semMovimento) htmx.config.scrollBehavior = 'auto';

iniciaNome(document.querySelector('.topo'), semMovimento);
iniciaCarrossel(semMovimento);
iniciaCopiar(document.querySelector('#copiar'), 'luizabordignonmoro@gmail.com');
