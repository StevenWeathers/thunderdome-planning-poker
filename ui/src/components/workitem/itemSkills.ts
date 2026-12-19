import { skillLevelName } from '../global/skillLevels';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ItemSkill, ItemSkillHolder } from '../../types/workitem';

export const ITEM_MAX_SKILLS = 10;

/** what a person shares about each needed skill they have or want to learn, the level empty when not given */
export function heldSkills(
  userId: string,
  skills: ItemSkill[],
  holders: ItemSkillHolder[],
  LL: TranslationFunctions,
): { id: string; name: string; level: string }[] {
  return skills.flatMap(skill => {
    const holder = holders.find(entry => entry.userId === userId && entry.skillId === skill.id);
    if (!holder) {
      return [];
    }
    const level = holder.learning ? LL.memberSkillWantsToLearn() : skillLevelName(holder.level, LL);

    return [{ id: skill.id, name: skill.name, level }];
  });
}
