import { get } from 'svelte/store';
import LL, { locale } from '../../i18n/i18n-svelte';
import { AppConfig } from '../../config';
import { apiErrorCode } from '../workitem/itemLookups';
import { formatFileSize, hasAttachmentExtension, attachmentTypeNames } from '../workitem/fileSize';
import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';
import type { UploadedFile } from '../../types/wiki';

/**
 * How a wiki page's editor stores a file, to be linked to from the page. The prefix is the API of whose wiki it is.
 * Failures are reported before being thrown on.
 */
export function wikiFileUploader(
  xfetch: ApiClient,
  notifications: NotificationService,
  prefix: string,
  maxBytes: number,
) {
  return async function upload(file: File): Promise<UploadedFile> {
    // turned down before sending, the server checks both again
    if (!hasAttachmentExtension(file.name)) {
      notifications.danger(get(LL).workItemAttachmentInvalid({ types: attachmentTypeNames }));
      throw new Error('ATTACHMENT_INVALID');
    }
    const tooLarge = () =>
      get(LL).workItemAttachmentTooLarge({ size: formatFileSize(maxBytes, get(locale) as string) });
    if (file.size > maxBytes) {
      notifications.danger(tooLarge());
      throw new Error('ATTACHMENT_TOO_LARGE');
    }

    try {
      // not the file's own type, which a page on another site could send without being asked about
      const result = await xfetch(`${prefix}/wiki/attachments?name=${encodeURIComponent(file.name)}`, {
        method: 'POST',
        body: file,
        headers: { 'content-type': 'application/octet-stream' },
      }).then(res => res.json());

      return {
        url: `${AppConfig.PathPrefix}${prefix}/wiki/attachments/${result.data.id}`,
        name: result.data.name,
      };
    } catch (error) {
      const messages: Record<string, () => string> = {
        ATTACHMENT_INVALID: () => get(LL).workItemAttachmentInvalid({ types: attachmentTypeNames }),
        ATTACHMENT_TOO_LARGE: tooLarge,
        ATTACHMENT_QUOTA_REACHED: () => get(LL).wikiFileQuota(),
      };
      const message = messages[await apiErrorCode(error)];
      notifications.danger(message ? message() : get(LL).workItemAttachmentUploadError());
      throw error;
    }
  };
}
