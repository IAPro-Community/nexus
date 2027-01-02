# Resets gratuitos por conta

Em **Contas → Resets e oportunidades**, use **Consultar todas** ou **Consultar** na conta desejada. A consulta só lê os dados. O painel separa os benefícios disponíveis da renovação natural dos limites e dos créditos pagos. Uma leitura incompleta, uma sessão sem verificação e um saldo zero têm estados distintos.

## Conectar a sessão web

1. Use o controlador local do Nexus. Consulte uma conta Claude ou Codex habilitada para execução e com identidade conhecida.
2. Escolha **Abrir janela privada** na linha dessa conta. Confira o nome do perfil e siga o link para o site oficial. Faça login e conclua as verificações solicitadas pelo provedor.
3. Feche a janela e escolha **Consultar** nessa conta. Confira se o Nexus conseguiu verificar a sessão. Para trocar o login ou sair, abra a mesma janela e use a opção do próprio site.

A janela privada usa um perfil persistente de navegador separado por identidade e geração da conta. O login permanece neste computador. O Nexus não importa cookies do navegador pessoal e não pede senhas ou códigos. Um novo vínculo de identidade exige outro perfil. Durante o login, o monitor não controla a janela aberta.

O acesso nativo tem prioridade. Quando o provedor exige o site, o Nexus pode consultar o perfil salvo em uma visita isolada à página de uso. Para o Claude, a organização também precisa corresponder. O Nexus interrompe o fluxo se faltar evidência da identidade, houver verificação humana, a oferta estiver ambígua ou houver indicação de cobrança. Se o site só mostrar um botão de oferta gratuita, o painel registra uma oportunidade por vez. Uma alteração no site pode exigir validação manual.

## Usar ou automatizar

- Para uso manual, simule uma conta, uma seleção ou todas as elegíveis. Confira os perfis, os limites e o vencimento. A confirmação vale por três minutos, apenas uma vez, e permite no máximo um resgate por conta. O Nexus recusa mudanças de identidade, saldo, uso e política após a prévia.
- Em **Configurações → Monitor de capacidade**, ative o monitor e escolha as permissões em **Resets automáticos**. A automação vem desativada. O Claude exige autorização própria inclusive para a confirmação manual no painel. O resgate automático pelo navegador exige ainda a permissão específica da web.
- Em **Contas**, exclua os perfis que devem ficar fora da automação. Uma identidade repetida é contabilizada uma vez. Perfis desativados ou somente de monitoramento não podem resgatar.
- Com automação autorizada e uma tarefa bloqueada por esgotamento confirmado, o Nexus pode usar o benefício imediatamente após o aviso. O resgate por si só não reexecuta a tarefa anterior.
- Para aproveitar benefícios prestes a vencer, mantenha o Nexus com monitoramento em segundo plano ativo. O monitor verifica as contas em ciclos de pelo menos 15 minutos. Na última hora, pode agendar o uso se uma janela coberta tiver uso de pelo menos 75% e renovação natural posterior ao vencimento. É preciso conseguir emitir o aviso com pelo menos cinco minutos para cancelar. Sem vencimento conhecido, essa regra não se aplica.

Quando o resultado fica incerto, o Nexus bloqueia outra tentativa nessa identidade. Consulte novamente e confira o provedor. O histórico mostra as confirmações e o resumo mensal. O uso recuperado é a maior queda de utilização observada entre as janelas cobertas por cada resgate, em pontos percentuais.

## Terminal

```sh
nexus resets list --json
nexus resets refresh --all --json
nexus resets redeem codex:trabalho --dry-run --json
nexus resets redeem --all --dry-run --json
nexus resets redeem --apply TOKEN
nexus resets cancel claude:trabalho
nexus resets history --json
```

Para uma prévia específica do Claude, `--allow-claude-once` aceita apenas perfis Claude nomeados junto com `--dry-run`. Essa autorização se limita à confirmação daquela prévia. Guarde o token de confirmação em privado.

## Testes locais

O comando `node web/scripts/test-reset-browser.mjs` verifica os controles da página em um contexto isolado do Chromium com respostas locais. O comando `node web/scripts/e2e-resets.mjs` usa doze perfis fictícios, o controlador local e ofertas simuladas. Nenhum desses testes comprova o resgate real nos provedores.
