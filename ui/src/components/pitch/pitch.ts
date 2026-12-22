import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ItemPitch, PitchAppetite, PitchState, WorkItem } from '../../types/workitem';

/** the states in the order pitches go through them */
export const pitchStates: PitchState[] = ['shaping', 'ready', 'notBet', 'bet'];

export const pitchStateName = (LL: TranslationFunctions, state: string) =>
  ({
    shaping: () => LL.pitchShaping(),
    ready: () => LL.pitchReady(),
    notBet: () => LL.pitchNotBet(),
    bet: () => LL.pitchBet(),
  })[state as PitchState]?.() ?? state;

export const pitchAppetiteName = (LL: TranslationFunctions, appetite: string) =>
  ({
    small: () => LL.pitchAppetiteSmall(),
    big: () => LL.pitchAppetiteBig(),
  })[appetite as Exclude<PitchAppetite, ''>]?.() ?? LL.pitchAppetiteNone();

/** whether there is anything beside the problem that is still worth showing with pitches turned off */
export const hasPitchText = (pitch: ItemPitch | undefined) =>
  !!pitch && [pitch.solution, pitch.rabbitHoles, pitch.noGos].some(text => text !== '');

/** the pitches among the items, by state */
export const pitchesByState = (items: WorkItem[]) =>
  pitchStates.map(state => ({ state, pitches: items.filter(item => item.pitch?.state === state) }));
