# Nexus Voice Accessibility — v1 beta

## Objetivo

Nexus Voice adiciona entrada por voz sem acoplar terminal, agentes ou navegação a um fornecedor
de speech-to-text. A implementação introduzida na beta.3 continua no source candidato da linha v1 e contempla APIs
remotas: **Groq / `whisper-large-v3-turbo`** como primeira opção e
**Cloudflare Workers AI / Whisper** como fallback configurável. xAI/Grok não é
provider padrão.

A presença no código não substitui certificação física de microfone, permissão do SO e providers STT reais no mesmo SHA em cada plataforma.

## Fluxos suportados

### Terminal Voice Input

O microfone do terminal não procura um campo HTML dentro de Codex, Claude, Gemini, Antigravity
ou outra TUI. No computador, depois da transcrição, o Nexus envia o texto pelo mesmo WebSocket de input da
sessão PTY ativa:

```text
microfone -> STT -> transcript -> terminal WebSocket -> PTY stdin -> processo/TUI atual
```

A transcrição **não inclui Enter automaticamente**. Isso permite revisar ou complementar o texto
e evita transformar um erro de STT em execução de shell. O terminal exige lease `CONTROL`.

No [terminal do celular](remote-access.md), ative o recurso opcional de voz,
habilite a entrada no terminal e configure um provedor. Acesse por HTTPS, toque em
**Digitar** e no microfone, permita a captura e toque em **Parar e transcrever**.
Ao alcançar o limite de duração, a gravação também segue para transcrição.
O resultado abre no rascunho **Texto**, guardado localmente por agente. Só
**Inserir** ou **Enviar** encaminha o texto ao programa. O ditado pelo teclado do
aparelho também pode ser usado no editor e segue as configurações do sistema.

Cancelar durante a gravação descarta a captura. Durante a transcrição, cancelar
interrompe a espera e descarta respostas tardias. O áudio já transmitido pode ter
chegado ao provedor. Perder o controle da sessão ou mudar de terminal invalida a
tentativa em andamento.

### Nexus Voice Control

O microfone global usa uma gramática determinística para navegação não destrutiva (projetos,
agentes, terminais, Composer/Work, Missions, Resources, Sessions, Settings e Command Palette).
Fala arbitrária ou comandos destrutivos ficam em `unknown`; esta versão não envia voz global
para um LLM para decidir ações.

## Providers e failover

A configuração fica em **Settings > Accessibility > Voz & Acessibilidade**.

- providers podem ser habilitados, desabilitados e reordenados;
- API keys são gravadas no backend em `voice-secrets.json`, nunca em `localStorage`;
- `voice-settings.json` contém apenas metadados não secretos;
- GET de settings retorna apenas `has_api_key` / `configured`, nunca o segredo;
- variáveis de ambiente continuam possíveis (`GROQ_API_KEY`,
  `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`);
- 429/quota, falhas de autenticação, rede e 5xx podem avançar ao próximo provider;
- 400/413/415 são tratados como problema do request/áudio e **não** são reenviados
  automaticamente para todos os fornecedores;
- a UI mostra somente uso de áudio observado pelo Nexus. Não inventa quota global restante.

O backend impõe limite de upload de 25 MiB e duração configurável de 5 a 120 segundos.

## Transcrição neste computador

Os pacotes Linux (`.deb` e `.rpm`) trazem o `nexus-whisper`, compilado do
[whisper.cpp](https://github.com/ggml-org/whisper.cpp) (MIT) num commit fixo por
`scripts/build-whisper.sh`. O modelo não vem no pacote: em **Configurações >
Voz**, no próprio computador, a pessoa confirma o download do `ggml-small.bin`
(488 MB, revisão e SHA-256 fixos).

- Com o modelo instalado, o áudio não é enviado a nenhum serviço, nem quando a
  transcrição local falha. Remover o modelo volta aos serviços configurados.
- O programa não abre porta de rede: conversa com o Nexus por um socket numa
  pasta que só a própria conta do computador acessa. Inicia quando há ditado,
  usa cerca de 750 MB de memória e encerra após cinco minutos sem uso.
- Anexo de áudio no Chat é guardado como foi enviado; a cópia em WAV serve só
  para a transcrição. Acima de cerca de 13 minutos ele não é transcrito aqui.
- Precisa de processador x86-64 com AVX2.
- Medido em português do Brasil (FLEURS, 30 amostras de fala lida): 6,9% das
  palavras erradas. Não representa ruído nem termos de programação.

## Segurança e privacidade

- voz vem desligada por padrão;
- captura é push-to-talk/click-to-talk, sem microfone continuamente aberto;
- o browser nunca recebe credenciais dos providers;
- áudio só deixa a máquina depois de o usuário iniciar a captura;
- fallback não executa shell e não adiciona Enter;
- erros de provider retornam status tipado sem incluir tokens;
- nenhuma transcript é tratada como evidência de sucesso de Mission.

## Multiplataforma

O frontend usa `navigator.mediaDevices.getUserMedia` + `MediaRecorder` e escolhe o MIME de
acordo com a capacidade real do WebView/browser (`webm/opus`, WebM, Ogg/Opus ou MP4). Não há
dependência de binário Whisper local.

| Superfície | Estratégia |
| --- | --- |
| Browser | APIs Web de captura; permissão do browser |
| Linux Desktop | Wails/WebKitGTK tenta Web capture; se o recurso estiver indisponível, pode usar fallback nativo `pw-record` (PipeWire) ou `arecord` (ALSA), gerando WAV mono/16 kHz |
| Windows Desktop | Wails/WebView2 usa a permissão nativa do WebView2; nenhuma API key fica no WebView |
| macOS Desktop | Wails/WKWebView + `NSMicrophoneUsageDescription` em `Info.plist` e `Info.dev.plist` |

Se `getUserMedia` ou `MediaRecorder` não estiver disponível, o Desktop consulta a capability
`nativeVoiceCapture`. No Linux ela só é anunciada quando `pw-record` ou `arecord` existe no
PATH. Uma recusa de permissão no navegador encerra a tentativa. Se não houver
captura compatível, a interface informa a indisponibilidade ao tocar no botão.

A compilação cross-platform não substitui homologação nativa de microfone: Windows e macOS
precisam passar a campanha same-SHA da linha v1 beta em runners nativos antes de serem anunciados
como certificados. Linux também precisa de um teste de dispositivo real para fechar o gate de
captura, pois CI headless não fornece um microfone físico confiável.

## Arquivos de estado local

```text
<NEXUS_CONFIG_DIR>/
  voice-settings.json   # não secreto
  voice-secrets.json    # 0600/best effort no Windows
  voice-usage.json      # métricas observadas localmente
```

Os arquivos de voz não alteram o schema principal de config e não criam um segundo Capacity
Monitor. Uma integração futura pode publicar health/cost STT no modelo canônico, sem duplicar
a lógica de Capacity.
