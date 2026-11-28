import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

/** Maps a login endpoint's response data to the user kept by the UI */
export function toSessionUser(data: any) {
  const u = data.user;

  return {
    id: u.id,
    name: u.name,
    email: u.email,
    rank: u.rank,
    locale: u.locale,
    verified: u.verified,
    notificationsEnabled: u.notificationsEnabled,
    subscribed: data.subscribed,
  } as SessionUser;
}

/** Stores the logged in user and applies their theme */
export function startSession(sessionUser: SessionUser, theme: string) {
  user.create(sessionUser);
  if (theme !== 'auto') {
    localStorage.setItem('theme', theme);
  } else {
    localStorage.removeItem('theme');
  }
  (window as any).setTheme();
}
