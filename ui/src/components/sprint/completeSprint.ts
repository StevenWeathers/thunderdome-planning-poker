import type { ApiClient } from '../../types/apiclient';
import type { SprintCompletion, SprintDropItem } from '../../types/sprint';

/** completes a sprint, answering with the items that were meant to be dropped but couldn't be */
export async function completeSprint(
  xfetch: ApiClient,
  sprintUrl: string,
  completion: SprintCompletion,
): Promise<SprintDropItem[]> {
  const response = await xfetch(`${sprintUrl}/complete`, { method: 'POST', body: completion });
  if (completion.unfinished !== 'drop') {
    return [];
  }
  const result = await response.json();
  return result.data?.notDropped ?? [];
}
