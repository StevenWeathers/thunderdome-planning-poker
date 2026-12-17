// Signing in with Google, OIDC or an organization's SSO comes back to the landing page, so the app being connected is
// kept in the browser to return to
const key = 'pendingAppAuthorization';
// as long as the server keeps a request
const ttl = 10 * 60 * 1000;

export function savePendingAuthorization(requestId: string) {
  try {
    localStorage.setItem(key, JSON.stringify({ requestId, expires: Date.now() + ttl }));
  } catch {
    // signing in still works, the app has to be connected again
  }
}

/** Returns and forgets the request waiting on a sign in */
export function takePendingAuthorization(): string | null {
  try {
    const saved = JSON.parse(localStorage.getItem(key) || 'null');
    localStorage.removeItem(key);
    if (saved && saved.expires > Date.now() && /^[0-9a-f-]{36}$/i.test(saved.requestId)) {
      return saved.requestId;
    }
  } catch {
    // fall through
  }
  return null;
}
