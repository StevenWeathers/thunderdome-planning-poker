// whether a share request was refused because an admin locked public sharing
export async function isShareLocked(error: any): Promise<boolean> {
  try {
    return (await error?.[1]?.json())?.error === 'PUBLIC_LINK_LOCKED';
  } catch {
    return false;
  }
}
