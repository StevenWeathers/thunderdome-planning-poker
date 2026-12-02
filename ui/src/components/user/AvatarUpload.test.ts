import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import AvatarUpload from './AvatarUpload.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

const createNotifications = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

const ok = (data: any) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const picture = (name = 'me.png', type = 'image/png') => new File([new Uint8Array([1, 2, 3])], name, { type });

describe('AvatarUpload component', () => {
  beforeEach(() => {
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED', subscribed: true } as any);
    (AppConfig as any).FeatureUserAvatarUploads = true;
    (AppConfig as any).SubscriptionsEnabled = false;
  });

  it('offers an upload to someone with no picture, and no removal', async () => {
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'robohash',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    await expect.element(page.getByTestId('avatar-upload-button')).toHaveTextContent('Upload a picture');
    expect(container.querySelector('[data-testid="avatar-remove-button"]')).toBeNull();
  });

  it('offers a replacement and a removal when a picture is uploaded', async () => {
    render(AvatarUpload, {
      userId: 'me',
      avatar: 'upload-1',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    await expect.element(page.getByTestId('avatar-upload-button')).toHaveTextContent('Replace picture');
    await expect.element(page.getByTestId('avatar-remove-button')).toBeVisible();
  });

  it('renders when the profile has no avatar yet', async () => {
    render(AvatarUpload, { userId: 'me', avatar: undefined, notifications: createNotifications(), xfetch: vi.fn() });

    await expect.element(page.getByTestId('avatar-upload-button')).toHaveTextContent('Upload a picture');
  });

  it('shows nothing when uploads are turned off and there is no picture to remove', () => {
    (AppConfig as any).FeatureUserAvatarUploads = false;
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'robohash',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    expect(container.querySelector('[data-testid="avatar-upload"]')).toBeNull();
  });

  it('still lets a picture be removed when uploads are turned off', async () => {
    (AppConfig as any).FeatureUserAvatarUploads = false;
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'upload-1',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    await expect.element(page.getByTestId('avatar-remove-button')).toBeVisible();
    expect(container.querySelector('[data-testid="avatar-upload-button"]')).toBeNull();
  });

  it('asks for a subscription when subscriptions are on and the person has none', async () => {
    (AppConfig as any).SubscriptionsEnabled = true;
    user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED', subscribed: false } as any);
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'robohash',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    await expect.element(page.getByText('Use your own picture as your avatar.')).toBeVisible();
    expect(container.querySelector('[data-testid="avatar-upload-button"]')).toBeNull();
  });

  it('offers nothing to a guest', () => {
    user.create({ id: 'me', name: 'Sam', rank: 'GUEST' } as any);
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'robohash',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    expect(container.querySelector('[data-testid="avatar-upload"]')).toBeNull();
  });

  it('only lets an admin take away the picture of someone else', async () => {
    user.create({ id: 'admin', name: 'Ada', rank: 'ADMIN' } as any);
    const { container } = render(AvatarUpload, {
      userId: 'someone-else',
      avatar: 'upload-1',
      notifications: createNotifications(),
      xfetch: vi.fn(),
    });

    await expect.element(page.getByTestId('avatar-remove-button')).toBeVisible();
    expect(container.querySelector('[data-testid="avatar-upload-button"]')).toBeNull();
  });

  it('uploads the picture chosen and uses the avatar the server returns', async () => {
    const xfetch = vi.fn().mockReturnValue(ok({ avatar: 'upload-2' }));
    const notifications = createNotifications();
    let avatar = 'robohash';
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar,
      notifications,
      xfetch,
    });

    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    const transfer = new DataTransfer();
    // not a picture the browser can draw, so it is sent as it is
    transfer.items.add(picture('me.svg', 'image/svg+xml'));
    input.files = transfer.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Your avatar was updated.'));
    expect(xfetch).toHaveBeenCalledWith('/api/users/me/avatar', expect.objectContaining({ method: 'POST' }));
    // the header shows the new avatar too
    let current: any;
    user.subscribe(u => (current = u))();
    expect(current.avatar).toBe('upload-2');
    expect(avatar).toBe('robohash');
  });

  it('says why a picture was refused', async () => {
    const response = { json: () => Promise.resolve({ error: 'IMAGE_INVALID' }) };
    const xfetch = vi.fn().mockRejectedValue([new Error('bad request'), response]);
    const notifications = createNotifications();
    const { container } = render(AvatarUpload, {
      userId: 'me',
      avatar: 'robohash',
      notifications,
      xfetch,
    });

    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    const transfer = new DataTransfer();
    transfer.items.add(picture('me.svg', 'image/svg+xml'));
    input.files = transfer.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('Only PNG, JPEG, GIF and WebP pictures can be used.'),
    );
  });

  it('removes the picture after it is confirmed', async () => {
    const xfetch = vi.fn().mockReturnValue(ok({ avatar: 'robohash' }));
    const notifications = createNotifications();
    render(AvatarUpload, {
      userId: 'me',
      avatar: 'upload-1',
      notifications,
      xfetch,
    });

    await page.getByTestId('avatar-remove-button').click();
    expect(xfetch).not.toHaveBeenCalled();
    await page.getByRole('button', { name: 'Remove picture' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/me/avatar', { method: 'DELETE' }));
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The uploaded picture was removed.'));
  });
});
