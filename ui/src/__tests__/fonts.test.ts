import { describe, expect, it } from 'vitest';
import '../fonts.css';

describe('Rajdhani font', () => {
  it.each([
    ['Latin', 'Thunderdome'],
    ['Latin Extended', 'Łő'],
    ['Devanagari', 'थ'],
  ])('is served by the app for %s text', async (_script, text) => {
    const faces = await document.fonts.load('500 16px Rajdhani', text);

    expect(faces.map(face => face.status)).toContain('loaded');
  });
});
