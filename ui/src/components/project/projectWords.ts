import { derived, writable } from 'svelte/store';

import LL from '../../i18n/i18n-svelte';

import type { TranslationFunctions } from '../../i18n/i18n-types';

/** the words a project with cycles says differently, each with a translation of the same key under cycles */
export const cycleKeys = [
  'bettingSprintLabel',
  'bettingNoSprints',
  'pitchInCycleError',
  'cooldownLengthHint',
  'projectActiveSprint',
  'projectNoActiveSprint',
  'projectExportDescription',
  'boardSettingsHideDoneHint',
  'boardSettingsBacklogStatusesHint',
  'timelineNone',
  'workItemSprint',
  'sprintsNone',
  'sprintUnfinishedLeave',
  'sprintDeleteConfirmUnplanned',
  'sprintDropRefusedUnplanned',
  'bettingNoSprintsUnplanned',
  'boardSettingsBacklogStatusesHintUnplanned',
  'sprintChildrenRemoveUnplanned',
  'sprintCreate',
  'sprintEdit',
  'sprintStart',
  'sprintComplete',
  'sprintsCompleted',
  'sprintEmpty',
  'sprintDropSubItems',
  'sprintDropRefused',
  'sprintDeleteConfirm',
  'sprintFilter',
  'sprintAll',
  'sprintNone',
  'sprintSaved',
  'sprintDeleted',
  'sprintStarted',
  'sprintCompletedMessage',
  'sprintItemsUpdated',
  'sprintError',
  'sprintSaveError',
  'sprintExists',
  'sprintItemsError',
  'sprintClosedError',
  'sprintOtherActive',
  'sprintTeamFilter',
  'sprintReopened',
  'sprintBoardShow',
  'sprintNoItems',
  'sprintNotFound',
  'retroSprintLabel',
  'retroSprintNone',
  'retroSprintClear',
  'retroSprintLoadError',
  'retroSprintSaveError',
  'sprintRetrosNone',
  'sprintCapacityError',
  'sprintCapacityNoDates',
  'sprintCapacityHolidays',
  'wikiItemsCurrentSprint',
  'projectFeatureSprints',
  'projectTemplateSaveHint',
  'reportTotal',
  'reportNoVelocity',
  'reportAverage',
  'sprintCapacityCeremoniesApplied',
  'sprintCapacityCeremoniesNotApplied',
  'ceremonySubtractCapacity',
  'ceremonySubtractCapacityHelp',
  'workItemTableNoSprint',
  'projectImportSprintsReleases',
  'projectImportSprints',
  'projectImportFindingSprintsNotStarted',
  'projectImportPreviewGroups',
  'definitionReadyHint',
  'definitionReadyRule',
  'projectWebhooksDescription',
  'projectWebhookEventSprintStarted',
  'projectWebhookEventSprintCompleted',
  'workItemMoveSummary',
  'techDebtPerSprint',
  'techDebtNoSprints',
] as const satisfies readonly (keyof TranslationFunctions['cycles'] & keyof TranslationFunctions)[];

const replaced: ReadonlySet<PropertyKey> = new Set(cycleKeys);

// whether each project page shown has cycles on, the latest one deciding: a page can appear before the last one goes
const claims = writable<{ on: boolean }[]>([]);

/** lets a project page say whether its project calls sprints cycles, until it releases the claim */
export function claimCycleWording() {
  const claim = { on: false };
  claims.update(all => [...all, claim]);

  return {
    set(on: boolean) {
      claim.on = on;
      claims.update(all => all);
    },
    release() {
      claims.update(all => all.filter(other => other !== claim));
    },
  };
}

/** the translations as LL, saying cycle for sprint on the pages of a project that has cycles on */
export const PL = derived([LL, claims], ([$LL, $claims]) => {
  if (!$claims.at(-1)?.on) {
    return $LL;
  }

  return new Proxy($LL, {
    get: (target, key) =>
      replaced.has(key) ? target.cycles[key as (typeof cycleKeys)[number]] : target[key as keyof TranslationFunctions],
  });
});
