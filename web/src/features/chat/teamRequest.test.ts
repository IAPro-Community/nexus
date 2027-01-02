import { describe, expect, it } from 'vitest';
import { isTeamRequest } from './chatTurns';

describe('a team is proposed only when it is asked for', () => {
  it('when the words ask for one', () => {
    for (const text of [
      'Quero uma equipe para revisar os testes',
      'Monte um time de agentes para analisar o erro 502',
      'Peça a outro agente para revisar a análise',
      'Peça a alguém para analisar os testes e a outro para revisar a análise.',
      'Use a team to review this change',
      'Orquestre agentes para investigar e testar isso',
      'Quiero un equipo para revisar las pruebas',
    ]) {
      expect(isTeamRequest(text), text).toBe(true);
    }
  });

  it('never because a word happens to be in the question', () => {
    for (const text of [
      'Explique como nossa equipe testa o deploy',
      'How does the team review pull requests?',
      'Resuma o que a equipe pesquisou ontem',
      'Documente o fluxo de orquestração dos testes',
      'Trabalho com um time que implementa em Go; o que acha?',
      'Os colaboradores podem revisar este módulo?',
      'Explique o que é um teste unitário.',
    ]) {
      expect(isTeamRequest(text), text).toBe(false);
    }
  });
});
