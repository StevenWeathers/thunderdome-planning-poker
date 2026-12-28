import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { chimeIfAway, playChime, setVotingSound, votingSoundEnabled } from './votingChime';

const start = vi.fn();
const audio = { state: 'running' };

class FakeAudioContext {
  currentTime = 0;
  destination = {};
  get state() {
    return audio.state;
  }
  resume = () => Promise.resolve();
  createOscillator = () => ({ frequency: { value: 0 }, connect: (node: unknown) => node, start, stop: vi.fn() });
  createGain = () => ({
    gain: { setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
    connect: vi.fn(),
  });
}

describe('voting chime', () => {
  beforeEach(async () => {
    vi.stubGlobal('AudioContext', FakeAudioContext);
    audio.state = 'running';
    localStorage.clear();
    setVotingSound(true);
    await Promise.resolve();
    start.mockClear();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it('is off until chosen', () => {
    localStorage.clear();
    vi.spyOn(document, 'hasFocus').mockReturnValue(false);

    chimeIfAway();

    expect(votingSoundEnabled()).toBe(false);
    expect(start).not.toHaveBeenCalled();
  });

  it('previews the sound when turned on', async () => {
    setVotingSound(true);
    await Promise.resolve();

    expect(start).toHaveBeenCalledTimes(2);
  });

  it('plays only when the window is not focused', () => {
    const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(true);
    chimeIfAway();
    expect(start).not.toHaveBeenCalled();

    focus.mockReturnValue(false);
    chimeIfAway();
    expect(start).toHaveBeenCalledTimes(2);
  });

  it('schedules nothing while the browser keeps audio suspended', () => {
    audio.state = 'suspended';

    playChime();

    expect(start).not.toHaveBeenCalled();
  });
});
