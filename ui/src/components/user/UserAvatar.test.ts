import { beforeEach, describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import UserAvatar from './UserAvatar.svelte';
import { AppConfig } from '../../config';

describe('UserAvatar component', () => {
  beforeEach(() => {
    (AppConfig as any).FeatureUserAvatarUploads = true;
    (AppConfig as any).AvatarService = 'robohash';
  });

  it('shows the picture a person uploaded, from an address that changes with the picture', () => {
    const { container } = render(UserAvatar, { warriorId: 'abc', avatar: 'upload-17', width: 40 });

    const img = container.querySelector('img') as HTMLImageElement;
    expect(img.getAttribute('src')).toContain('/api/users/abc/avatar?v=upload-17');
    expect(img.getAttribute('width')).toBe('40');
  });

  it('shows the usual avatar for one that was not uploaded', () => {
    const { container } = render(UserAvatar, { warriorId: 'abc', avatar: 'set2' });

    expect(container.querySelector('img')?.getAttribute('src')).toContain('robohash');
  });

  it('shows the usual avatar, not the picture, when uploads are turned off', () => {
    (AppConfig as any).FeatureUserAvatarUploads = false;
    const { container } = render(UserAvatar, { warriorId: 'abc', avatar: 'upload-17' });

    const src = container.querySelector('img')?.getAttribute('src') ?? '';
    expect(src).not.toContain('/api/users/');
    expect(src).not.toContain('upload-17');
  });

  it('prefers a picture from the sign in provider', () => {
    const { container } = render(UserAvatar, {
      warriorId: 'abc',
      avatar: 'upload-17',
      pictureUrl: 'https://example.com/me.png',
    });

    expect(container.querySelector('img')?.getAttribute('src')).toBe('https://example.com/me.png');
  });
});
