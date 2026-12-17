// Copia o e-mail. A classe "copiado" faz o computador do contato mostrar um coração.
export function iniciaCopiar(botao, texto) {
  const rotulo = botao.querySelector('span');
  const original = rotulo.textContent;
  let espera = 0;
  botao.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(texto);
      rotulo.textContent = 'E-mail copiado';
      botao.classList.add('copiado');
    } catch {
      rotulo.textContent = 'Selecione o e-mail acima';
    }
    clearTimeout(espera);
    espera = setTimeout(() => {
      rotulo.textContent = original;
      botao.classList.remove('copiado');
    }, 2200);
  });
}
