import { alertToScreenReader, setAriaStrings } from 'svelte-dnd-action';
import type { TranslationFunctions } from '../../i18n/i18n-types';

/** gives the announcements of dragging, which the library words in English, the language of the page */
export function localizeDndAria(LL: TranslationFunctions) {
  setAriaStrings({
    dragStarted: ({ itemLabel, zoneLabel, canMoveBetweenZones }) =>
      canMoveBetweenZones
        ? LL.storyboardDndDragStartedBetween({ item: itemLabel, zone: zoneLabel })
        : LL.storyboardDndDragStarted({ item: itemLabel, zone: zoneLabel }),
    movedToPosition: ({ itemLabel, zoneLabel, position }) =>
      LL.storyboardDndMovedToPosition({ item: itemLabel, zone: zoneLabel, position }),
    movedToZoneEnd: ({ itemLabel, zoneLabel }) => LL.storyboardDndMovedToEnd({ item: itemLabel, zone: zoneLabel }),
    movedToZoneStart: ({ itemLabel, zoneLabel }) => LL.storyboardDndMovedToStart({ item: itemLabel, zone: zoneLabel }),
    dropped: ({ itemLabel }) => LL.storyboardDndDropped({ item: itemLabel }),
    zoneActiveInstruction: () => LL.storyboardDndZoneActive(),
    zoneDragDisabledInstruction: LL.storyboardDndZoneDisabled(),
  });
}

/** says where a story was put when it was moved without dragging, which a screen reader has no other way to know */
export function announceStoryMove(text: string) {
  alertToScreenReader(text);
}
