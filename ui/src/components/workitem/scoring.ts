import type { ScoringModelName } from '../../types/workitem';

/** the models, in the order they are offered */
export const scoringModels: ScoringModelName[] = ['rice', 'ice', 'wsjf', 'moscow', 'custom'];

/** what each built in model reads, in the order its inputs are shown */
export const scoringRoles: Record<Exclude<ScoringModelName, 'custom'>, string[]> = {
  rice: ['reach', 'impact', 'confidence', 'effort'],
  ice: ['impact', 'confidence', 'ease'],
  wsjf: ['businessValue', 'timeCriticality', 'riskReduction', 'jobSize'],
  moscow: ['priority'],
};

/** the most fields a custom model weighs, as the server holds it to */
export const scoringMaxInputs = 10;

/** a score as it is read, with up to two decimals */
export const formatScore = (score: number) =>
  new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(score);
