const storageKey = 'pokerVotingSound';

// browsers limit how many a page may open, so there is only ever one
let context: AudioContext | undefined;

export const votingSoundEnabled = () => localStorage.getItem(storageKey) === 'on';

// browsers keep audio silent until the person has interacted with the page
export const unlockChime = (): Promise<void> => {
  context ??= new AudioContext();
  return context.state === 'running' ? Promise.resolve() : context.resume();
};

export const playChime = () => {
  // notes scheduled while suspended would sound later, at the next click
  if (context?.state !== 'running') {
    return;
  }
  const start = context.currentTime;
  // a rising fifth, E5 then B5, each fading out like a struck bell
  [659.25, 987.77].forEach((frequency, i) => {
    const at = start + i * 0.15;
    const note = context!.createOscillator();
    const volume = context!.createGain();
    note.frequency.value = frequency;
    volume.gain.setValueAtTime(0.0001, at);
    volume.gain.exponentialRampToValueAtTime(0.15, at + 0.01);
    volume.gain.exponentialRampToValueAtTime(0.0001, at + 0.8);
    note.connect(volume).connect(context!.destination);
    note.start(at);
    note.stop(at + 0.8);
  });
};

export const setVotingSound = (enabled: boolean) => {
  localStorage.setItem(storageKey, enabled ? 'on' : 'off');
  if (enabled) {
    // a preview, so they know what to listen for
    unlockChime().then(playChime);
  }
};

// only for people who are doing something else, those watching the game can see the result
export const chimeIfAway = () => {
  if (votingSoundEnabled() && (document.hidden || !document.hasFocus())) {
    playChime();
  }
};
