// the backgrounds a board or diagram can be given, each with a light and a dark kind
import type { CanvasColor } from '../../types/sketchboard';

export const canvasColors: Record<'light' | 'dark', Record<CanvasColor, string>> = {
  light: { '': '#ffffff', gray: '#e2e5ea', blue: '#eaf3ff', yellow: '#fdf8dc', pink: '#fdeef5' },
  dark: { '': '#1f2937', gray: '#374151', blue: '#1a2540', yellow: '#2b2716', pink: '#2e1c28' },
};
