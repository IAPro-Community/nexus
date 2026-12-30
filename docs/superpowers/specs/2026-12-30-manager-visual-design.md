# Manager: novo visual, temas, valores opcionais e gráficos de gestão

Status: aprovado em 30/12/2026 e implementado.

## Intenção
Quem administra as contas precisa ver, sem interpretar números soltos, quais
contas têm folga, qual vai acabar antes do reset, quem usa cada uma e quantas
contas a equipe realmente precisa. Hoje a página `/manager` mostra cartões que
se contradizem e acusa "acabando" em conta com quase toda a cota livre.

O desenho aprovado é o protótipo do Claude Design (versão 2). Esta etapa cobre
o visual, os temas, os valores opcionais e os gráficos.

## Correção do alarme falso
Causa: a previsão aceita 10 minutos de histórico mesmo na janela de 7 dias. Um
pico curto vira "acaba antes do reset", e a conta entra em atenção.

- `PredictPace`: janelas maiores que 24 h exigem pelo menos 12 h de histórico.
  A janela de 5 h continua como está.
- `groupNeedsAttention`: em janelas maiores que 24 h, a previsão só gera atenção
  se o uso estiver à frente do tempo decorrido (`Pace` positivo). Restar 20% ou
  menos continua gerando atenção sempre.
- A regra é do núcleo, então vale também para a CLI e a tela Contas.

Na página, "acima do ritmo" significa uso 10 pontos ou mais à frente do tempo
decorrido, usando o `pace` que o servidor já envia. Cartões, lista e gráficos
usam essa mesma função; nenhum refaz a conta.

## Telas
Menu lateral com as cores do Nexus (`--nx-rail-*`) no lugar dos três botões.

| Área | Conteúdo |
|---|---|
| Visão geral | indicadores clicáveis, ritmo da semana, atenção, sem responsável, concentração do uso, contas por faixa, cota que volta em 7 dias |
| Uso | uso comparado ao tempo (semana e 5 h), contas necessárias (`fleet`), pico por dia, linhas do tempo, tokens, filtros atuais |
| Contas | busca, filtro, ordenação, tabela e edição em drawer |
| Equipes | contas por equipe e provedor, histórico de alterações, relatórios e CSV |
| Valores | só com a opção ligada: valores, renovações e assinaturas manuais |

Nada do que existe hoje é perdido: relatórios, histórico, CSV, metas, conflito de
revisão, aviso de coleta e encerramento de sessão continuam. Os endereços atuais
(`view`, `filter`, `account`) continuam abrindo a tela certa.

Sem dado, o gráfico diz o que falta. Nenhum valor é estimado para preencher.

## Aparência
Botão no cabeçalho abre um `ContextDrawer` com os 20 temas, seguir o sistema,
linhas compactas e "Mostrar valores". Usa o `ThemeProvider` atual; a escolha
fica no navegador de cada pessoa.

## Mostrar valores
Desligado por padrão. Desligado, some a área Valores, os campos de custo e
renovação, a pendência "sem valor" e as colunas de valor do CSV. Salvar uma
alocação com a opção desligada preserva os valores já gravados.

É preferência de exibição, não controle de acesso: a API continua devolvendo os
valores a quem já pode ler o painel.

## Abordagens consideradas
- Só trocar estilos dos painéis atuais: menor, mas mantém os cartões
  contraditórios.
- **Nova estrutura da página reaproveitando dados, modelos e edição (escolhida):**
  entrega o protótipo sem refazer o que já é testado.
- Página nova do zero: duplicaria edição, conflito e relatórios.

Para os valores, foi considerada uma opção no servidor, igual para todos. Ficou
a preferência por navegador, como no protótipo.

## Fora do escopo
- Resets gratuitos e alertas: etapas 2 e 3. Não aparecem no menu até existirem.
- Aba Manager dentro da tela Contas do Nexus: mantém o visual atual.
- API nova, banco e permissões.

## Critérios de aceite
- Conta com 17% usado e 79% da semana decorrida não aparece em atenção, mesmo
  com pico recente; com 60% usado e 47% decorrido, aparece como acima do ritmo.
- Contagens iguais em indicadores, listas e gráficos.
- Trocar tema muda a página na hora e persiste ao recarregar.
- Com valores desligados, nenhum valor aparece na página nem no CSV, e salvar
  não apaga valor gravado.
- Contraste AA de texto nos 20 temas; uso por teclado; funciona em 390 px.
- Textos em PT-BR, EN e ES, e entrada em `featureAnnouncements.ts`.

## A cargo da implementação (decisões minhas)
- Gráficos em HTML, CSS e SVG, sem biblioteca nova.
- As 12 h e os 10 pontos ficam em constantes nomeadas.
- Conta removida do servidor some das telas atuais e fica só no histórico.
