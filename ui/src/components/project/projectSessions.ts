import type { ApiClient } from '../../types/apiclient';
import type { ProjectTeam } from '../../types/project';

/** the kinds of sessions a project links to, named as in the API's paths */
export type SessionKind = 'poker' | 'retros' | 'storyboards';

export type SessionProject = {
  organizationId?: string;
  departmentId?: string;
  teamId?: string;
};

/** the teams an organization or department project offers when creating a session */
export async function loadSessionTeams(
  xfetch: ApiClient,
  projectPrefix: string,
  project: SessionProject,
): Promise<ProjectTeam[]> {
  if (project.teamId || !(project.organizationId || project.departmentId)) {
    return [];
  }
  const result = await xfetch(`${projectPrefix}/teams`).then(res => res.json());

  return result.data.filter((team: ProjectTeam) => team.canUse);
}
