import { roadmapOwner, type RoadmapOwnerIds } from '../roadmap/roadmapScope';

import type { SketchboardTarget } from '../../types/sketchboard';

/**
 * Where an owner of diagrams keeps their pictures, under its API path: a project's with its other images, and a team's,
 * department's and organization's under diagram-files.
 */
export const diagramFilesPrefix = (apiPrefix: string) =>
  apiPrefix.startsWith('/api/projects/') ? apiPrefix : `${apiPrefix}/diagram-files`;

/** the project whose diagrams are under the path, empty for another owner */
export const diagramProjectId = (apiPrefix: string) => /^\/api\/projects\/([^/]+)$/.exec(apiPrefix)?.[1] ?? '';

const OWNER =
  /^\/api\/(projects\/[\w-]+|teams\/[\w-]+|organizations\/[\w-]+(\/departments\/[\w-]+)?(\/teams\/[\w-]+)?)$/;

/** whether a path read from somewhere untrusted, as the clipboard is, is one of an owner of diagrams */
export const isDiagramOwnerPath = (path: string) => OWNER.test(path);

/** the page path of an owner's diagrams, from the IDs naming it. The narrowest owner named is the one. */
export const diagramsRoute = (ids: RoadmapOwnerIds) => roadmapOwner(ids).route.replace(/\/roadmaps$/, '/diagrams');

/** the page path of the diagrams of an owner that a diagram can be copied or moved to */
export const diagramTargetRoute = ({ kind, id, departmentId, organizationId }: SketchboardTarget) =>
  diagramsRoute(
    kind === 'team'
      ? { teamId: id, departmentId, organizationId }
      : kind === 'department'
        ? { departmentId: id, organizationId }
        : kind === 'organization'
          ? { organizationId: id }
          : { projectId: id },
  );
