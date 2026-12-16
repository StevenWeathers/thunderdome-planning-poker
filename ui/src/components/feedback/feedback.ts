import type { FeedbackStatus } from '../../types/feedback';

const voterKey = 'thunderdome-feedback-voter';
const emailKey = 'thunderdome-feedback-email';

/** the ID this browser votes by, made once. Without it nobody could be counted who hasn't signed in. */
export function voterId(): string {
  try {
    let id = localStorage.getItem(voterKey);
    if (!id) {
      id = crypto.randomUUID();
      localStorage.setItem(voterKey, id);
    }
    return id;
  } catch {
    // storage that is off still lets a visit vote, once
    return crypto.randomUUID();
  }
}

/** the address the person gave to be told of what happens to what they posted or voted for */
export function savedEmail(): string {
  try {
    return localStorage.getItem(emailKey) ?? '';
  } catch {
    return '';
  }
}

export function saveEmail(email: string) {
  try {
    if (email) {
      localStorage.setItem(emailKey, email);
    } else {
      localStorage.removeItem(emailKey);
    }
  } catch {
    // not being able to remember it only means asking again
  }
}

/** the classes of a status badge, which are the same in the portal and for the admins */
export function statusClasses(status: FeedbackStatus): string {
  switch (status) {
    case 'planned':
      return 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200';
    case 'in_progress':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200';
    case 'shipped':
      return 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200';
    case 'declined':
      return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200';
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200';
  }
}
