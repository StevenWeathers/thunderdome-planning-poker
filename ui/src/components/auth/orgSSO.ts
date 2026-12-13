/** The error code of a sign in refused because an organization requires its own SSO for the account */
export const SSO_REQUIRED = 'SSO_REQUIRED';

/**
 * The error code a failed request was refused with, read from a copy of the response so other checks can still read
 * it. xfetch rejects with [error, response].
 */
export async function errorCode(error: any): Promise<string> {
  const response: Response | undefined = error?.[1];
  if (!response || typeof response.clone !== 'function') {
    return '';
  }

  try {
    return (await response.clone().json())?.error ?? '';
  } catch {
    return '';
  }
}

/** Whether a failed sign in was refused because the account must sign in through its organization's SSO */
export async function isSSORequired(error: any): Promise<boolean> {
  return error?.[1]?.status === 403 && (await errorCode(error)) === SSO_REQUIRED;
}

/** The outcome an organization SSO sign in came back to the login page with, from its query string */
export function loginOutcome(search: string): 'failed' | 'account_exists' | 'required' | 'confirm' | '' {
  const params = new URLSearchParams(search);
  if (params.get('sso') === 'confirm') {
    return 'confirm';
  }
  const outcome = params.get('ssoError');
  if (outcome === 'failed' || outcome === 'account_exists' || outcome === 'required') {
    return outcome;
  }

  return '';
}

/**
 * Whether a refused password sign in was given a link pass instead, to link the account to the SSO its organization
 * requires: 'mfa' when its two-factor passcode is needed first, 'link' when it can link now, '' otherwise
 */
export async function linkPassOffered(error: any): Promise<'link' | 'mfa' | ''> {
  if (error?.[1]?.status !== 403) {
    return '';
  }
  const code = await errorCode(error);
  if (code === 'SSO_LINK_MFA_REQUIRED') {
    return 'mfa';
  }
  if (code === 'SSO_LINK_REQUIRED') {
    return 'link';
  }

  return '';
}
