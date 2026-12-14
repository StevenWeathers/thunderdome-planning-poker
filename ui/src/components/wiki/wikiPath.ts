import { appRoutes } from '../../config';

/** the IDs of a wiki's owner and of what is above it, those it doesn't have being empty */
export type WikiOwnerIds = {
  projectId?: string;
  teamId?: string;
  departmentId?: string;
  organizationId?: string;
};

/** where a wiki page is in the app, for what is shown away from its wiki */
export function wikiPagePath({ projectId, teamId, departmentId, organizationId }: WikiOwnerIds, pageId: string) {
  if (projectId) {
    return `${appRoutes.projects}/${projectId}/wiki/${pageId}`;
  }
  const department = departmentId ? `/department/${departmentId}` : '';
  const organization = organizationId ? `${appRoutes.organization}/${organizationId}${department}` : '';
  const team = teamId ? (organization ? `${organization}/team/` : `${appRoutes.team}/`) + teamId : '';

  return `${team || organization}/wiki/${pageId}`;
}
