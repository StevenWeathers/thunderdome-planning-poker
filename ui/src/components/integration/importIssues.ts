import type { ApiClient } from '../../types/apiclient';

/** the most the server imports in one request */
const batchSize = 100;

/** adds stories to a game from issues, which the server fetches with the connection */
export async function importIssues(
  xfetch: ApiClient,
  gameId: string,
  connectionId: string,
  issueKeys: string[],
  includeImages = false,
): Promise<void> {
  for (let i = 0; i < issueKeys.length; i += batchSize) {
    await xfetch(`/api/battles/${gameId}/imports`, {
      body: { connectionId, issueKeys: issueKeys.slice(i, i + batchSize), includeImages },
    });
  }
}
