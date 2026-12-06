# Instalador NSIS em pastas personalizadas (Windows)

Em uma pasta compartilhada, o NSIS verifica colisões antes de copiar arquivos.
Na desinstalação, arquivos sem registro ou cuja data e tamanho mudaram são
preservados. A entrada do PATH só é removida se foi acrescentada pelo Nexus e a
pasta ficou vazia. Não use o registro como substituto de verificação de assinatura
ou de backup. Instalações NSIS antigas fora da pasta padrão, sem comprovante de
propriedade, requerem revisão manual ou uma reinstalação em pasta nova.

O instalador e o desinstalador NSIS não assumem propriedade de uma instalação feita
pelo PowerShell. Para mudar de método, use o desinstalador original ou uma pasta nova.
