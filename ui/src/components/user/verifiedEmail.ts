import { get } from 'svelte/store';
import { user } from '../../stores';
import { validateUserIsRegistered } from '../../validationUtils';

import type { ApiClient } from '../../types/apiclient';
import type { SessionUser } from '../../types/user';

/**
 * Reads whether the signed in user's email is verified now and keeps it in the user store. What the UI keeps in its
 * cookie goes stale when they verify on another device or tab.
 */
export async function refreshVerifiedEmail(xfetch: ApiClient): Promise<void> {
  const current = get(user);
  if (!current?.id || !validateUserIsRegistered(current)) {
    return;
  }

  try {
    const result = await xfetch(`/api/users/${current.id}`).then(res => res.json());
    const verified = !!result.data?.verified;
    const latest = get(user);

    // they may have signed out or in as someone else while it loaded
    if (latest?.id === current.id && latest.verified !== verified) {
      user.update({ ...latest, verified } as SessionUser);
    }
  } catch {
    // the cookie's answer stands
  }
}
