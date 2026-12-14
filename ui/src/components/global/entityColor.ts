import { labelColorClasses } from '../workitem/labelColors';

/** the classes that fill a project key tag or an entity tile with one of the label colors, gray when unknown */
export const entityColorClasses = (color?: string): string => labelColorClasses[color ?? ''] ?? labelColorClasses.gray;

/** the letters a tile shows for a name: the first of its first two words, or the first two of a single word */
export function initialsOf(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) {
    return '?';
  }

  const letters =
    words.length > 1 ? words.slice(0, 2).map(word => Array.from(word)[0]) : Array.from(words[0]).slice(0, 2);

  return letters.join('').toLocaleUpperCase();
}

/**
 * The address a logo is read from, empty when there is none. The version changes with each logo, so that a browser
 * doesn't show one that was replaced.
 */
export const logoSrc = (apiPath: string, logoVersion?: number): string =>
  logoVersion ? `${apiPath}/logo?v=${logoVersion}` : '';

/** the largest logo file the server takes */
export const LOGO_MAX_BYTES = 2 * 1024 * 1024;
