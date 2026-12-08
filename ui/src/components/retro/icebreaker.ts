// how many questions the server accepts, the translations are retroIcebreaker0 up to this many
export const ICEBREAKER_COUNT = 24;

// a random question other than the one shown, so shuffling always shows something new
export function shuffleIcebreaker(current: number, random: () => number = Math.random): number {
  const next = Math.floor(random() * (ICEBREAKER_COUNT - 1));

  return next >= current && current >= 0 ? next + 1 : next;
}

export function icebreakerQuestion(LL: Record<string, () => string>, index: number): string {
  return LL[`retroIcebreaker${index}`]?.() ?? '';
}
