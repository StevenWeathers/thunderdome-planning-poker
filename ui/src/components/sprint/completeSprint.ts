import type { ApiClient } from '../../types/apiclient';
import type { SprintCompletion, SprintDropItem } from '../../types/sprint';

/** completes a sprint, answering with the items that were meant to be dropped but couldn't be */
export async function completeSprint(
  xfetch: ApiClient,
  sprintUrl: string,
  completion: SprintCompletion,
): Promise<SprintDropItem[]> {
  const response = await xfetch(`${sprintUrl}/complete`, { method: 'POST', body: completion });
  // there is only something to read when something was to be dropped
  const result = await response.json().catch(() => null);
  return result?.data?.notDropped ?? [];
}
