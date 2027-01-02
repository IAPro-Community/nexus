# Nexus Remote Connect — Deploy Configuration (Cloudflare Registry)

Este diretório concentra os templates de configuração de implantação do
**Nexus Remote Connect** (movidos para fora do repositório público MIT
`IAPro-SDK` conforme decisão D4 da auditoria arquitetural de 2026-12-28).

## Governança

- O pacote genérico de registry Worker permanece em `IAPro-SDK/services/remote-registry`.
- Identificadores reais de conta Cloudflare, KV namespace IDs, domínios de
  produção e chaves privadas do Nexus **não** pertencem ao SDK nem devem ser
  commitados com segredos em código público.
- Forneça os valores reais apenas via variáveis/secrets de CI/CD ou cópia local
  não versionada de `wrangler.example.toml` -> `wrangler.toml`.

## Arquivos

- [wrangler.example.toml](wrangler.example.toml): template para deploy do Worker registry do Nexus.
- [nexus-connect.example.json](nexus-connect.example.json): template de descoberta/endpoint do produto Nexus.
