# Modelo 3D do Nex (NEX-ID-v2)

Fonte editável do robô. Não faz parte do app: só gera as imagens que ele usa.

| Arquivo | Para que serve |
| --- | --- |
| `src/nexModel.ts` | Forma, materiais e peças |
| `src/face.ts` | Rosto usado na imagem grande |
| `src/scene.ts` | Luz e câmera |
| `src/sprites.ts` | Gera as poses e o mapa delas |
| `nex-hero.png` | Imagem de referência, 1024 px |
| `prancha-aprovacao.png` | Comparação aprovada pelo dono |

## Gerar de novo

```bash
cd docs/design/nex/model-v2
npm install
npm run render              # grava em web/public/nex/v2 e atualiza nex-hero.png
npm run render -- /tmp/nex  # grava as poses em outra pasta
```

O navegador do Playwright de `web/` precisa estar instalado.

**Cuidado:** qualquer mudança aqui altera a identidade aprovada. Siga
[IDENTITY_GOVERNANCE.md](../IDENTITY_GOVERNANCE.md): nova versão, comparação e
aprovação do dono. `node scripts/verify-nex-identity-lock.mjs` acusa a diferença.

## Por que não rodar o 3D direto no app

No WebKit do Linux o 3D ao vivo gastou processador demais para algo que fica o dia
todo na tela. Com as poses prontas, o app só desenha imagens.
