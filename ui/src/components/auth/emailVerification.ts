/** The error code of a refused sign in for an email address that hasn't been verified yet */
export const EMAIL_NOT_VERIFIED = 'EMAIL_NOT_VERIFIED';

/**
 * Whether a failed sign in was refused because the email isn't verified. xfetch rejects with [error, response], and
 * the response's body holds the error code.
 */
export async function isEmailNotVerified(error: any): Promise<boolean> {
  const response = error?.[1];
  if (response?.status !== 403) {
    return false;
  }

  try {
    return (await response.clone().json())?.error === EMAIL_NOT_VERIFIED;
  } catch {
    return false;
  }
}
