/** the longest branch name offered, short enough for the places that show or cut them */
export const branchNameMaxLength = 50;

/**
 * A branch name for an item that code hosts link back to it by: its key in lower case, then its title in plain
 * letters and digits, as in `td-12-add-votes-to-polls`. Cut at a whole word where it can be.
 */
export function branchName(itemKey: string, title: string): string {
  const key = itemKey
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  const words = title
    .normalize('NFKD')
    // the accents the above leaves behind
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .split(/[^a-z0-9]+/)
    .filter(Boolean);

  let name = key;
  for (const word of words) {
    if (`${name}-${word}`.length > branchNameMaxLength) {
      // a single long word is cut rather than left out, when nothing of the title is in yet
      if (name === key) {
        name = `${name}-${word}`.slice(0, branchNameMaxLength).replace(/-+$/, '');
      }
      break;
    }
    name = `${name}-${word}`;
  }

  return name;
}
