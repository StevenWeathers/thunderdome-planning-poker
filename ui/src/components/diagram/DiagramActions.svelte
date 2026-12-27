<script lang="ts">
  import { Copy, Database, DatabaseZap, Download, Eye, EyeOff, FileClock, FolderInput, History, Info, LayoutTemplate, Link, Square, SquareCheck, Upload, Workflow } from '@lucide/svelte';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import LL from '../../i18n/i18n-svelte';

  // What can be done with a diagram besides drawing and talking about it.
  interface Props {
    canEdit: boolean;
    /** whether they may move it, as its maker or an admin of its owner can */
    isAdmin: boolean;
    watching: boolean;
    /** whether an export is left without its background */
    transparent: boolean;
    onPublish: () => void;
    onWatch: () => void;
    onVersions: () => void;
    onHistory: () => void;
    onDetails: () => void;
    onClone: () => void;
    onMove: () => void;
    onTransparent: () => void;
    /** its public link, left out for those who can't change it */
    onShare?: () => void;
    /** adds tables of a SQL script */
    onSql: () => void;
    /** adds a Mermaid flowchart or entity relationship diagram */
    onMermaid: () => void;
    /** writes its tables as SQL, left out when it has none */
    onSqlExport?: () => void;
    /** keeps it as a template of the project, which its admins can */
    onSaveTemplate?: () => void;
    onExport: (format: 'PNG' | 'SVG' | 'PDF' | 'JSON') => void;
  }

  let {
    canEdit,
    isAdmin,
    watching,
    transparent,
    onPublish,
    onWatch,
    onVersions,
    onHistory,
    onDetails,
    onClone,
    onMove,
    onTransparent,
    onShare,
    onSql,
    onMermaid,
    onSqlExport,
    onSaveTemplate,
    onExport,
  }: Props = $props();

  const actions = $derived([
    ...(canEdit ? [{ label: $LL.diagramPublish(), icon: Upload, onclick: onPublish, testId: 'diagram-publish' }] : []),
    {
      label: watching ? $LL.diagramUnwatch() : $LL.diagramWatch(),
      icon: watching ? EyeOff : Eye,
      onclick: onWatch,
      testId: 'diagram-watch',
    },
    ...(canEdit ? [{ label: $LL.diagramSqlAdd(), icon: DatabaseZap, onclick: onSql, testId: 'diagram-sql-add' }] : []),
    ...(canEdit
      ? [{ label: $LL.diagramMermaidAdd(), icon: Workflow, onclick: onMermaid, testId: 'diagram-mermaid-add' }]
      : []),
    { label: $LL.diagramVersions(), icon: FileClock, onclick: onVersions, testId: 'diagram-history' },
    { label: $LL.diagramHistory(), icon: History, onclick: onHistory, testId: 'diagram-changes' },
    { label: $LL.diagramDetails(), icon: Info, onclick: onDetails, testId: 'diagram-details' },
    ...(onShare ? [{ label: $LL.diagramShare(), icon: Link, onclick: onShare, testId: 'diagram-share' }] : []),
    ...(onSaveTemplate
      ? [{ label: $LL.diagramTemplateSave(), icon: LayoutTemplate, onclick: onSaveTemplate, testId: 'diagram-template-save' }]
      : []),
    ...(canEdit ? [{ label: $LL.diagramClone(), icon: Copy, onclick: onClone, testId: 'diagram-clone' }] : []),
    ...(canEdit && isAdmin
      ? [{ label: $LL.diagramMove(), icon: FolderInput, onclick: onMove, testId: 'diagram-move' }]
      : []),
    {
      label: $LL.diagramTransparent(),
      icon: transparent ? SquareCheck : Square,
      onclick: onTransparent,
      pressed: transparent,
      testId: 'diagram-transparent',
    },
    ...(onSqlExport
      ? [{ label: $LL.diagramDdlExport(), icon: Database, onclick: onSqlExport, testId: 'diagram-ddl-export' }]
      : []),
    ...(['PNG', 'SVG', 'PDF', 'JSON'] as const).map(format => ({
      label: $LL.diagramExport({ format }),
      icon: Download,
      onclick: () => onExport(format),
      testId: `diagram-${format.toLowerCase()}`,
    })),
  ]);
</script>

<ActionsMenu ariaLabel={$LL.actions()} testId="diagram-actions" iconSize="medium" minWidthClass="min-w-56" {actions} />
