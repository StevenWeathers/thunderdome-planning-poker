// What each kind of element is called.
import type { TranslationFunctions } from '../../i18n/i18n-types';

export function elementKindName(LL: TranslationFunctions, type: string): string {
  const names: Record<string, () => string> = {
    rect: LL.sketchToolRectangle,
    diamond: LL.sketchToolDiamond,
    ellipse: LL.sketchToolEllipse,
    arrow: LL.sketchToolArrow,
    line: LL.sketchToolLine,
    draw: LL.sketchToolDraw,
    text: LL.sketchToolText,
    note: LL.sketchToolNote,
    frame: LL.sketchToolFrame,
    image: LL.sketchWordImage,
  };

  return (names[type] ?? LL.sketchElement)();
}
