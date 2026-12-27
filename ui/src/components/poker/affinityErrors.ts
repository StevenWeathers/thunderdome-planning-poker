import type { TranslationFunctions } from '../../i18n/i18n-types';

// holding a card is renewed while it is dragged, so a refused hold isn't reported, the move that follows is
const affinityEvents = [
  'move_card',
  'affinity_phase',
  'affinity_confirm',
  'affinity_style',
  'affinity_pass',
  'affinity_skip',
  'affinity_vote',
  'affinity_vote_column',
];

/** why the server rejected something done on the board, nothing for events that aren't the board's */
export function affinityErrorMessage(LL: TranslationFunctions, event: string, code: string): string {
  if (!affinityEvents.includes(event)) {
    return '';
  }
  switch (code) {
    case 'VOTE_OPEN':
      return LL.affinityErrorVoteOpen();
    case 'NOT_YOUR_TURN':
      return LL.affinityErrorNotYourTurn();
    case 'CARD_HELD':
      return LL.affinityErrorHeld();
    case 'SPECTATOR_CANNOT_MOVE':
      return LL.affinityErrorSpectator();
    case 'ONLY_FACILITATOR_CAN_MOVE':
      return LL.affinityErrorFacilitatorOnly();
    case 'INVALID_COLUMN':
      return LL.affinityErrorColumn();
    case 'INVALID_VOTING_PHASE':
      return LL.affinityErrorPhase();
    case 'STORY_NOT_FOUND':
      return LL.affinityErrorStory();
    default:
      return LL.affinityErrorUnknown();
  }
}
