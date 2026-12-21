// whether a share request was refused because an admin locked public sharing
export async function isShareLocked(error: unknown): Promise<boolean> {
  try {
    // xfetch rejects with [error, response]
    return (await (error as [Error, Response?] | undefined)?.[1]?.json())?.error === 'PUBLIC_LINK_LOCKED';
  } catch {
    return false;
  }
}
