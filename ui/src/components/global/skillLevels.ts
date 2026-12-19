import type { TranslationFunctions } from '../../i18n/i18n-types';

export const SKILL_LEVELS = ['beginner', 'intermediate', 'advanced', 'expert'] as const;

/** the name of a member skill level, empty when none is given */
export function skillLevelName(level: string, LL: TranslationFunctions): string {
  const names: Record<string, () => string> = {
    beginner: LL.skillLevelBeginner,
    intermediate: LL.skillLevelIntermediate,
    advanced: LL.skillLevelAdvanced,
    expert: LL.skillLevelExpert,
  };

  return names[level]?.() ?? '';
}
