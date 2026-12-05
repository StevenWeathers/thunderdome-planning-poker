import { PathPrefix } from '../../config';

// The date in the names of the product previews in public/img/previews, made by e2e/screenshots. Change it after
// capturing a new set.
export const previewStamp = '20261205';

export interface Shot {
  // the preview's name without date or theme, such as poker_game
  name: string;
  alt: string;
}

export function previewSources(name: string) {
  const base = `${PathPrefix}/img/previews/${name}_${previewStamp}`;
  return { light: `${base}_light.png`, dark: `${base}_dark.png` };
}
