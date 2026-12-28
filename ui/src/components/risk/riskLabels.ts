import { appRoutes } from '../../config';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { Risk, RiskBand, RiskResponse, RiskSource } from '../../types/risk';

export const ratings = [1, 2, 3, 4, 5];

export const riskResponses: RiskResponse[] = ['avoid', 'mitigate', 'transfer', 'accept'];

export function likelihoodLabel(LL: TranslationFunctions, rating: number): string {
  return [LL.riskLikelihood1, LL.riskLikelihood2, LL.riskLikelihood3, LL.riskLikelihood4, LL.riskLikelihood5][
    rating - 1
  ]?.();
}

export function impactLabel(LL: TranslationFunctions, rating: number): string {
  return [LL.riskImpact1, LL.riskImpact2, LL.riskImpact3, LL.riskImpact4, LL.riskImpact5][rating - 1]?.();
}

export function responseLabel(LL: TranslationFunctions, response: RiskResponse): string {
  const labels = {
    '': LL.riskResponseNone,
    avoid: LL.riskResponseAvoid,
    mitigate: LL.riskResponseMitigate,
    transfer: LL.riskResponseTransfer,
    accept: LL.riskResponseAccept,
  };

  return labels[response]();
}

export function bandLabel(LL: TranslationFunctions, band: RiskBand): string {
  return { low: LL.riskBandLow, medium: LL.riskBandMedium, high: LL.riskBandHigh }[band]();
}

/** the band of a score, as the server works it out */
export function scoreBand(score: number): RiskBand {
  if (score >= 15) {
    return 'high';
  }

  return score >= 5 ? 'medium' : 'low';
}

export const bandClasses: Record<RiskBand, string> = {
  low: 'bg-green-100 text-green-900 dark:bg-green-900 dark:text-green-100',
  medium: 'bg-amber-100 text-amber-900 dark:bg-amber-800 dark:text-amber-100',
  high: 'bg-red-200 text-red-900 dark:bg-red-900 dark:text-red-100',
};

/** whether no one with access owns the risk */
export const needsOwner = (risk: Risk): boolean => !risk.ownerId || !risk.ownerHasAccess;

/** the page of a risk in the register it belongs to */
export function riskPath(risk: Pick<Risk, 'id' | 'source'>): string {
  const { kind, id, organizationId, departmentId } = risk.source;
  const organization = organizationId ? `${appRoutes.organization}/${organizationId}` : '';
  const owner = {
    organization: `${appRoutes.organization}/${id}`,
    department: `${organization}/department/${id}`,
    team: organizationId
      ? `${organization}${departmentId ? `/department/${departmentId}` : ''}/team/${id}`
      : `${appRoutes.team}/${id}`,
    project: `${appRoutes.projects}/${id}`,
  }[kind];

  return `${owner}/risks/${risk.id}`;
}

/** the API path of what a risk is registered in */
export function riskSourcePrefix(risk: Risk): string {
  return sourcePrefix(risk.source);
}

/** the API path of an organization, department, team or project */
export function sourcePrefix({ kind, id, organizationId }: RiskSource): string {
  const prefixes = {
    organization: `/api/organizations/${id}`,
    department: `/api/organizations/${organizationId}/departments/${id}`,
    team: `/api/teams/${id}`,
    project: `/api/projects/${id}`,
  };

  return prefixes[kind];
}
