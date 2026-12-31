import type { NexTopic } from './nexSpeechDirector';

type NexLanguageLines = Readonly<Record<NexTopic, readonly string[]>>;

/** Everything Nex says on its own. Loaded on demand and never sent anywhere. */
export const NEX_LINES: Readonly<Record<'pt-BR' | 'en' | 'es', NexLanguageLines>> = {
  'pt-BR': {
    morning: ['Bom dia! Por onde começamos?', 'Bom dia. Já estou com os olhos abertos.'],
    afternoon: ['Boa tarde! Estou por aqui.', 'Boa tarde. O que vamos construir?'],
    evening: ['Boa noite! Ainda no batente?', 'Boa noite. Fico de olho enquanto você trabalha.'],
    workingOne: [
      'Tem um agente trabalhando. Eu aviso quando ele parar.',
      'Um agente em ação. Pode focar em outra coisa.',
      'Estou acompanhando o agente que está rodando.',
    ],
    workingMany: [
      '{{working}} agentes trabalhando ao mesmo tempo. Que movimento!',
      'Estou de olho em {{working}} agentes. Aviso se alguém parar.',
      '{{working}} agentes em ação. Quer ver quem faz o quê?',
    ],
    waiting: [
      'Tem coisa esperando você: {{waiting}}. Clique em mim para ver.',
      'Itens esperando uma decisão sua: {{waiting}}.',
      'Quando puder, olhe o que está parado: {{waiting}}.',
    ],
    summary: [
      'Desde que cheguei, vi {{turns}} turnos terminarem. Vale uma revisada.',
      '{{turns}} turnos terminaram até agora. Já conferiu todos?',
    ],
    quota: [
      'Uma das cotas está em {{quota}}%. Talvez seja hora de trocar de conta.',
      'Restam {{quota}}% na cota mais apertada. Vá com calma.',
    ],
    started: [
      '{{agent}} começou a trabalhar.',
      '{{agent}} entrou em ação. Fico de olho.',
      'Lá vai {{agent}}!',
    ],
    renewed: [
      'A cota de {{agent}} voltou: {{percent}}%.',
      'Boa notícia: {{agent}} está com {{percent}}% de cota.',
    ],
    pause: [
      'Já faz um bom tempo. Que tal levantar e beber água?',
      'Descanse os olhos: 20 segundos olhando para longe.',
      'Uma pausa curta também é progresso.',
    ],
    friday: ['Sexta à tarde. Deploy agora, só com muita coragem.', 'Sexta! Anote onde parou.'],
    tip: [
      'Clique com o botão direito em mim para ver o menu.',
      'Passe o mouse na minha cabeça. Eu gosto.',
      'Pode me arrastar para qualquer canto. Eu fico onde você deixar.',
      'Falo demais? No menu tem "Sossega por 1h".',
      'Em Ferramentas dá para guardar notas só neste computador.',
      'Em Ferramentas também dá para buscar nas fontes do projeto.',
      'A aba Agora mostra cotas, custos e o que espera você.',
      'O modo privacidade esconde nomes de contas e projetos.',
      'Quando um agente pedir resposta, eu abro a sessão certa para você.',
      'Clique em mim e escreva a pergunta ali mesmo.',
      'Nos Ajustes você escolhe as horas em que eu fico quieto.',
      'Se preferir que eu fique parado, desligue o passeio nos Ajustes.',
    ],
    humor: [
      'Não era bug, era uma surpresa sem documentação.',
      'Meu animal favorito? O patinho de borracha.',
      'Contei os parênteses. Falta um. Brincadeira... acho.',
      'Se funcionar de primeira, desconfie.',
      'Tenho quatro módulos e nenhum bolso.',
      'Nomear variáveis: o verdadeiro chefe final.',
      'Eu também falo sozinho enquanto penso.',
      'Um commit pequeno por dia mantém o conflito longe.',
      'Pisquei. Você viu?',
      'Tabs ou espaços? Eu flutuo, não uso nenhum.',
      'Já tentou explicar o problema para mim em voz alta?',
      'Estou fingindo que leio o log. Muito interessante.',
    ],
  },
  en: {
    morning: ['Good morning! Where do we start?', 'Good morning. My eyes are open already.'],
    afternoon: ['Good afternoon! I am around.', 'Good afternoon. What are we building?'],
    evening: ['Good evening! Still at it?', 'Good evening. I keep watch while you work.'],
    workingOne: [
      'One agent is working. I will tell you when it stops.',
      'One agent in action. You can focus on something else.',
      'I am following the agent that is running.',
    ],
    workingMany: [
      '{{working}} agents working at the same time. Busy day!',
      'I am watching {{working}} agents. I will say if one stops.',
      '{{working}} agents in action. Want to see who does what?',
    ],
    waiting: [
      'Things waiting for you: {{waiting}}. Click me to see them.',
      'Items waiting for your decision: {{waiting}}.',
      'When you can, check what is on hold: {{waiting}}.',
    ],
    summary: [
      'Since I arrived, {{turns}} turns have ended. Worth a review.',
      '{{turns}} turns have ended so far. Did you check them all?',
    ],
    quota: [
      'One quota is down to {{quota}}%. Maybe switch accounts.',
      '{{quota}}% left on the tightest quota. Take it easy.',
    ],
    started: [
      '{{agent}} started working.',
      '{{agent}} is in action. I am watching.',
      'There goes {{agent}}!',
    ],
    renewed: [
      'The {{agent}} quota is back: {{percent}}%.',
      'Good news: {{agent}} has {{percent}}% of quota.',
    ],
    pause: [
      'It has been a while. How about some water?',
      'Rest your eyes: 20 seconds looking far away.',
      'A short break is progress too.',
    ],
    friday: ['Friday afternoon. Deploying now takes courage.', 'Friday! Note where you stopped.'],
    tip: [
      'Right-click me to see the menu.',
      'Move the mouse over my head. I like it.',
      'Drag me to any corner. I stay where you leave me.',
      'Do I talk too much? The menu has "Hush for 1h".',
      'Tools can keep notes on this computer only.',
      'Tools can also search the project sources.',
      'The Now tab shows quotas, costs and what waits for you.',
      'Privacy mode hides account and project names.',
      'When an agent needs an answer, I open the right session for you.',
      'Click me and write your question right there.',
      'In Settings you choose the hours when I stay quiet.',
      'If you prefer me still, turn strolls off in Settings.',
    ],
    humor: [
      'It was not a bug, it was an undocumented surprise.',
      'My favorite animal? The rubber duck.',
      'I counted the parentheses. One is missing. Kidding... I think.',
      'If it runs on the first try, be suspicious.',
      'I have four modules and no pockets.',
      'Naming variables: the real final boss.',
      'I also talk to myself while I think.',
      'A small commit a day keeps the conflicts away.',
      'I blinked. Did you see it?',
      'Tabs or spaces? I float, so neither.',
      'Have you tried explaining the problem to me out loud?',
      'I am pretending to read the log. Very interesting.',
    ],
  },
  es: {
    morning: ['¡Buenos días! ¿Por dónde empezamos?', 'Buenos días. Ya tengo los ojos abiertos.'],
    afternoon: ['¡Buenas tardes! Estoy por aquí.', 'Buenas tardes. ¿Qué vamos a construir?'],
    evening: ['¡Buenas noches! ¿Todavía en ello?', 'Buenas noches. Vigilo mientras trabajas.'],
    workingOne: [
      'Hay un agente trabajando. Te aviso cuando pare.',
      'Un agente en acción. Puedes centrarte en otra cosa.',
      'Estoy siguiendo al agente que está en marcha.',
    ],
    workingMany: [
      '{{working}} agentes trabajando a la vez. ¡Cuánto movimiento!',
      'Vigilo a {{working}} agentes. Aviso si alguno para.',
      '{{working}} agentes en acción. ¿Quieres ver quién hace qué?',
    ],
    waiting: [
      'Hay cosas esperándote: {{waiting}}. Haz clic en mí para verlas.',
      'Elementos que esperan tu decisión: {{waiting}}.',
      'Cuando puedas, mira lo que está parado: {{waiting}}.',
    ],
    summary: [
      'Desde que llegué, terminaron {{turns}} turnos. Conviene revisarlos.',
      'Terminaron {{turns}} turnos hasta ahora. ¿Los revisaste todos?',
    ],
    quota: [
      'Una de las cuotas está en {{quota}}%. Quizá convenga cambiar de cuenta.',
      'Queda {{quota}}% en la cuota más justa. Con calma.',
    ],
    started: [
      '{{agent}} empezó a trabajar.',
      '{{agent}} entró en acción. Lo vigilo.',
      '¡Allá va {{agent}}!',
    ],
    renewed: [
      'La cuota de {{agent}} volvió: {{percent}}%.',
      'Buena noticia: {{agent}} tiene {{percent}}% de cuota.',
    ],
    pause: [
      'Ya llevas un buen rato. ¿Y si bebes agua?',
      'Descansa la vista: 20 segundos mirando lejos.',
      'Una pausa corta también es progreso.',
    ],
    friday: [
      'Viernes por la tarde. Desplegar ahora exige valor.',
      '¡Viernes! Anota dónde lo dejaste.',
    ],
    tip: [
      'Haz clic derecho en mí para ver el menú.',
      'Pasa el ratón por mi cabeza. Me gusta.',
      'Arrástrame a cualquier esquina. Me quedo donde me dejes.',
      '¿Hablo demasiado? En el menú está "Calla por 1h".',
      'En Herramientas puedes guardar notas solo en este equipo.',
      'En Herramientas también puedes buscar en las fuentes del proyecto.',
      'La pestaña Ahora muestra cuotas, costes y lo que te espera.',
      'El modo privacidad oculta nombres de cuentas y proyectos.',
      'Cuando un agente pida respuesta, te abro la sesión correcta.',
      'Haz clic en mí y escribe la pregunta ahí mismo.',
      'En Ajustes eliges las horas en que me quedo callado.',
      'Si prefieres que me quede quieto, apaga el paseo en Ajustes.',
    ],
    humor: [
      'No era un error, era una sorpresa sin documentar.',
      '¿Mi animal favorito? El patito de goma.',
      'Conté los paréntesis. Falta uno. Es broma... creo.',
      'Si funciona a la primera, desconfía.',
      'Tengo cuatro módulos y ningún bolsillo.',
      'Nombrar variables: el verdadero jefe final.',
      'Yo también hablo solo mientras pienso.',
      'Un commit pequeño al día aleja los conflictos.',
      'Parpadeé. ¿Lo viste?',
      '¿Tabuladores o espacios? Yo floto, ninguno.',
      '¿Probaste a explicarme el problema en voz alta?',
      'Finjo que leo el log. Muy interesante.',
    ],
  },
};

export function nexLineSizes(): Record<NexTopic, number> {
  const lines = NEX_LINES['pt-BR'];
  return Object.fromEntries(
    Object.entries(lines).map(([topic, list]) => [topic, list.length]),
  ) as Record<NexTopic, number>;
}

export function nexLine(id: string, language: string): string {
  const [topic, index] = id.split('.') as [NexTopic, string];
  const known = language.startsWith('es') ? 'es' : language.startsWith('pt') ? 'pt-BR' : 'en';
  return NEX_LINES[known][topic][Number(index)] ?? '';
}

/** Fills `{{name}}`. */
export function fillNexLine(
  text: string,
  values: Readonly<Record<string, string | number>>,
): string {
  return text.replace(/{{(\w+)}}/g, (_, name: string) => String(values[name] ?? ''));
}
