<script lang="ts">
  import { projectImageUploader } from '../workitem/uploadImage';
  import HollowButton from '../global/HollowButton.svelte';
  import { diagramFilesPrefix } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // Makes a diagram from a file exported from one.
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    onDone: (diagramId: string) => void;
  }

  let { xfetch, notifications, apiPrefix, onDone }: Props = $props();

  let chooser = $state<HTMLInputElement>();
  let busy = $state(false);

  /** an image of a file as one that can be uploaded */
  function imageFile(source: unknown) {
    const found = typeof source === 'string' && /^data:(image\/(?:png|jpeg|gif|webp));base64,(.*)$/.exec(source);
    if (!found) return null;
    try {
      return new File([Uint8Array.from(atob(found[2]), c => c.charCodeAt(0))], 'image', { type: found[1] });
    } catch {
      return null;
    }
  }

  /** uploads the file's pictures into the project and points its shapes at them */
  async function bringImages(body: any) {
    const { images, ...file } = body;
    const nodes = file.data?.nodes;
    if (!Array.isArray(nodes) || !nodes.some((node: any) => node?.image)) return file;
    const upload = projectImageUploader(xfetch, notifications, diagramFilesPrefix(apiPrefix));
    if (!upload) notifications.danger($LL.diagramImagesOff());
    const uploaded = new Map<string, string | undefined>();
    for (const node of nodes) {
      const picture = upload && imageFile(images?.[node?.image]);
      if (!picture || uploaded.has(node.image)) continue;
      // the uploader says what was wrong with one it couldn't take
      uploaded.set(node.image, await upload!(picture).then(url => url.split('/').pop()).catch(() => undefined));
    }

    return {
      ...file,
      data: {
        ...file.data,
        // an image already in this project is kept, the server dropping any that isn't
        nodes: nodes.map((node: any) =>
          node?.image ? { ...node, image: uploaded.get(node.image) ?? (images?.[node.image] ? '' : node.image) } : node,
        ),
      },
    };
  }

  /** what the server, or reading the file, said is wrong with it */
  async function reason(error: any): Promise<string> {
    if (error?.[1]?.status === 409) return $LL.diagramLimit();
    if (error?.[1]?.status === 413) return $LL.diagramFileTooLarge();
    const said: string =
      (await error?.[1]
        ?.json()
        .then((body: any) => body.error)
        .catch(() => '')) ?? '';
    if (said === 'DIAGRAM_FILE_NEWER') return $LL.diagramFileNewer();
    if (said === 'DIAGRAM_FILE_UNREADABLE') return $LL.diagramFileUnreadable();
    if (said.startsWith('DIAGRAM_INVALID')) {
      return $LL.diagramFileInvalid({ detail: said.slice('DIAGRAM_INVALID: '.length) });
    }

    return $LL.diagramSaveError();
  }

  async function load(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    // so that the same file can be chosen again once it is corrected
    input.value = '';
    if (!file) return;
    busy = true;
    try {
      let body: any;
      try {
        body = JSON.parse(await file.text());
      } catch {
        notifications.danger($LL.diagramFileUnreadable());
        return;
      }
      const response = await xfetch(`${apiPrefix}/diagram-import`, { body: await bringImages(body) });
      onDone((await response.json()).data.id);
    } catch (error) {
      notifications.danger(await reason(error));
    } finally {
      busy = false;
    }
  }
</script>

<HollowButton onClick={() => chooser?.click()} disabled={busy} testid="diagram-json-open">
  {$LL.diagramJsonImport()}
</HollowButton>
<input
  bind:this={chooser}
  type="file"
  accept=".json,application/json"
  class="hidden"
  aria-label={$LL.diagramJsonImport()}
  data-testid="diagram-json-file"
  onchange={load}
/>
