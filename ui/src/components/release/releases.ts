import type { Release } from '../../types/release';

export const formatReleaseDate = (date: string) => new Date(date).toLocaleDateString(undefined, { timeZone: 'UTC' });

const today = () => {
  const now = new Date();

  return new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
};

export const isOverdue = (release: Release) =>
  !release.releasedAt && release.targetDate !== '' && release.targetDate < today();

/** those an item can be put in: the upcoming ones, along with the one it is already in */
export const offeredReleases = (releases: Release[], current: string | null | undefined) =>
  releases.filter(release => !release.releasedAt || release.id === current);
