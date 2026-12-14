import { AppConfig, appRoutes } from '../../config';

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

/**
 * whether a page shows an image the app keeps somewhere other than under ownPath, which not everyone who reads the page
 * may be allowed to see
 */
export function hasImagesFromElsewhere(bodyHtml: string, ownPath: string) {
  // parsed apart from the page, so that nothing is loaded
  const images = new DOMParser().parseFromString(bodyHtml, 'text/html').querySelectorAll('img[src]');

  return Array.from(images).some(image => {
    const src = image.getAttribute('src')!;
    return src.startsWith(`${AppConfig.PathPrefix}/api/`) && !src.startsWith(`${AppConfig.PathPrefix}${ownPath}/`);
  });
}
