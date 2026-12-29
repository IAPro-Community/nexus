import i18n from './i18n';

const pt = {
  title: 'Rotinas diárias',
  hint: 'Marque para ativar neste dispositivo. O resumo aparece em Atenção a partir do horário local escolhido, com o HUD aberto. Não envia dados nem executa ações.',
  time: 'Horário local',
  pause: 'Pausar',
  resumeButton: 'Retomar',
  remove: 'Remover rotinas',
  paused: 'Rotinas pausadas',
  failed: 'Não foi possível salvar as preferências.',
  unavailable: 'Aguardando dados atuais do Core.',
  asOf: 'Dados do HUD de {{time}}',
  morning: 'Resumo da manhã',
  pending: 'Pendências',
  agents: 'Sessões aguardando',
  savings: 'Economia de tokens',
  resume: 'Retomada',
  morningText: '{{missions}} missões observadas e {{alerts}} alertas ativos.',
  pendingText: '{{decisions}} decisões de missão e {{waiting}} sessões aguardando resposta.',
  agentsText:
    '{{longWait}} sessões aguardam intervenção há pelo menos 15 minutos. Confira o pedido antes de reiniciar.',
  savingsText:
    'Menor cota restante de {{quota}}. Para economizar, consulte o estado local antes de pedir uma análise ao modelo.',
  unknown: 'Cota indisponível. Use os atalhos locais para consultar o estado sem gastar tokens.',
  resumeText:
    '{{finished}} turnos concluídos sem acompanhamento. Revise as atualizações antes de retomar.',
};
const en: typeof pt = {
  title: 'Daily routines',
  hint: 'Check to enable on this device. Look in Attention after the selected local time while the HUD is open. No data is sent and no actions run.',
  time: 'Local time',
  pause: 'Pause',
  resumeButton: 'Resume',
  remove: 'Remove routines',
  paused: 'Routines paused',
  failed: 'Could not save preferences.',
  unavailable: 'Waiting for current Core data.',
  asOf: 'HUD data from {{time}}',
  morning: 'Morning summary',
  pending: 'Pending items',
  agents: 'Waiting sessions',
  savings: 'Token savings',
  resume: 'Catch up',
  morningText: 'Missions observed — {{missions}}. Active alerts — {{alerts}}.',
  pendingText: 'Mission decisions — {{decisions}}. Sessions awaiting a reply — {{waiting}}.',
  agentsText:
    'Sessions waiting for input for at least 15 minutes — {{longWait}}. Review the request before restarting.',
  savingsText:
    'Lowest remaining quota is {{quota}}. Check local status before requesting model analysis to save tokens.',
  unknown: 'Quota unavailable. Use local shortcuts to check status without spending tokens.',
  resumeText: 'Unattended turns completed — {{finished}}. Review updates before resuming.',
};
const es: typeof pt = {
  title: 'Rutinas diarias',
  hint: 'Marca para activar en este dispositivo. El resumen aparece en Atención a partir de la hora local elegida con el HUD abierto. No envía datos ni ejecuta acciones.',
  time: 'Hora local',
  pause: 'Pausar',
  resumeButton: 'Reanudar',
  remove: 'Eliminar rutinas',
  paused: 'Rutinas en pausa',
  failed: 'No se pudieron guardar las preferencias.',
  unavailable: 'Esperando datos actuales del Core.',
  asOf: 'Datos del HUD de las {{time}}',
  morning: 'Resumen matinal',
  pending: 'Pendientes',
  agents: 'Sesiones en espera',
  savings: 'Ahorro de tokens',
  resume: 'Reanudar trabajo',
  morningText: '{{missions}} misiones observadas y {{alerts}} alertas activas.',
  pendingText: '{{decisions}} decisiones de misión y {{waiting}} sesiones esperando respuesta.',
  agentsText:
    '{{longWait}} sesiones esperan intervención desde hace al menos 15 minutos. Revisa la solicitud antes de reiniciar.',
  savingsText:
    'La cuota mínima restante es del {{quota}}. Para ahorrar, consulta el estado local antes de pedir un análisis al modelo.',
  unknown:
    'Cuota no disponible. Usa los atajos locales para consultar el estado sin gastar tokens.',
  resumeText:
    '{{finished}} turnos completados sin supervisión. Revisa las actualizaciones antes de continuar.',
};
for (const [locale, messages] of Object.entries({ 'pt-BR': pt, en, es }))
  i18n.addResourceBundle(locale, 'nexRoutines', messages);
