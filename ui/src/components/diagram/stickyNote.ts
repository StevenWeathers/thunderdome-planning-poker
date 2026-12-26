// The look of a sticky note, which diagrams and sketchboards share so that one reads as the other.

// handwriting where the machine has it, italic either way
export const HAND = 'Caveat, Segoe Print, Bradley Hand, Comic Sans MS, cursive';

// a sticky note is yellow unless another color is chosen
export const sticky: Record<'light' | 'dark', { fill: string; ink: string }> = {
  light: { fill: '#fef08a', ink: '#422006' },
  dark: { fill: '#713f12', ink: '#fef9c3' },
};

export const NOTE_SIZE = { w: 140, h: 120 };
/** a sticky note is never quite straight */
export const NOTE_TILT = -1.5;
