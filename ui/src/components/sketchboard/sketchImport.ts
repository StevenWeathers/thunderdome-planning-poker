// A new board made from a file exported from this or another one.
import { readFile, rehomed, fromFile } from './sketchFile';
import { parts } from './sketchSync';
import { projectImageUploader } from '../workitem/uploadImage';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

/**
 * Makes the board and gives its ID, and whether pictures were left out. An `Error` means the file couldn't be read as
 * a board, anything else is how the API refused it.
 */
export async function importBoard(
  xfetch: ApiClient,
  notifications: NotificationService,
  apiPrefix: string,
  chosen: File,
) {
  const file = readFile(await chosen.text());
  if (!file) throw new Error('INVALID');
  const name = file.name ?? (chosen.name.replace(/\.json$/i, '').slice(0, 100) || 'Sketchboard');
  const made = await xfetch(`${apiPrefix}/sketchboards`, { method: 'POST', body: { name, description: '' } }).then(
    res => res.json(),
  );
  const path = `${apiPrefix}/sketchboards/${made.data.id}`;

  const uploader = projectImageUploader(xfetch, notifications, path);
  const upload = uploader && (async (image: File) => (await uploader(image)).split('/').at(-1)!);
  const elements = await rehomed(file.elements, fromFile(file), upload);
  for (const change of parts({ upsert: elements, remove: [] })) {
    await xfetch(`${path}/elements`, { method: 'PATCH', body: change });
  }
  if (file.background) {
    await xfetch(`${path}/background`, { method: 'PUT', body: { background: file.background } });
  }

  return { id: made.data.id as string, missing: elements.length < file.elements.length };
}
