<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { FileJson, FileSpreadsheet, FileCode, Download, Copy, Check, Image as ImageIcon, Printer } from '@lucide/svelte';
  import { htmlToText } from '../integration/htmlToText';
  import LL from '../../i18n/i18n-svelte';
  import { boardImage, boardPrintHtml, svgToPng } from './boardImage';
  import { columnActivity } from './activities';
  import { useBoardView } from './boardView.svelte';
  import type { Storyboard } from '../../types/storyboard';

  interface Props {
    storyboard?: Storyboard;
    closeModal?: () => void;
  }

  let { storyboard, closeModal = () => {} }: Props = $props();

  // State for managing generated downloads
  let downloads: {
    json?: { url: string; filename: string; data: string };
    csv?: { url: string; filename: string; data: string };
    xml?: { url: string; filename: string; data: string };
  } = $state({});

  let copiedStates = $state({
    json: false,
    csv: false,
    xml: false,
  });

  // For screen reader announcements
  let announceText = $state('');

  function safeFilename(name: string, ext: string) {
    const base = name
      ? name
          .replace(/[^a-z0-9-_]+/gi, '_')
          .replace(/_{2,}/g, '_')
          .replace(/^_|_$/g, '')
      : 'storyboard';
    return `${base}-storyboard.${ext}`;
  }

  function createDownloadLink(data: string, filename: string, type: string) {
    try {
      const blob = new Blob([data], { type });
      const url = URL.createObjectURL(blob);
      return { url, filename, data };
    } catch (error) {
      console.error('Failed to create download link:', error);
      return null;
    }
  }

  function generateJSON() {
    if (!storyboard) return;
    const {
      facilitatorCode: _facilitatorCode,
      joinCode: _joinCode,
      facilitators: _facilitators,
      users: _users,
      owner_id: _owner_id,
      teamId: _team_id,
      teamName: _team_name,
      ...safe
    } = storyboard;

    const jsonData = JSON.stringify(safe, null, 2);
    const filename = safeFilename(storyboard.name, 'json');
    const result = createDownloadLink(jsonData, filename, 'application/json');
    if (result) {
      downloads.json = result;
    }
  }

  function generateCSV() {
    if (!storyboard) return;
    const rows: string[] = [];
    // a release is last, so that the columns of earlier exports stay where they were
    rows.push('Goal,Column,Story,Points,Closed,Color,Link,Release,Assignee,Due,Labels,Criteria,Activity');
    const people = new Map([...(storyboard.users ?? []), ...(storyboard.projectUsers ?? [])].map(u => [u.id, u.name]));
    const tagNames = new Map((storyboard.labels ?? []).map(label => [label.id, label.name]));
    const releaseNames = new Map((storyboard.releases ?? []).map(release => [release.id, release.name]));
    storyboard.goals.forEach(g => {
      g.columns.forEach(c => {
        c.stories.forEach(s => {
          const safe = (val: string | number | boolean) => `"${String(val).replace(/"/g, '""')}"`;
          rows.push(
            [safe(g.name), safe(c.name), safe(s.name), safe(s.points ?? ''), s.closed, safe(s.color), safe(s.link || ''), safe(releaseNames.get(s.release_id ?? '') ?? ''), safe(people.get(s.assignee_id ?? '') ?? ''), safe(s.due_date ?? ''), safe((s.label_ids ?? []).map(id => tagNames.get(id)).filter(Boolean).join('; ')), safe((s.criteria ?? []).map(c => `${c.done ? '[x]' : '[ ]'} ${c.text}`).join('; ')), safe(columnActivity(g, c)?.name ?? '')].join(
              ',',
            ),
          );
        });
      });
    });
    const csvContent = '\uFEFF' + rows.join('\n');
    const filename = safeFilename(storyboard.name, 'csv');
    const result = createDownloadLink(csvContent, filename, 'text/csv;charset=utf-8;');
    if (result) {
      downloads.csv = result;
    }
  }

  function generateXML() {
    if (!storyboard) return;
    const esc = (v: string) =>
      v.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    let xml = '<?xml version="1.0" encoding="UTF-8"?>\n';
    xml += `<storyboard id="${esc(storyboard.id)}" name="${esc(storyboard.name)}">`;
    const releases = storyboard.releases ?? [];
    const people = new Map([...(storyboard.users ?? []), ...(storyboard.projectUsers ?? [])].map(u => [u.id, u.name]));
    const tagNames = new Map((storyboard.labels ?? []).map(label => [label.id, label.name]));
    if (releases.length) {
      xml += '\n  <releases>';
      releases.forEach(r => {
        xml += `\n    <release id="${esc(r.id)}" name="${esc(r.name)}" targetDate="${esc(r.targetDate)}">`;
        if (r.description) xml += `\n      <description>${esc(r.description)}</description>`;
        xml += '\n    </release>';
      });
      xml += '\n  </releases>';
    }
    storyboard.goals.forEach(g => {
      xml += `\n  <goal id="${esc(g.id)}" name="${esc(g.name)}">`;
      if (g.description) xml += `\n    <description>${esc(g.description)}</description>`;
      g.columns.forEach(c => {
        const activity = columnActivity(g, c);
        xml += `\n    <column id="${esc(c.id)}" name="${esc(c.name)}"${activity ? ` activity="${esc(activity.name)}"` : ''}>`;
        c.stories.forEach(s => {
          xml += `\n      <story id="${esc(s.id)}" name="${esc(s.name)}" points="${esc(s.points ?? '')}" closed="${s.closed}" color="${esc(s.color)}"${s.release_id ? ` release="${esc(s.release_id)}"` : ''}${s.assignee_id ? ` assignee="${esc(people.get(s.assignee_id) ?? '')}"` : ''}${s.due_date ? ` due="${esc(s.due_date)}"` : ''}>`;
          if (s.link) xml += `\n        <link>${esc(s.link)}</link>`;
          const names = (s.label_ids ?? []).map(id => tagNames.get(id)).filter((n): n is string => !!n);
          if (names.length) {
            xml += '\n        <labels>';
            names.forEach(n => (xml += `\n          <label>${esc(n)}</label>`));
            xml += '\n        </labels>';
          }
          if (s.criteria && s.criteria.length) {
            xml += '\n        <criteria>';
            s.criteria.forEach(c => (xml += `\n          <criterion done="${c.done}">${esc(c.text)}</criterion>`));
            xml += '\n        </criteria>';
          }
          if (s.comments && s.comments.length) {
            xml += '\n        <comments>';
            s.comments.forEach(cm => {
              const parent = cm.parent_id ? ` parent="${esc(cm.parent_id)}"` : '';
              xml += `\n          <comment id="${esc(cm.id)}"${parent}>${esc(htmlToText(cm.comment))}</comment>`;
            });
            xml += '\n        </comments>';
          }
          xml += '\n      </story>';
        });
        xml += '\n    </column>';
      });
      xml += '\n  </goal>';
    });
    xml += '\n</storyboard>';
    const filename = safeFilename(storyboard.name, 'xml');
    const result = createDownloadLink(xml, filename, 'application/xml');
    if (result) {
      downloads.xml = result;
    }
  }

  async function copyToClipboard(data: string, format: 'json' | 'csv' | 'xml') {
    try {
      await navigator.clipboard.writeText(data);
      copiedStates[format] = true;
      announceText = `${format.toUpperCase()} data copied to clipboard`;

      setTimeout(() => {
        copiedStates[format] = false;
        announceText = '';
      }, 2000);
    } catch (error) {
      console.error('Failed to copy to clipboard:', error);
      // Fallback: select text in a temporary textarea
      const textarea = document.createElement('textarea');
      textarea.value = data;
      textarea.style.position = 'fixed';
      textarea.style.opacity = '0';
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);

      // Still show success feedback for fallback
      copiedStates[format] = true;
      announceText = `${format.toUpperCase()} data copied to clipboard`;

      setTimeout(() => {
        copiedStates[format] = false;
        announceText = '';
      }, 2000);
    }
  }

  // pictures and print are split into release rows when the board is
  const view = useBoardView();
  const swimlanes = $derived(view.swimlanes ? { unscheduled: $LL.storyboardReleaseUnscheduled() } : undefined);

  let png: { url: string; filename: string } | null = $state(null);
  let makingPng = $state(false);
  let pngFailed = $state(false);

  async function makePng() {
    if (!storyboard) return;
    makingPng = true;
    pngFailed = false;
    const blob = await svgToPng(boardImage(storyboard, swimlanes));
    makingPng = false;
    if (!blob) {
      pngFailed = true;
      return;
    }
    if (png) URL.revokeObjectURL(png.url);
    png = { url: URL.createObjectURL(blob), filename: safeFilename(storyboard.name, 'png') };
  }

  // the page is printed from a frame of its own, so that the board's layout doesn't have to print
  function printBoard() {
    if (!storyboard) return;
    const frame = document.createElement('iframe');
    frame.setAttribute('aria-hidden', 'true');
    frame.style.cssText = 'position:fixed;inset-inline-end:0;bottom:0;width:0;height:0;border:0';
    frame.srcdoc = boardPrintHtml(storyboard, $LL.done(), document.dir === 'rtl' ? 'rtl' : 'ltr', swimlanes);
    frame.onload = () => {
      frame.contentWindow?.focus();
      frame.contentWindow?.print();
      setTimeout(() => frame.remove(), 60000);
    };
    document.body.appendChild(frame);
  }

  // Cleanup URLs when component is destroyed
  function cleanup() {
    Object.values(downloads).forEach(download => {
      if (download?.url) {
        URL.revokeObjectURL(download.url);
      }
    });
    if (png) URL.revokeObjectURL(png.url);
  }

  // Generate all downloads on component mount
  $effect(() => {
    if (storyboard) {
      generateJSON();
      generateCSV();
      generateXML();
    }

    return cleanup;
  });
</script>

<Modal {closeModal} ariaLabel="Storyboard Export Options" widthClasses="md:w-4/5 lg:w-3/4 xl:w-2/3">
  <div>
    <!-- Screen reader announcements -->
    <div aria-live="polite" aria-atomic="true" class="sr-only">
      {announceText}
    </div>

    <!-- Skip link for keyboard users -->
    <a
      href="#export-actions"
      class="sr-only focus:not-sr-only focus:absolute focus:top-4 focus:start-4 bg-blue-600 text-white px-4 py-2 rounded-lg z-50"
    >
      Skip to export actions
    </a>

    <h2 class="text-2xl font-rajdhani mb-6 text-gray-900 dark:text-white">Export Storyboard</h2>
    <div class="space-y-6" data-testid="storyboard-export-options" role="main" id="export-actions">
      <!-- JSON Export -->
      <div
        class="border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm dark:shadow-gray-900/20"
      >
        <div class="flex items-center justify-between mb-4">
          <div>
            <div class="font-bold flex items-center gap-2 text-gray-900 dark:text-white">
              <FileJson class="w-5 h-5 text-green-600 dark:text-green-400" />
              <span>JSON Export</span>
            </div>
            <div class="text-gray-600 dark:text-gray-300 mt-1">Full raw data dump with complete structure</div>
          </div>
        </div>

        {#if downloads.json}
          <div class="flex flex-wrap gap-3" role="group" aria-label="JSON export actions">
            <SolidButton
              color="green"
              href={downloads.json.url}
              options={{
                download: downloads.json.filename,
                'aria-label': `Download JSON file: ${downloads.json.filename}`,
              }}
            >
              <Download class="w-4 h-4 me-2" aria-hidden="true" />
              Download {downloads.json.filename}
            </SolidButton>

            <SolidButton
              color="blue"
              onClick={() => copyToClipboard(downloads.json!.data, 'json')}
              options={{ 'aria-label': 'Copy JSON data to clipboard' }}
            >
              {#if copiedStates.json}
                <Check class="w-4 h-4 me-2" aria-hidden="true" />
                Copied!
              {:else}
                <Copy class="w-4 h-4 me-2" aria-hidden="true" />
                Copy Data
              {/if}
            </SolidButton>
          </div>
        {/if}
      </div>

      <!-- CSV Export -->
      <div
        class="border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm dark:shadow-gray-900/20"
      >
        <div class="flex items-center justify-between mb-4">
          <div>
            <div class="font-bold flex items-center gap-2 text-gray-900 dark:text-white">
              <FileSpreadsheet class="w-5 h-5 text-orange-600 dark:text-orange-400" />
              <span>CSV Export</span>
            </div>
            <div class="text-gray-600 dark:text-gray-300 mt-1">
              Tabular format for spreadsheets (Excel, Google Sheets)
            </div>
          </div>
        </div>

        {#if downloads.csv}
          <div class="flex flex-wrap gap-3" role="group" aria-label="CSV export actions">
            <SolidButton
              color="green"
              href={downloads.csv.url}
              options={{
                download: downloads.csv.filename,
                'aria-label': `Download CSV file: ${downloads.csv.filename}`,
              }}
            >
              <Download class="w-4 h-4 me-2" aria-hidden="true" />
              Download {downloads.csv.filename}
            </SolidButton>

            <SolidButton
              color="blue"
              onClick={() => copyToClipboard(downloads.csv!.data, 'csv')}
              options={{ 'aria-label': 'Copy CSV data to clipboard' }}
            >
              {#if copiedStates.csv}
                <Check class="w-4 h-4 me-2" aria-hidden="true" />
                Copied!
              {:else}
                <Copy class="w-4 h-4 me-2" aria-hidden="true" />
                Copy Data
              {/if}
            </SolidButton>
          </div>
        {/if}
      </div>

      <!-- XML Export -->
      <div
        class="border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm dark:shadow-gray-900/20"
      >
        <div class="flex items-center justify-between mb-4">
          <div>
            <div class="font-bold flex items-center gap-2 text-gray-900 dark:text-white">
              <FileCode class="w-5 h-5 text-purple-600 dark:text-purple-400" />
              <span>XML Export</span>
            </div>
            <div class="text-gray-600 dark:text-gray-300 mt-1">Hierarchical structure for data interchange</div>
          </div>
        </div>

        {#if downloads.xml}
          <div class="flex flex-wrap gap-3" role="group" aria-label="XML export actions">
            <SolidButton
              color="green"
              href={downloads.xml.url}
              options={{
                download: downloads.xml.filename,
                'aria-label': `Download XML file: ${downloads.xml.filename}`,
              }}
            >
              <Download class="w-4 h-4 me-2" aria-hidden="true" />
              Download {downloads.xml.filename}
            </SolidButton>

            <SolidButton
              color="blue"
              onClick={() => copyToClipboard(downloads.xml!.data, 'xml')}
              options={{ 'aria-label': 'Copy XML data to clipboard' }}
            >
              {#if copiedStates.xml}
                <Check class="w-4 h-4 me-2" aria-hidden="true" />
                Copied!
              {:else}
                <Copy class="w-4 h-4 me-2" aria-hidden="true" />
                Copy Data
              {/if}
            </SolidButton>
          </div>
        {/if}
      </div>

      <!-- PNG Export -->
      <div
        class="border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm dark:shadow-gray-900/20"
        data-testid="export-png"
      >
        <div class="mb-4">
          <div class="font-bold flex items-center gap-2 text-gray-900 dark:text-white">
            <ImageIcon class="w-5 h-5 text-purple-600 dark:text-purple-400" />
            <span>{$LL.storyboardExportPng()}</span>
          </div>
          <div class="text-gray-600 dark:text-gray-300 mt-1">{$LL.storyboardExportPngDescription()}</div>
        </div>
        <div class="flex flex-wrap gap-3">
          {#if png}
            <SolidButton color="green" href={png.url} options={{ download: png.filename }} testid="export-png-download">
              <Download class="w-4 h-4 me-2" aria-hidden="true" />
              {$LL.storyboardExportPngDownload()} ({png.filename})
            </SolidButton>
          {:else}
            <SolidButton color="blue" onClick={makePng} disabled={makingPng} testid="export-png-make">
              <ImageIcon class="w-4 h-4 me-2" aria-hidden="true" />
              {$LL.storyboardExportPng()}
            </SolidButton>
          {/if}
        </div>
        {#if pngFailed}
          <p class="mt-3 text-red-600 dark:text-red-400" role="alert">{$LL.storyboardExportPngFailed()}</p>
        {/if}
      </div>

      <!-- Print or PDF -->
      <div
        class="border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm dark:shadow-gray-900/20"
        data-testid="export-print"
      >
        <div class="mb-4">
          <div class="font-bold flex items-center gap-2 text-gray-900 dark:text-white">
            <Printer class="w-5 h-5 text-gray-600 dark:text-gray-400" />
            <span>{$LL.storyboardExportPrint()}</span>
          </div>
          <div class="text-gray-600 dark:text-gray-300 mt-1">{$LL.storyboardExportPrintDescription()}</div>
        </div>
        <SolidButton color="blue" onClick={printBoard} testid="export-print-action">
          <Printer class="w-4 h-4 me-2" aria-hidden="true" />
          {$LL.storyboardExportPrintAction()}
        </SolidButton>
      </div>

      <!-- Instructions -->
      <div class="bg-blue-50 dark:bg-blue-900/30 border border-blue-200 dark:border-blue-700 rounded-lg p-6">
        <h3 class="font-medium text-blue-900 dark:text-blue-100 mb-3 flex items-center gap-2">
          <span>How to use:</span>
        </h3>
        <ul class="text-blue-800 dark:text-blue-200 space-y-2" role="list">
          <li class="flex items-start gap-2">
            <span class="font-medium text-green-600 dark:text-green-400">Download:</span>
            <span>Click the download button to save the file to your computer</span>
          </li>
          <li class="flex items-start gap-2">
            <span class="font-medium text-blue-600 dark:text-blue-400">Copy:</span>
            <span>Click copy to put the data on your clipboard for pasting elsewhere</span>
          </li>
          <li class="flex items-start gap-2">
            <span class="font-medium text-purple-600 dark:text-purple-400">Right-click:</span>
            <span>You can also right-click download links and choose "Save link as..."</span>
          </li>
        </ul>
      </div>
    </div>

    <div class="text-end mt-8">
      <SolidButton color="gray" onClick={closeModal}>Close</SolidButton>
    </div>
  </div>
</Modal>
