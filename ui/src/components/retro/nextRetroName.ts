// the name offered for the retro after this one: a trailing number counts up, anything else gets a 2
export function nextRetroName(name: string): string {
  const trimmed = name.trim();
  const match = /^(.*?)(\d+)$/.exec(trimmed);
  if (match) {
    return `${match[1]}${Number(match[2]) + 1}`;
  }

  return `${trimmed} 2`;
}
