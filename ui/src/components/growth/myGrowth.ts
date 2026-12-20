/** the pages reached from My Growth, which the user menu shows as part of it */
export const myGrowthPages = [
  'my-growth',
  'private-feedback',
  'shoutouts',
  'one-on-ones',
  'goals',
  'growth',
  'competencies',
  'review-results',
];

/** the page address with the organization chosen on My Growth, so the page opens on the same one */
export const withOrganization = (path: string, organizationId: string) =>
  organizationId ? `${path}?organization=${encodeURIComponent(organizationId)}` : path;

/** the organization the address asks for if the user has it, else the first */
export const organizationFromAddress = (search: string, organizations: { id: string }[]) => {
  const asked = new URLSearchParams(search).get('organization');
  return organizations.find(o => o.id === asked)?.id ?? organizations[0]?.id ?? '';
};
