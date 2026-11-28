// The emailed link opens in a new tab, so the page to continue to after login is kept in the browser
const key = 'magicLinkTargetPage';

export function saveTargetPage(page: string) {
  try {
    localStorage.setItem(key, page);
  } catch {
    // login still works, it just lands on the fallback page
  }
}

/** Returns and forgets the saved page, only when it is a path within the app */
export function takeTargetPage(pathPrefix: string, fallback: string): string {
  try {
    const page = localStorage.getItem(key);
    localStorage.removeItem(key);
    if (page && page.startsWith(`${pathPrefix}/`) && !page.startsWith('//')) {
      return page;
    }
  } catch {
    // fall through
  }
  return fallback;
}
