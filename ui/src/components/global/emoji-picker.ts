export type EmojiPickerOption = {
  key: string;
  value: string;
  label: string;
};

export type EmojiPickerItem = EmojiPickerOption & {
  count: number;
  /** shown when pointing at the emoji, such as who reacted with it */
  title?: string;
  disabled?: boolean;
  pickerDisabled?: boolean;
  selected?: boolean;
};

/** reactions to praise, without the critical ones */
export const SHOUTOUT_REACTION_OPTIONS: EmojiPickerOption[] = [
  { key: 'clap', value: '👏', label: 'clap' },
  { key: 'hooray', value: '🎉', label: 'hooray' },
  { key: 'heart', value: '❤️', label: 'heart' },
  { key: 'thumbsup', value: '👍', label: 'thumbs up' },
  { key: 'rocket', value: '🚀', label: 'rocket' },
  { key: 'fire', value: '🔥', label: 'fire' },
  { key: 'laugh', value: '😄', label: 'laugh' },
];

export const DEVELOPER_REACTION_OPTIONS: EmojiPickerOption[] = [
  { key: 'rocket', value: '🚀', label: 'rocket' },
  { key: 'fire', value: '🔥', label: 'fire' },
  { key: 'thumbsdown', value: '👎', label: 'thumbs down' },
  { key: 'thumbsup', value: '👍', label: 'thumbs up' },
  { key: 'laugh', value: '😄', label: 'laugh' },
  { key: 'hooray', value: '🎉', label: 'hooray' },
  { key: 'confused', value: '😕', label: 'confused' },
  { key: 'heart', value: '❤️', label: 'heart' },
  { key: 'eyes', value: '👀', label: 'eyes' },
];
