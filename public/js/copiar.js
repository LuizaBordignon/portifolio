export function iniciaCopiar(botao, texto) {
  const original = botao.textContent;
  botao.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(texto);
      botao.textContent = 'E-mail copiado';
    } catch {
      botao.textContent = 'Selecione o e-mail acima';
    }
    setTimeout(() => { botao.textContent = original; }, 2200);
  });
}
