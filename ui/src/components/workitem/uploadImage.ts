import { get } from 'svelte/store';
import LL from '../../i18n/i18n-svelte';
import { AppConfig } from '../../config';
import { prepareImage } from '../forms/prepareImage';
import { apiErrorCode } from './itemLookups';
import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

// the largest image the server takes
const IMAGE_MAX_BYTES = 5 * 1024 * 1024;

/**
 * How a rich text editor stores an image in a project, or undefined when uploads are turned off. Failures are
 * reported before being thrown on. The images of a wiki are kept apart from a project's work items', and the wiki may
 * be a team's, department's or organization's, whose API the prefix then names.
 */
export function projectImageUploader(
  xfetch: ApiClient,
  notifications: NotificationService,
  projectPrefix: string,
  collection: 'images' | 'wiki/files' = 'images',
) {
  if (!AppConfig.FeatureProjectImageUploads) {
    return undefined;
  }

  return async function upload(original: File): Promise<string> {
    try {
      // shrunk first, so a large photo is not refused for its size
      const file = await prepareImage(original);
      if (file.size > IMAGE_MAX_BYTES) {
        notifications.danger(get(LL).workItemImageTooLarge());
        throw new Error('IMAGE_TOO_LARGE');
      }
      const result = await xfetch(`${projectPrefix}/${collection}`, { method: 'POST', body: file }).then(res =>
        res.json(),
      );

      return `${AppConfig.PathPrefix}${projectPrefix}/${collection}/${result.data.id}`;
    } catch (error) {
      if (!(error instanceof Error)) {
        const messages: Record<string, () => string> = {
          IMAGE_TOO_LARGE: get(LL).workItemImageTooLarge,
          IMAGE_INVALID: get(LL).workItemImageInvalid,
          IMAGE_DIMENSIONS_TOO_LARGE: get(LL).workItemImageDimensions,
          IMAGE_QUOTA_REACHED: get(LL).workItemImageQuota,
        };
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : get(LL).workItemImageError());
      }
      throw error;
    }
  };
}
