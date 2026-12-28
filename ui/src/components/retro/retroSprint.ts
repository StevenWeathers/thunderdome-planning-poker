import type { ApiClient } from '../../types/apiclient';
import type { SprintChoice } from '../../types/sprint';

/** the retro's sprint, undefined when it has none or the user may not see it */
export async function getRetroSprint(xfetch: ApiClient, retroId: string): Promise<SprintChoice | undefined> {
  const { data } = await xfetch(`/api/retros/${retroId}/sprint`).then(res => res.json());

  return data?.id ? data : undefined;
}
