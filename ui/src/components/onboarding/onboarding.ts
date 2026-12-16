import { roadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';

/** the limits the server has */
export const maxSteps = 50;
export const maxName = 100;
export const maxDescription = 1000;
export const maxStepText = 255;
export const maxStepLink = 2048;
export const maxDueDays = 365;

/** where the onboarding of an owner is, in the app and the API */
export function onboardingLocation(ids: RoadmapOwnerIds) {
  const { apiPrefix, route, kind } = roadmapOwner(ids);

  return { kind, api: `${apiPrefix}/onboarding`, path: route.replace(/roadmaps$/, 'onboarding') };
}

/** where a team's onboarding is, from the team a checklist is of */
export function teamOnboardingPath(teamId: string, organizationId?: string, departmentId?: string) {
  return onboardingLocation({
    teamId,
    organizationId: organizationId || undefined,
    departmentId: departmentId || undefined,
  }).path;
}

/** the day a YYYY-MM-DD date is, as the reader writes it */
export function dayLabel(day: string, locale: string) {
  const [year, month, date] = day.split('-').map(Number);

  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }).format(new Date(year, month - 1, date));
}

/** the API path of a checklist's team, which any of its members can use */
export const teamApi = (teamId: string) => `/api/teams/${teamId}`;
