# Mudança de identidade: NEX-ID-v1 → NEX-ID-v2

**Pedido:** 31/12/2026, pelo dono, na revisão completa do Nex.
**Aprovação:** [NEX-ID-v2](../approval-records/NEX-ID-v2.md).

## Por que mudar

A arte v1 é uma imagem única recortada em camadas. Ela não vira a cabeça, não separa
bem as peças e tem os olhos pintados, o que limita as expressões a achatar o olho.

## O que muda

| | NEX-ID-v1 | NEX-ID-v2 |
| --- | --- | --- |
| Fonte editável | OpenRaster em camadas | Modelo 3D em código |
| No app | Camadas PNG de 1254 px | 79 imagens de poses em um atlas de 683 KB |
| Rosto | Dois olhos pintados | 16 expressões de LED desenhadas pelo app |
| Cabeça | Fixa | Vira para os lados, para cima e para baixo |
| Peças | Presas ao desenho | Cabeça, aletas, corpo e módulos com inércia própria |

## O que não muda

Personagem, silhueta, cores e a contagem de peças. As invariantes do
`identity-lock.json` são as mesmas.

## Antes e depois

[Prancha comparativa](../model-v2/prancha-aprovacao.png).

## Migração

- **Janela nativa:** usa só a arte v2.
- **HUD da página:** removido, junto com o player `rig-v1`.
- **Site público:** continua sem Nex. Os arquivos da v1 ficam no repositório como
  histórico, em `previous_locks`, e saem do pacote do app.

## Como voltar atrás

Reverter os commits desta mudança. Os arquivos da v1 não foram alterados.
