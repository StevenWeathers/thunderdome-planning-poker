<script lang="ts">
  import { flushSync, onMount, untrack } from 'svelte';
  import { ArrowDown, ArrowUp, ImagePlus,
    Copy, FolderInput, ArrowRightLeft, ArrowUpDown,
    Globe, Bell, BellOff, BellPlus,
    Lock,
    Star, BadgeCheck, CircleHelp, Link2Off, Scale, BookOpenCheck, FileArchive, History, IndentDecrease, IndentIncrease, Plus, Printer, Trash2, Upload, Download, House, Pin, PinOff } from '@lucide/svelte';
  import WikiTree from './WikiTree.svelte';
  import PrintView from './PrintView.svelte';
  import WikiSearch from './WikiSearch.svelte';
  import WikiBreadcrumbs from './WikiBreadcrumbs.svelte';
  import WikiSubpages from './WikiSubpages.svelte';
  import WikiQuickLinks from './WikiQuickLinks.svelte';
  import { printOrder, type PrintComment, type PrintPage } from './wikiPrint';
  import { threadComments } from '../comments/threads';
  import WikiTemplates from './WikiTemplates.svelte';
  import WikiComments from './WikiComments.svelte';
  import WikiShare from './WikiShare.svelte';
  import WikiRestriction from './WikiRestriction.svelte';
  import WikiPageDetails from './WikiPageDetails.svelte';
  import WikiApproval from './WikiApproval.svelte';
  import WikiVerification from './WikiVerification.svelte';
  import WikiVerifyReport from './WikiVerifyReport.svelte';
  import WikiBrokenLinks from './WikiBrokenLinks.svelte';
  import WikiDecisionLog from './WikiDecisionLog.svelte';
  import WikiDecisionPanel from './WikiDecisionPanel.svelte';
  import { decisionTemplate } from './decisionTemplate';
  import WikiRunbookList from './WikiRunbookList.svelte';
  import WikiRunbookPanel from './WikiRunbookPanel.svelte';
  import { runbookTemplate } from './runbookTemplate';
  import { followRunbookSteps, type StepsFollower } from './runbookSteps';
  import WikiQuestions from './WikiQuestions.svelte';
  import WikiPageQuestions from './WikiPageQuestions.svelte';
  import WikiShortcuts from './WikiShortcuts.svelte';
  import { neighbour, treeOrder } from './treeOrder';
  import WikiMoveTo from './WikiMoveTo.svelte';
  import WikiClone from './WikiClone.svelte';
  import WikiTransfer from './WikiTransfer.svelte';
  import ActionsMenu from '../global/ActionsMenu.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import WikiImport from './WikiImport.svelte';
  import WikiNotionImport from './WikiNotionImport.svelte';
  import WikiHistory from './WikiHistory.svelte';
  import WikiTrash from './WikiTrash.svelte';
  import WikiChanges from './WikiChanges.svelte';
  import WikiEditor from './WikiEditor.svelte';
  import { getWebsocketAddress } from '../../websocketUtil';
  import type { LiveSession } from './liveSession';
  import { wikiFileUploader } from './uploadFile';
  import { linkItemKeys } from './itemLinks';
  import { showLinkStates } from './linkStates';
  import { embedWorkItems } from './workItemEmbeds';
  import { embedFrames } from './embeds';
  import { blockReaders, hasBlock, renderWikiBlocks } from './wikiBlocks';
  import PageContents from './PageContents.svelte';
  import PageLook from './PageLook.svelte';
  import { COVER_COLORS } from './covers';
  import { user } from '../../stores';
  import { draftKey, readDraft, removeDraft, writeDraft, type WikiDraft } from './drafts';
  import RichText from '../workitem/RichText.svelte';
  import DiscardConfirmation from '../workitem/DiscardConfirmation.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { projectImageUploader } from '../workitem/uploadImage';
  import { guardLeaving } from '../../leaveGuard';
  import { AppConfig } from '../../config';
  import { hasImagesFromElsewhere } from './wikiPath';
  import { splitFrontMatter } from './frontMatter';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    WikiContent,
    WikiFileSettings,
    WikiHome,
    WikiRecentPage,
    WikiLabel,
    WikiPage,
    WikiPageSummary,
    WikiPageVersion,
    WikiTarget,
    WikiTransferResult,
  } from '../../types/wiki';

  interface Props {
    /** the API of whose wiki it is, such as /api/projects/{id} */
    apiPrefix: string;
    /** the API images are sent to and read from, when that isn't the wiki's */
    imagePrefix?: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    /** the page to show */
    pageId?: string;
    canWrite: boolean;
    /** admins may delete pages others made */
    isAdmin: boolean;
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { apiPrefix, imagePrefix, basePath, pageId: routePageId, canWrite, isAdmin, router, xfetch, notifications }: Props =
    $props();

  const pagesPath = $derived(`${apiPrefix}/wiki/pages`);
  // the trash has the address of a page, whose IDs can't be this
  const inTrash = $derived(pageId === 'trash');
  // as have the recent changes, which may also be what shows when no page is open
  const atChanges = $derived(pageId === 'changes');
  // and the stale content report
  const atVerify = $derived(pageId === 'verification');
  // and the questions asked in the wiki
  const atQuestions = $derived(pageId === 'questions');
  // and the decision log
  const atDecisions = $derived(pageId === 'decisions');
  // and the broken links report
  const atLinks = $derived(pageId === 'links');
  // and the runbooks
  const atRunbooks = $derived(pageId === 'runbooks');
  // kept for this browser, by wiki however its API is reached
  const landingKey = $derived(`wikiShowChanges:${$user.id}:${imagePrefix ?? apiPrefix}`);
  let landing = $state(false);
  $effect(() => {
    landing = localStorage.getItem(landingKey) !== null;
  });

  // where the wiki opens, and the pages the person opened lately
  let home = $state<WikiHome | null>(null);
  let homeLoaded = $state(false);
  let recent = $state.raw<WikiRecentPage[]>([]);
  // whether a search is showing, which the page tree gives way to
  let searching = $state(false);
  // the page shown: the one named, or the home page when none is, unless the person chose to open on recent changes
  const pageId = $derived(routePageId ?? (landing ? undefined : home?.homePageId || undefined));

  function setLanding(next: boolean) {
    landing = next;
    if (next) {
      localStorage.setItem(landingKey, 'true');
    } else {
      localStorage.removeItem(landingKey);
    }
  }

  let pages = $state<WikiPageSummary[] | null>(null);
  let page = $state<WikiPage | null>(null);
  let missing = $state(false);

  // what is being written: a page as it was opened, or a new one when there is no version
  // decision and runbook are whether the page it makes is to be a decision record, or a runbook
  type Form = {
    parentId: string | null;
    version: number;
    title: string;
    content: WikiContent;
    decision?: boolean;
    runbook?: boolean;
  };
  // as it was opened, with where its draft is kept and, when it starts from one, what that holds
  // asked is what was asked to be written, whatever draft was found instead
  type Writing = Form & { key: string; start: WikiContent; restored: WikiDraft | null; asked: Form };
  let form = $state.raw<Writing | null>(null);
  let title = $state('');
  let content = $state.raw<WikiContent>({ format: 'rich', bodyHtml: '', markdown: '' });
  let saving = $state(false);
  // what someone else saved while this was being written
  let theirs = $state<WikiPage | null>(null);
  let leaving = $state<(() => void) | null>(null);
  let deleting = $state(false);
  let history = $state(false);
  // whether the public link of the page is being managed
  let sharing = $state(false);
  let restricting = $state(false);
  // whether a place for the page, or a copy of it, is being chosen
  let choosingPlace = $state(false);
  // the pages being laid out for print, and whether the browser's own print asked for them, which then closes them
  let printing = $state.raw<PrintPage[] | null>(null);
  let printingFromBrowser = false;
  let printLoading = $state(false);
  let cloning = $state(false);
  let cloneSaving = $state(false);
  let transferring = $state(false);
  let transferSaving = $state(false);
  let importing = $state(false);
  let notionImporting = $state(false);
  // the pages this person marked, of every wiki, null until they are known
  let favorites = $state.raw<string[] | null>(null);
  const favoritesPath = $derived(`/api/users/${$user.id}/wiki-favorites`);
  // the labels of the wiki, and the one the tree is narrowed to
  let labels = $state.raw<WikiLabel[]>([]);
  let labelFilter = $state('');
  let editingDetails = $state(false);
  const labeled = $derived(
    labelFilter ? (pages ?? []).filter(other => other.labelIds?.includes(labelFilter)) : [],
  );
  const starred = $derived((pages ?? []).filter(other => favorites?.includes(other.id)));
  $effect(() => {
    const path = favoritesPath;
    data(path)
      .then((result: { id: string }[]) => (favorites = result.map(other => other.id)))
      // the wiki works without them, so there is nothing to say
      .catch(() => (favorites = null));
  });

  // the pages this person watches, of every wiki, and whether each is with the pages under it, null until known
  let watches = $state.raw<Record<string, boolean> | null>(null);
  const watchesPath = $derived(`/api/users/${$user.id}/wiki-watches`);
  $effect(() => {
    const path = watchesPath;
    data(path)
      .then((result: { id: string; includeChildren: boolean }[]) => {
        watches = Object.fromEntries(result.map(other => [other.id, other.includeChildren]));
      })
      // the wiki works without them, so there is nothing to say
      .catch(() => (watches = null));
  });

  // whether the icon and cover are being chosen
  let dressing = $state(false);
  const uploadImage = $derived(projectImageUploader(xfetch, notifications, imagePrefix ?? apiPrefix, 'wiki/files'));

  // whether files can be added is up to the instance and the owner's subscription
  let files = $state<WikiFileSettings | null>(null);
  $effect(() => {
    const prefix = apiPrefix;
    files = null;
    if (!canWrite || !AppConfig.FeatureProjectAttachments) {
      return;
    }
    xfetch(`${prefix}/wiki/attachments`)
      .then(res => res.json())
      // without the answer pages are still written, only files aren't offered
      .then((result: any) => (files = result.data))
      .catch(() => {});
  });
  const uploadFile = $derived(
    files?.canUpload
      ? wikiFileUploader(xfetch, notifications, imagePrefix ?? apiPrefix, files.maxFileBytes)
      : undefined,
  );
  // the other pages, which a new one has no ID among, and what a team's wiki can link to besides
  const pageLinks = $derived([
    ...(pages ?? [])
      .filter(other => !form?.version || other.id !== page?.id)
      .map(other => ({ id: other.id, title: other.title, url: `${basePath}/${other.id}` })),
    ...(/\/team\/[^/]+\/wiki$/.test(basePath)
      ? [
          {
            id: 'agreement',
            title: $LL.workingAgreement(),
            url: basePath.replace(/wiki$/, 'agreement'),
            linkOnly: true,
          },
        ]
      : []),
  ]);

  // the work item keys of the page read become links once it is shown
  let shownBody = $state<HTMLDivElement>();
  $effect(() => {
    page?.bodyHtml;
    // the page's own blocks, laid out as it is shown, and gone with it
    const stopBlocks =
      shownBody && page?.bodyHtml
        ? renderWikiBlocks(shownBody, {
            pages,
            pageId: page.id,
            basePath,
            properties: {
              labels: (page.labels ?? []).map(label => label.name),
              ownerName: page.ownerName ?? '',
              reviewBy: page.reviewBy ?? '',
              reviewOverdue: !!page.reviewOverdue,
            },
            ...blockReaders(apiPrefix, xfetch),
          })
        : undefined;
    if (shownBody && page?.items) {
      linkItemKeys(shownBody, page.items);
    }
    if (shownBody && page?.links) {
      showLinkStates(shownBody, page.links, { deleted: $LL.wikiLinkDeleted(), restricted: $LL.wikiLinkRestricted() });
    }
    // cards and tables of work items, read as the page is shown, and gone with it
    if (shownBody && page?.bodyHtml) {
      const stopEmbeds = embedWorkItems(shownBody, page.items ?? [], { apiPrefix, xfetch });
      const stopFrames = embedFrames(shownBody, page.embeds ?? []);

      return () => {
        stopEmbeds();
        stopFrames();
        stopBlocks?.();
      };
    }
  });

  // the steps of a runbook can be ticked off while it is followed, which is kept in this browser and not in the page
  let runbookProgress = $state<{ done: number; total: number } | null>(null);
  let runbookSteps = $state.raw<StepsFollower>();
  $effect(() => {
    page?.bodyHtml;
    if (shownBody && page?.runbook && page.bodyHtml) {
      const follower = followRunbookSteps(
        shownBody,
        `wikiRunbookSteps:${$user.id}:${imagePrefix ?? apiPrefix}:${page.id}`,
        page.version,
        (done, total) => (runbookProgress = total ? { done, total } : null),
      );
      runbookSteps = follower;

      return () => {
        follower.stop();
        runbookSteps = undefined;
      };
    }
  });

  // who can be mentioned, asked for once something is being written
  let people = $state.raw<{ id: string; name: string }[]>([]);
  let asked = '';
  $effect(() => {
    const prefix = apiPrefix;
    if ((!form && !(atQuestions && canWrite)) || asked === prefix) {
      return;
    }
    asked = prefix;
    people = [];
    untrack(() =>
      data(`${prefix}/wiki/mentionable`)
        // yourself isn't someone to mention
        .then(result => (people = (result ?? []).filter((person: { id: string }) => person.id !== $user.id)))
        // without them pages are still written, asked for again the next time
        .catch(() => (asked = '')),
    );
  });
  // images being sent, which the page isn't saved without
  let uploading = $state(false);

  // an image on its way isn't in the body yet, but would be lost all the same
  // the others writing the page being written, when there is a way to reach them
  let session: LiveSession | null = null;

  // a saved rich text page can be written together with others
  function liveFor(id: string) {
    return {
      url: ({ version, epoch }: { version: number; epoch: string }) =>
        `${getWebsocketAddress()}${pagesPath}/${id}/live?version=${version}&epoch=${epoch}`,
      version: form!.version,
      restored: Boolean(form!.restored),
      name: $user.name,
      onSession: (next: LiveSession | null) => (session = next),
      // what was loaded is not a change of this writer's
      onStart: (bodyHtml: string) => {
        if (form && !form.restored) {
          form.content = { format: 'rich' as const, bodyHtml, markdown: '' };
        }
      },
      onVersion: (version: number) => {
        if (!form) {
          return;
        }
        const later = version > form.version;
        form.version = version;
        // the title isn't shared, so a later one is fetched unless this writer has their own
        if (later) {
          data(`${pagesPath}/${id}`)
            .then(latest => takeTitle(latest.title))
            .catch(() => {});
        }
      },
      onSaved: (version: number, name: string, saved: string) => {
        if (form) {
          form.version = version;
          takeTitle(saved);
          notifications.success($LL.wikiLiveSaved({ name }));
        }
      },
    };
  }

  function takeTitle(next: string) {
    if (form && title === form.title) {
      title = form.title = next;
    }
  }

  const dirty = () =>
    form !== null &&
    (uploading ||
      title !== form.title ||
      content.format !== form.content.format ||
      content.bodyHtml !== form.content.bodyHtml ||
      content.markdown !== form.content.markdown);

  const siblings = $derived(pages?.filter(other => other.parentId === page?.parentId) ?? []);
  const index = $derived(siblings.findIndex(other => other.id === page?.id));
  // a page restricted to those who can change it is still read by the rest
  const writable = $derived(canWrite && !page?.readOnly);
  // restricting is for the admins and the page's owner
  const canRestrict = $derived(writable && (isAdmin || page?.ownerId === $user.id));
  const canDelete = $derived(writable && (isAdmin || page?.createdById === $user.id));

  const data = (path: string, options?: Parameters<ApiClient>[1]) =>
    xfetch(path, options).then(res => res.json().then((result: any) => result.data));

  // drafts are one for a wiki however its API is reached, which is how its images are
  const keyFor = (id: string | null) => draftKey($user.id ?? '', imagePrefix ?? apiPrefix, id);

  // storage isn't watched, this counts its changes
  let draftsChanged = $state(0);
  // what waits to be kept as a draft, which is a pause after it was typed
  let unkept: (() => void) | null = null;

  function keep() {
    unkept?.();
    unkept = null;
  }

  function forget(key: string) {
    unkept = null;
    removeDraft(key);
    draftsChanged += 1;
  }

  $effect(() => {
    if (!form) {
      return;
    }
    const { key, parentId, version } = form;
    const typed = { title, content, version, parentId };
    const changed =
      title !== form.title ||
      content.format !== form.content.format ||
      content.bodyHtml !== form.content.bodyHtml ||
      content.markdown !== form.content.markdown;
    // typed back to what it was leaves nothing to keep
    if (!changed) {
      untrack(() => forget(key));
      return;
    }
    unkept = () => {
      writeDraft(key, { ...typed, savedAt: Date.now() });
      draftsChanged += 1;
    };
    const timer = setTimeout(keep, 500);

    return () => clearTimeout(timer);
  });

  // what was left unsaved of the page being read, and of a new one
  const drafts = $derived.by(() => {
    void draftsChanged;
    if (!canWrite || form) {
      return [];
    }

    return [page?.id, null]
      .filter(id => id !== undefined)
      .map(id => ({ id, key: keyFor(id), draft: readDraft(keyFor(id)) }))
      .filter((found): found is { id: string | null; key: string; draft: WikiDraft } => found.draft !== null);
  });
  // the draft asked to be thrown away, until that is confirmed
  let discarding = $state<string | null>(null);

  const when = (time: number) => new Date(time).toLocaleString();

  function loadHome() {
    data(`${apiPrefix}/wiki/home`)
      .then(result => (home = Array.isArray(result?.pinnedIds) ? result : null))
      // without it the wiki opens as it did before there was one
      .catch(() => {})
      .finally(() => (homeLoaded = true));
  }

  function loadRecent() {
    data(`${apiPrefix}/wiki/recent`)
      .then(result => (recent = Array.isArray(result) ? result : []))
      .catch(() => {});
  }

  function loadPages() {
    loadHome();
    data(pagesPath)
      .then(result => (pages = result))
      .catch(() => notifications.danger($LL.wikiLoadError()));
    // without them the pages are still read, only not told apart by them
    data(`${apiPrefix}/wiki/labels`)
      .then(result => (labels = Array.isArray(result) ? result : []))
      .catch(() => {});
  }

  function loadPage(id: string | undefined) {
    keep();
    page = null;
    missing = false;
    form = null;
    uploading = false;
    theirs = null;
    history = false;
    dressing = false;
    if (!id || id === 'trash' || id === 'changes' || id === 'verification' || id === 'questions' || id === 'decisions' || id === 'runbooks' || id === 'links') {
      return;
    }
    // opening a page is what puts it among the recent ones
    data(`${pagesPath}/${id}?recent=true`)
      .then(result => {
        // another may have been chosen since
        if (id === pageId) {
          page = result;
          loadRecent();
          // a recent change links to what it changed
          history = new URLSearchParams(window.location.search).has('history');
        }
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          missing = true;
        } else {
          notifications.danger($LL.wikiLoadError());
        }
      });
  }

  $effect(() => {
    const id = pageId;
    untrack(() => loadPage(id));
  });

  // opens the form, with the unsaved draft of it when there is one
  function write(next: Form, id: string | null) {
    keep();
    const key = keyFor(id);
    const restored = readDraft(key);
    // a draft keeps the version it was written over, so that a page saved since is shown before it is saved over
    const version = restored && next.version ? restored.version : next.version;
    form = { ...next, version, key, restored, start: restored?.content ?? next.content, asked: next };
    title = restored?.title ?? next.title;
    content = restored?.content ?? next.content;
    theirs = null;
  }

  const addPage = (parentId: string | null) =>
    write({ parentId, version: 0, title: '', content: { format: 'rich', bodyHtml: '', markdown: '' } }, null);

  // a new decision record starts from the sections of an architecture decision record
  const addDecision = () =>
    write(
      {
        parentId: null,
        version: 0,
        title: '',
        content: { format: 'rich', bodyHtml: decisionTemplate($LL), markdown: '' },
        decision: true,
      },
      null,
    );

  // a new runbook starts from the sections of a runbook, with its steps as a checklist
  const addRunbook = () =>
    write(
      {
        parentId: null,
        version: 0,
        title: '',
        content: { format: 'rich', bodyHtml: runbookTemplate($LL), markdown: '' },
        runbook: true,
      },
      null,
    );

  const fromTemplate = (template: { format: string; markdown: string; bodyHtml: string }) =>
    write(
      {
        parentId: null,
        version: 0,
        title: '',
        content:
          template.format === 'markdown'
            ? { format: 'markdown', bodyHtml: '', markdown: template.markdown }
            : { format: 'rich', bodyHtml: template.bodyHtml, markdown: '' },
      },
      null,
    );

  // a Markdown page is written from its source, what it renders to is made again when saved
  const edit = () =>
    page &&
    write(
      {
        parentId: page.parentId,
        version: page.version,
        title: page.title,
        content:
          page.format === 'markdown'
            ? { format: 'markdown', bodyHtml: '', markdown: page.markdown }
            : { format: 'rich', bodyHtml: page.bodyHtml, markdown: '' },
      },
      page.id,
    );

  // a new page goes where it was going, unless the page above it has gone
  const resume = (id: string | null, draft: WikiDraft) =>
    id ? edit() : addPage(pages?.some(other => other.id === draft.parentId) ? draft.parentId : null);

  // throws away the draft the form started from, leaving the page as it is saved
  function startOver() {
    const { parentId, restored, version, asked } = form!;
    forget(form!.key);
    form = null;
    if (version && restored) {
      edit();
    } else {
      write({ ...asked, parentId }, null);
    }
  }

  // the largest request that saves a page
  const IMPORT_MAX_BYTES = 1 << 20;
  let picker = $state<HTMLInputElement>();

  // a Markdown file becomes a page named after it
  async function importFile(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) {
      return;
    }
    if (file.size >= IMPORT_MAX_BYTES) {
      notifications.danger($LL.wikiImportTooLarge());
      return;
    }
    const name = file.name.replace(/\.(md|markdown|txt)$/i, '').trim() || file.name;
    try {
      // an export of the wiki puts the title and icon at the top of each file
      const { front, body: markdown } = splitFrontMatter(await file.text());
      const saved: WikiPage = await data(pagesPath, {
        body: {
          parentId: null,
          // by characters, so that none is cut in two
          title: [...(front.title || name)].slice(0, 200).join(''),
          format: 'markdown',
          markdown,
        },
      });
      if (front.icon) {
        // the page is there either way, and the icon can be chosen again
        await xfetch(`${pagesPath}/${saved.id}/appearance`, {
          method: 'PUT',
          body: { icon: front.icon, cover: '' },
        }).catch(() => undefined);
      }
      loadPages();
      router.route(`${basePath}/${saved.id}`);
    } catch (error: any) {
      notifications.danger(error?.[1]?.status === 413 ? $LL.wikiImportTooLarge() : $LL.wikiImportError());
    }
  }

  // ends the writing, which was saved or given up, so there is no draft of it
  function close() {
    if (form) {
      forget(form.key);
    }
    form = null;
    uploading = false;
    theirs = null;
  }

  function cancel() {
    if (dirty()) {
      leaving = close;
    } else {
      close();
    }
  }

  function discard() {
    const proceed = leaving;
    leaving = null;
    close();
    proceed?.();
  }

  async function save(version = form?.version ?? 0) {
    if (!form || !title.trim() || uploading) {
      return;
    }
    saving = true;
    const creating = form.version === 0;
    const written = form.key;
    const decision = creating && form.decision;
    const runbook = creating && form.runbook;
    try {
      const saved: WikiPage = creating
        ? await data(pagesPath, { body: { parentId: form.parentId, title, ...content } })
        : await data(`${pagesPath}/${page?.id}`, { method: 'PUT', body: { title, ...content, version } });
      if (!creating && form?.key === written) {
        session?.saved(saved.version, saved.title);
      }
      // even if another page has been chosen meanwhile
      // unless something else has been opened for writing meanwhile
      if (form?.key === written) {
        close();
      } else {
        removeDraft(written);
        draftsChanged += 1;
      }
      if (decision) {
        // the page is saved whether or not this works, and the record can be made from the page
        await data(`${pagesPath}/${saved.id}/decision`, { method: 'PUT', body: { status: 'proposed' } }).catch(() =>
          notifications.danger($LL.wikiDecisionError()),
        );
      }
      if (runbook) {
        // the page is saved whether or not this works, and the runbook can be made from the page
        await data(`${pagesPath}/${saved.id}/runbook`, { method: 'PUT', body: {} }).catch(() =>
          notifications.danger($LL.wikiRunbookError()),
        );
      }
      loadPages();
      if (hasImagesFromElsewhere(saved.bodyHtml, imagePrefix ?? apiPrefix)) {
        notifications.warning($LL.wikiImagesElsewhere(), 8000);
      }
      if (creating) {
        router.route(`${basePath}/${saved.id}`);
      } else if (saved.id === pageId) {
        // another may have been chosen while saving
        page = saved;
      }
    } catch (error: any) {
      // a conflict is someone else's save, unless the version is still the one saved over
      const latest: WikiPage | null =
        !creating && error?.[1]?.status === 409
          ? await data(`${pagesPath}/${page?.id}`).catch(() => null)
          : null;
      if (latest && latest.version !== version) {
        theirs = latest;
      } else {
        notifications.danger(
          (await apiErrorCode(error)) === 'WIKI_SHARED_ADMIN_ONLY' ? $LL.wikiSharedAdminOnly() : $LL.wikiSaveError(),
        );
      }
    }
    saving = false;
  }

  // restoring saves the old title and body over the page, which keeps what it has now in its history
  async function restore(version: WikiPageVersion) {
    const id = page?.id;
    try {
      const saved: WikiPage = await data(`${pagesPath}/${id}`, {
        method: 'PUT',
        body: {
          title: version.title,
          format: version.format,
          // a Markdown page is rendered again from its source
          bodyHtml: version.format === 'markdown' ? '' : version.bodyHtml,
          markdown: version.markdown,
          version: page?.version,
        },
      });
      notifications.success($LL.wikiRestored());
      loadPages();
      if (id === pageId) {
        page = saved;
        closeHistory();
      }
    } catch (error: any) {
      if (error?.[1]?.status === 409) {
        notifications.danger($LL.wikiRestoreChanged());
        loadPage(pageId);
      } else {
        notifications.danger($LL.wikiRestoreError());
      }
    }
  }

  function closeHistory() {
    history = false;
    // so that reloading shows the page; the router isn't told, as the page is the same
    if (new URLSearchParams(window.location.search).has('history')) {
      window.history.replaceState(window.history.state, '', window.location.pathname);
    }
  }

  function restored(id: string) {
    loadPages();
    router.route(`${basePath}/${id}`);
  }

  // the nearest page above a page that restricts it and wouldn't be above it under the new parent, when there is one
  function restrictionLeft(id: string | undefined, parentId: string | null) {
    const byId = new Map((pages ?? []).map(other => [other.id, other]));
    const above = (from: string | null | undefined) => {
      const found: WikiPageSummary[] = [];
      for (let at = from ? byId.get(from) : undefined; at && !found.includes(at); at = at.parentId ? byId.get(at.parentId) : undefined) {
        found.push(at);
      }
      return found;
    };
    const kept = above(parentId);

    return above(id ? byId.get(id)?.parentId : null).find(other => other.restrictedHere && !kept.includes(other));
  }

  // a move that takes a page out from under one restricting it, until that is confirmed
  let unrestricting = $state<{ parentId: string | null; position: number; id?: string; title: string } | null>(null);

  function moveConfirmed() {
    const pending = unrestricting;
    unrestricting = null;
    if (!pending) {
      return;
    }
    move(pending.parentId, pending.position, pending.id, true).then(moved => {
      if (moved) {
        choosingPlace = false;
        notifications.success($LL.wikiMoved());
      }
    });
  }

  // moves the page open, or another that is dragged in the tree
  function move(parentId: string | null, position: number, id = page?.id, confirmed = false) {
    const left = confirmed ? undefined : restrictionLeft(id, parentId);
    if (left) {
      unrestricting = { parentId, position, id, title: left.title };
      return Promise.resolve(false);
    }

    return xfetch(`${pagesPath}/${id}/position`, { method: 'PUT', body: { parentId, position } })
      .then(() => {
        if (page && page.id === id) {
          page.parentId = parentId;
        }
        loadPages();
        return true;
      })
      .catch(async error => {
        // the tree changes only once the move has, so a refused one leaves the page where it was
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'WIKI_PARENT_INVALID'
            ? $LL.wikiMoveInvalid()
            : code === 'WIKI_SHARED_ADMIN_ONLY'
              ? $LL.wikiSharedAdminOnly()
              : $LL.wikiMoveError(),
        );
        return false;
      });
  }

  // last among the pages at the new place, which the page itself isn't one of
  function moveTo(parentId: string | null) {
    const id = page?.id;
    const position = (pages ?? []).filter(other => other.parentId === parentId && other.id !== id).length;
    move(parentId, position).then(moved => {
      if (moved) {
        choosingPlace = false;
        notifications.success($LL.wikiMoved());
      }
    });
  }

  function clone(title: string, includeChildren: boolean) {
    cloneSaving = true;
    data(`${pagesPath}/${page?.id}/clone`, { method: 'POST', body: { title, includeChildren } })
      .then((copy: WikiPage) => {
        cloning = false;
        notifications.success($LL.wikiCloned());
        loadPages();
        router.route(`${basePath}/${copy.id}`);
      })
      .catch(async (error: any) => {
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'WIKI_SHARED_ADMIN_ONLY'
            ? $LL.wikiSharedAdminOnly()
            : error?.[1]?.status === 409
              ? $LL.wikiCloneFull()
              : $LL.wikiCloneError(),
        );
      })
      .finally(() => (cloneSaving = false));
  }

  async function transferFailed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'WIKI_FULL'
        ? $LL.wikiTransferFull()
        : code === 'IMAGE_QUOTA_REACHED'
          ? $LL.wikiTransferImages()
          : code === 'ATTACHMENT_QUOTA_REACHED' || code === 'ATTACHMENTS_UNAVAILABLE'
            ? $LL.wikiTransferFiles()
            : code === 'WIKI_PAGE_CHANGED'
              ? $LL.wikiTransferChanged()
              : code === 'WIKI_TRANSFER_INVALID' || code === 'PROJECT_ARCHIVED'
                ? $LL.wikiTransferUnavailable()
                : $LL.wikiTransferError(),
    );
  }

  function transfer(to: { target: WikiTarget; parentId: string | null; move: boolean; includeChildren: boolean }) {
    transferSaving = true;
    const body = {
      kind: to.target.kind,
      id: to.target.id,
      parentId: to.parentId,
      move: to.move,
      includeChildren: to.includeChildren,
    };
    data(`${pagesPath}/${page?.id}/transfer`, { method: 'POST', body })
      .then((result: WikiTransferResult) => {
        transferring = false;
        notifications.success(to.move ? $LL.wikiTransferMoved({ name: to.target.name }) : $LL.wikiTransferCloned({ name: to.target.name }));
        loadPages();
        router.route(`${AppConfig.PathPrefix}${result.target.wikiPath}/${result.id}`);
      })
      .catch(transferFailed)
      .finally(() => (transferSaving = false));
  }

  function saveLook(look: { icon: string; cover: string }) {
    const id = page?.id;
    xfetch(`${pagesPath}/${id}/appearance`, { method: 'PUT', body: look })
      .then(() => {
        if (page && page.id === id) {
          page.icon = look.icon;
          page.cover = look.cover;
          dressing = false;
        }
        loadPages();
      })
      .catch(() => notifications.danger($LL.wikiLookError()));
  }

  function toggleFavorite(id: string) {
    const mark = !favorites!.includes(id);
    xfetch(`${favoritesPath}/${id}`, { method: mark ? 'PUT' : 'DELETE' })
      .then(() => (favorites = mark ? [...favorites!, id] : favorites!.filter(other => other !== id)))
      .catch(() => notifications.danger($LL.wikiFavoriteError()));
  }

  // the pages in the order they are listed, which J and K go through
  const listedOrder = $derived(labelFilter ? labeled.map(other => other.id) : treeOrder(pages ?? []));

  function step(by: 1 | -1) {
    const next = neighbour(listedOrder, pageId, by);
    if (next) {
      router.route(`${basePath}/${next}`);
    }
  }

  // to the box for a comment, which is below the page
  function comment() {
    const box = document.querySelector<HTMLElement>('[data-testid="wiki-comments"] [data-testid="comment-editor"] [contenteditable="true"]');
    box?.scrollIntoView({ block: 'center' });
    box?.focus();
  }

  function toggleWatch() {
    if (page && watches) {
      setWatch(page.id, !(page.id in watches));
    }
  }

  function setWatch(id: string, watching: boolean, includeChildren = false) {
    xfetch(`${watchesPath}/${id}`, watching ? { method: 'PUT', body: { includeChildren } } : { method: 'DELETE' })
      .then(() => {
        const next = { ...watches };
        if (watching) {
          next[id] = includeChildren;
        } else {
          delete next[id];
        }
        watches = next;
      })
      .catch(() => notifications.danger($LL.wikiWatchError()));
  }

  function moveOut() {
    const parent = pages?.find(other => other.id === page?.parentId);
    if (!parent) {
      return;
    }
    const beside = pages!.filter(other => other.parentId === parent.parentId);
    move(parent.parentId, beside.findIndex(other => other.id === parent.id) + 1);
  }

  function moveIn() {
    const above = siblings[index - 1];
    move(above.id, pages?.filter(other => other.parentId === above.id).length ?? 0);
  }

  function remove() {
    deleting = false;
    xfetch(`${pagesPath}/${page?.id}`, { method: 'DELETE' })
      .then(() => {
        forget(keyFor(page?.id ?? null));
        loadPages();
        router.route(basePath);
      })
      .catch(error =>
        notifications.danger(error?.[1]?.status === 403 ? $LL.wikiDeleteForbidden() : $LL.wikiDeleteError()),
      );
  }

  onMount(() => {
    loadPages();
    loadRecent();

    const unguard = guardLeaving({
      holds: to => dirty() && (!to || to.pathname !== window.location.pathname),
      ask: proceed => (leaving = proceed),
    });
    // closing the browser doesn't wait for the pause
    window.addEventListener('pagehide', keep);
    window.addEventListener('beforeprint', printBeforeBrowser);
    window.addEventListener('afterprint', printAfterBrowser);

    return () => {
      keep();
      window.removeEventListener('pagehide', keep);
      window.removeEventListener('beforeprint', printBeforeBrowser);
      window.removeEventListener('afterprint', printAfterBrowser);
      unguard();
    };
  });

  const moveClass =
    'rounded p-1.5 hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-40 dark:hover:bg-gray-700';

  // the file is sent by the server as a download whatever it is, which a link made here and clicked takes
  function download(path: string) {
    const link = document.createElement('a');
    link.href = `${AppConfig.PathPrefix}${path}`;
    link.download = '';
    link.click();
  }

  const printed = (shown: WikiPage, depth: number): PrintPage => ({
    id: shown.id,
    title: shown.title,
    icon: shown.icon ?? '',
    depth,
    bodyHtml: shown.bodyHtml,
    items: shown.items,
  });

  function printPage() {
    if (page) {
      printing = [printed(page, 0)];
    }
  }

  // each page of the tree below this one is read, a few at a time
  async function printSubpages() {
    if (!page || !pages || printLoading) {
      return;
    }
    const order = printOrder(pages, page.id);
    const read: WikiPage[] = new Array(order.length);
    let next = 0;
    printLoading = true;
    try {
      await Promise.all(
        Array.from({ length: Math.min(5, order.length) }, async () => {
          while (next < order.length) {
            const at = next++;
            read[at] = order[at].id === page?.id ? page : await data(`${pagesPath}/${order[at].id}`);
          }
        }),
      );
      printing = read.map((shown, at) => printed(shown, order[at].depth));
    } catch {
      notifications.danger($LL.wikiPrintError());
    } finally {
      printLoading = false;
    }
  }

  async function loadPrintComments(id: string): Promise<PrintComment[]> {
    const found: any[] = await data(`${apiPrefix}/wiki/pages/${id}/comments`);

    return threadComments(found ?? []).flatMap(thread =>
      [thread.comment, ...thread.replies].map(comment => ({
        id: comment.id,
        userName: (comment as any).user_name ?? '',
        createdAt: comment.created_date,
        html: comment.comment,
        reply: comment.id !== thread.comment.id,
        resolved: !!thread.comment.resolvedAt,
      })),
    );
  }

  // the browser's print, from the menu or Ctrl+P, prints the page open as the view does and not the app around it
  function printBeforeBrowser() {
    if (page && !form && !printing && !inTrash) {
      printingFromBrowser = true;
      printPage();
      flushSync();
    }
  }

  function printAfterBrowser() {
    if (printingFromBrowser) {
      printingFromBrowser = false;
      printing = null;
    }
  }

  const pinned = $derived(!!page && !!home?.pinnedIds.includes(page.id));
  const isHome = $derived(!!page && home?.homePageId === page.id);

  async function setPinned(on: boolean) {
    try {
      await xfetch(`${pagesPath}/${page?.id}/pin`, { method: 'PUT', body: { pinned: on } });
      loadHome();
    } catch (error) {
      notifications.danger((await apiErrorCode(error)) === 'WIKI_PINNED_FULL' ? $LL.wikiPinFull() : $LL.wikiPinError());
    }
  }

  async function setHome(on: boolean) {
    try {
      await xfetch(`${apiPrefix}/wiki/home`, { method: 'PUT', body: { pageId: on ? page?.id : '' } });
      notifications.success(on ? $LL.wikiHomeSet() : $LL.wikiHomeCleared());
      loadHome();
    } catch {
      notifications.danger($LL.wikiHomeError());
    }
  }

  const hasSubpages = $derived(!!pages?.some(other => other.parentId === page?.id));

  const importExportActions = $derived([
    {
      label: $LL.wikiImport(),
      icon: Upload,
      testId: 'wiki-import',
      disabled: form !== null,
      onclick: () => picker?.click(),
    },
    ...(canWrite
      ? [
          {
            label: $LL.wikiImportNotion(),
            icon: Upload,
            testId: 'wiki-import-notion',
            onclick: () => (notionImporting = true),
          },
        ]
      : []),
    ...(isAdmin
      ? [
          {
            label: $LL.wikiImportConfluence(),
            icon: Upload,
            testId: 'wiki-import-confluence',
            onclick: () => (importing = true),
          },
          {
            label: $LL.wikiExport(),
            icon: Download,
            testId: 'wiki-export',
            onclick: () => download(`${apiPrefix}/wiki/export`),
          },
          {
            label: $LL.wikiExportNotion(),
            icon: Download,
            testId: 'wiki-export-notion',
            onclick: () => download(`${apiPrefix}/wiki/export?format=notion`),
          },
          {
            label: $LL.wikiExportConfluence(),
            icon: Download,
            testId: 'wiki-export-confluence',
            onclick: () => download(`${apiPrefix}/wiki/export?format=confluence`),
          },
        ]
      : []),
  ]);

  // where the page is in the tree and in the wikis
  const organizeActions = $derived([
    {
      label: $LL.wikiMoveUp(),
      icon: ArrowUp,
      testId: 'wiki-move-up',
      disabled: index < 1,
      onclick: () => move(page!.parentId, index - 1),
    },
    {
      label: $LL.wikiMoveDown(),
      icon: ArrowDown,
      testId: 'wiki-move-down',
      disabled: index < 0 || index >= siblings.length - 1,
      onclick: () => move(page!.parentId, index + 1),
    },
    { label: $LL.wikiMoveIn(), icon: IndentIncrease, testId: 'wiki-move-in', disabled: index < 1, onclick: moveIn },
    {
      label: $LL.wikiMoveOut(),
      icon: IndentDecrease,
      testId: 'wiki-move-out',
      disabled: !page?.parentId,
      onclick: moveOut,
    },
    { label: $LL.wikiMoveTo(), icon: FolderInput, testId: 'wiki-move-to', onclick: () => (choosingPlace = true) },
    { label: $LL.wikiClone(), icon: Copy, testId: 'wiki-clone', onclick: () => (cloning = true) },
    {
      label: $LL.wikiTransfer(),
      icon: ArrowRightLeft,
      testId: 'wiki-transfer',
      onclick: () => (transferring = true),
    },
  ]);

  const watchActions = $derived.by(() => {
    if (!watches || !page) {
      return [];
    }
    const id = page.id;
    const watching = id in watches;

    return [
      ...(!watching
        ? [{ label: $LL.wikiWatch(), icon: Bell, testId: 'wiki-watch', onclick: () => setWatch(id, true) }]
        : []),
      ...(hasSubpages && !(watching && watches[id])
        ? [
            {
              label: $LL.wikiWatchWithChildren(),
              icon: BellPlus,
              testId: 'wiki-watch-children',
              onclick: () => setWatch(id, true, true),
            },
          ]
        : []),
      ...(watching
        ? [{ label: $LL.wikiUnwatch(), icon: BellOff, testId: 'wiki-unwatch', onclick: () => setWatch(id, false) }]
        : []),
    ];
  });

  const moreActions = $derived([
    ...watchActions,
    ...(writable
      ? [{ label: $LL.wikiLook(), icon: ImagePlus, testId: 'wiki-look', onclick: () => (dressing = !dressing) }]
      : []),
    ...(isAdmin
      ? [
          pinned
            ? { label: $LL.wikiUnpin(), icon: PinOff, testId: 'wiki-unpin', onclick: () => setPinned(false) }
            : { label: $LL.wikiPin(), icon: Pin, testId: 'wiki-pin', onclick: () => setPinned(true) },
          isHome
            ? { label: $LL.wikiClearHome(), icon: House, testId: 'wiki-clear-home', onclick: () => setHome(false) }
            : { label: $LL.wikiSetHome(), icon: House, testId: 'wiki-set-home', onclick: () => setHome(true) },
        ]
      : []),
    ...(canRestrict
      ? [
          {
            label: $LL.wikiRestrictions(),
            icon: Lock,
            testId: 'wiki-restrictions',
            onclick: () => (restricting = true),
          },
        ]
      : []),
    ...(isAdmin && AppConfig.FeatureWikiPublicLinks
      ? [{ label: $LL.wikiShare(), icon: Globe, testId: 'wiki-share', onclick: () => (sharing = true) }]
      : []),
    {
      label: $LL.wikiDownload(),
      icon: Download,
      testId: 'wiki-download',
      onclick: () => download(`${pagesPath}/${page?.id}/markdown`),
    },
    {
      label: $LL.wikiPrint(),
      icon: Printer,
      testId: 'wiki-print-page',
      onclick: printPage,
    },
    ...(hasSubpages
      ? [
          {
            label: $LL.wikiPrintSubpages(),
            icon: Printer,
            testId: 'wiki-print-subpages',
            disabled: printLoading,
            onclick: printSubpages,
          },
          {
            label: $LL.wikiExportPage(),
            icon: FileArchive,
            testId: 'wiki-export-page',
            onclick: () => download(`${apiPrefix}/wiki/export?pageId=${page?.id}`),
          },
        ]
      : []),
    {
      label: $LL.wikiExportPageNotion(),
      icon: FileArchive,
      testId: 'wiki-export-page-notion',
      onclick: () => download(`${apiPrefix}/wiki/export?pageId=${page?.id}&format=notion`),
    },
    {
      label: $LL.wikiExportPageConfluence(),
      icon: FileArchive,
      testId: 'wiki-export-page-confluence',
      onclick: () => download(`${apiPrefix}/wiki/export?pageId=${page?.id}&format=confluence`),
    },
    ...(canDelete
      ? [
          {
            label: $LL.delete(),
            icon: Trash2,
            testId: 'wiki-delete',
            className: 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-gray-700',
            onclick: () => (deleting = true),
          },
        ]
      : []),
  ]);
</script>

<WikiShortcuts
  hasPage={!!page && !inTrash && !atChanges}
  canWrite={writable}
  writing={form !== null}
  canSave={form !== null && !theirs && !saving && !uploading && !!title.trim()}
  watching={page && watches ? page.id in watches : null}
  onEdit={edit}
  onAddSubpage={() => page && addPage(page.id)}
  onSave={() => save()}
  onNext={() => step(1)}
  onPrevious={() => step(-1)}
  onComment={comment}
  onWatch={toggleWatch}
/>

<div class="flex flex-col gap-6 md:flex-row" data-wiki>
  <nav class="shrink-0 md:w-64" aria-label={$LL.wikiPages()}>
    {#if canWrite}
      <div class="mb-2 flex items-center justify-between gap-1">
        <button
          type="button"
          class="flex items-center gap-1 px-2 text-blue-600 hover:underline dark:text-sky-400"
          data-testid="wiki-add-page"
          onclick={() => addPage(null)}
        >
          <Plus class="h-4 w-4" aria-hidden="true" />
          {$LL.wikiAddPage()}
        </button>
        <ActionsMenu
          Icon={ArrowUpDown}
          label={$LL.wikiImportExport()}
          ariaLabel={$LL.wikiImportExport()}
          testId="wiki-import-export"
          iconSize="medium"
          minWidthClass="min-w-56"
          actions={importExportActions}
        />
      </div>
      <input
        bind:this={picker}
        type="file"
        accept=".md,.markdown,.txt,text/markdown"
        class="hidden"
        aria-label={$LL.wikiMarkdownFile()}
        onchange={importFile}
      />
      {#if notionImporting}
        <WikiNotionImport
          path="{apiPrefix}/wiki/import"
          pages={pages ?? []}
          pageId={page?.id}
          {xfetch}
          {notifications}
          onImported={loadPages}
          toggleClose={() => (notionImporting = false)}
        />
      {/if}
      {#if importing}
        <WikiImport
          path="{apiPrefix}/wiki/import"
          {xfetch}
          {notifications}
          onImported={loadPages}
          toggleClose={() => (importing = false)}
        />
      {/if}
      <WikiTemplates
        onDecision={addDecision}
        onRunbook={addRunbook}
        path="{apiPrefix}/wiki/templates"
        page={page && !form && page.id === pageId ? page : null}
        {isAdmin}
        disabled={form !== null}
        {xfetch}
        {notifications}
        onUse={fromTemplate}
        {apiPrefix}
        {uploadImage}
        {uploadFile}
      />
    {/if}
    {#if pages}
      {#if pages.length}
        <WikiSearch {apiPrefix} {basePath} {people} {xfetch} {notifications} onSearching={on => (searching = on)} />
        {#if !searching}
        {#if home?.homePageId && pages.some(other => other.id === home?.homePageId)}
          <a
            class="mb-2 flex items-center gap-1 rounded px-2 py-1 {pageId === home.homePageId
              ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
              : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
            href="{basePath}/{home.homePageId}"
            data-testid="wiki-home"
          >
            <House class="h-4 w-4" aria-hidden="true" />
            {$LL.wikiHome()}
          </a>
        {/if}
        <WikiQuickLinks
          title={$LL.wikiPinned()}
          testid="wiki-pinned"
          items={(home?.pinnedIds ?? []).flatMap(id => pages?.filter(other => other.id === id) ?? [])}
          {basePath}
          selected={pageId}
        />
        <WikiQuickLinks
          title={$LL.wikiRecent()}
          testid="wiki-recent"
          items={recent.filter(other => other.id !== pageId && pages?.some(known => known.id === other.id)).slice(0, 5)}
          {basePath}
        />
        {#if starred.length}
          <section class="mb-2 border-b border-gray-300 pb-2 dark:border-gray-600" data-testid="wiki-favorites">
            <h3 class="px-2 text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.wikiFavorites()}</h3>
            <ul>
              {#each starred as other (other.id)}
                <li>
                  <a class="block break-words rounded px-2 py-1 hover:bg-gray-200 dark:hover:bg-gray-700" href="{basePath}/{other.id}">
                    {#if other.icon}<span class="me-1" aria-hidden="true">{other.icon}</span>{/if}{other.title}
                  </a>
                </li>
              {/each}
            </ul>
          </section>
        {/if}
        {#if labels.length}
          <select
            class="mb-2 w-full rounded border border-gray-300 bg-white p-1 text-sm dark:border-gray-600 dark:bg-gray-800"
            aria-label={$LL.wikiLabelFilter()}
            bind:value={labelFilter}
            data-testid="wiki-label-filter"
          >
            <option value="">{$LL.wikiLabelFilterAll()}</option>
            {#each labels as label (label.id)}
              <option value={label.id}>{label.name}</option>
            {/each}
          </select>
        {/if}
        {#if labelFilter}
          <ul data-testid="wiki-labeled">
            {#each labeled as other (other.id)}
              <li>
                <a
                  class="block break-words rounded px-2 py-1 {other.id === pageId
                    ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
                    : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
                  href="{basePath}/{other.id}"
                >
                  {#if other.icon}<span class="me-1" aria-hidden="true">{other.icon}</span>{/if}{other.title}
                </a>
              </li>
            {/each}
          </ul>
        {:else}
          <WikiTree
            {pages}
            {basePath}
            selected={pageId}
            canMove={canWrite && form === null}
            onMove={(id, place) => move(place.parentId, place.position, id)}
          />
        {/if}
        {/if}
      {:else}
        <p class="px-2 text-gray-500 dark:text-gray-400">{$LL.wikiNone()}</p>
      {/if}
    {/if}
    <a
      class="mt-4 flex items-center gap-1 rounded px-2 py-1 {atChanges
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/changes"
      aria-current={atChanges ? 'page' : undefined}
    >
      <History class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiChanges()}
    </a>
    <a
      class="flex items-center gap-1 rounded px-2 py-1 {atVerify
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/verification"
      aria-current={atVerify ? 'page' : undefined}
      data-testid="wiki-verify-report-link"
    >
      <BadgeCheck class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiVerifyReport()}
    </a>
    <a
      class="flex items-center gap-1 rounded px-2 py-1 {atDecisions
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/decisions"
      aria-current={atDecisions ? 'page' : undefined}
      data-testid="wiki-decisions-link"
    >
      <Scale class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiDecisionLog()}
    </a>
    <a
      class="flex items-center gap-1 rounded px-2 py-1 {atLinks
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/links"
      aria-current={atLinks ? 'page' : undefined}
      data-testid="wiki-broken-links-link"
    >
      <Link2Off class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiBrokenLinks()}
    </a>
    <a
      class="flex items-center gap-1 rounded px-2 py-1 {atRunbooks
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/runbooks"
      aria-current={atRunbooks ? 'page' : undefined}
      data-testid="wiki-runbooks-link"
    >
      <BookOpenCheck class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiRunbooks()}
    </a>
    <a
      class="flex items-center gap-1 rounded px-2 py-1 {atQuestions
        ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
        : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
      href="{basePath}/questions"
      aria-current={atQuestions ? 'page' : undefined}
      data-testid="wiki-questions-link"
    >
      <CircleHelp class="h-4 w-4" aria-hidden="true" />
      {$LL.wikiQuestions()}
    </a>
    {#if canWrite}
      <a
        class="flex items-center gap-1 rounded px-2 py-1 {inTrash
          ? 'bg-indigo-100 font-semibold dark:bg-indigo-900'
          : 'hover:bg-gray-200 dark:hover:bg-gray-700'}"
        href="{basePath}/trash"
        aria-current={inTrash ? 'page' : undefined}
      >
        <Trash2 class="h-4 w-4" aria-hidden="true" />
        {$LL.wikiTrash()}
      </a>
    {/if}
  </nav>

  <article class="min-w-0 flex-1">
    {#each drafts as found (found.key)}
      <div
        class="mb-4 flex flex-wrap items-center gap-3 rounded-lg border border-amber-400 p-3"
        data-testid="wiki-draft"
      >
        <p class="min-w-0 flex-1">
          {found.id
            ? $LL.wikiDraftFound({ date: when(found.draft.savedAt) })
            : $LL.wikiDraftNewFound({ date: when(found.draft.savedAt) })}
        </p>
        <HollowButton onClick={() => resume(found.id, found.draft)} testid="wiki-draft-continue">
          {$LL.wikiDraftContinue()}
        </HollowButton>
        <HollowButton color="red" onClick={() => (discarding = found.key)} testid="wiki-draft-discard">
          {$LL.wikiDraftDiscard()}
        </HollowButton>
      </div>
    {/each}
    {#if inTrash && canWrite && !form}
      <WikiTrash
        trashPath="{apiPrefix}/wiki/trash"
        {isAdmin}
        {xfetch}
        {notifications}
        onRestored={restored}
      />
    {:else if form}
      <form
        class="space-y-3"
        onsubmit={event => {
          event.preventDefault();
          save();
        }}
      >
        <TextInput
          bind:value={title}
          aria-label={$LL.wikiPageTitle()}
          placeholder={$LL.wikiPageTitle()}
          maxlength={200}
          required
          data-testid="wiki-title"
        />
        {#if form.restored}
          <div
            class="flex flex-wrap items-center gap-3 rounded-lg border border-amber-400 p-3"
            role="status"
            data-testid="wiki-draft-restored"
          >
            <p class="min-w-0 flex-1">
              {$LL.wikiDraftRestored({ date: when(form.restored.savedAt) })}
              {#if page && form.version && form.version !== page.version}
                {$LL.wikiDraftStale()}
              {/if}
            </p>
            <HollowButton color="red" onClick={() => (discarding = form!.key)} testid="wiki-draft-start-over">
              {$LL.wikiDraftDiscard()}
            </HollowButton>
          </div>
        {/if}
        {#key form}
          <WikiEditor
            content={form.start}
            live={form.version > 0 && form.start.format === 'rich' && page ? liveFor(page.id) : undefined}
            {apiPrefix}
            {xfetch}
            {notifications}
            {uploadImage}
            {uploadFile}
            {people}
            {pageLinks}
            labelNames={labels.map(label => label.name)}
            onBusy={(busy: boolean) => (uploading = busy)}
            onChange={(next: WikiContent) => (content = next)}
          />
        {/key}

        {#if theirs}
          <div class="rounded-lg border border-amber-400 p-3" role="alert">
            <p class="mb-2">{$LL.wikiChanged()}</p>
            <SolidButton onClick={() => save(theirs!.version)} disabled={saving || uploading} testid="wiki-save-over">
              {$LL.wikiSaveOver()}
            </SolidButton>
          </div>
          <section
            class="rounded-lg bg-white p-4 shadow dark:bg-gray-800"
            aria-label={$LL.wikiTheirVersion()}
            data-testid="wiki-their-version"
          >
            <h2 class="text-xl font-semibold">{theirs.title}</h2>
            <RichText html={theirs.bodyHtml} />
          </section>
        {/if}

        <div class="flex justify-end gap-2">
          <HollowButton onClick={cancel} testid="wiki-cancel">{$LL.cancel()}</HollowButton>
          {#if !theirs}
            <SolidButton type="submit" disabled={saving || uploading || !title.trim()} testid="wiki-save">{$LL.save()}</SolidButton>
          {/if}
        </div>
      </form>
    {:else if atQuestions && !form}
      {#key apiPrefix}
        <WikiQuestions
          wikiPath="{apiPrefix}/wiki"
          {basePath}
          {canWrite}
          {isAdmin}
          {pages}
          {labels}
          {people}
          {uploadImage}
          {xfetch}
          {notifications}
        />
      {/key}
    {:else if atDecisions && !form}
      {#key apiPrefix}
        <WikiDecisionLog
          wikiPath="{apiPrefix}/wiki"
          {basePath}
          {canWrite}
          {xfetch}
          {notifications}
          onNew={addDecision}
        />
      {/key}
    {:else if atLinks && !form}
      {#key apiPrefix}
        <WikiBrokenLinks wikiPath="{apiPrefix}/wiki" {basePath} {xfetch} {notifications} />
      {/key}
    {:else if atRunbooks && !form}
      {#key apiPrefix}
        <WikiRunbookList
          wikiPath="{apiPrefix}/wiki"
          {basePath}
          {canWrite}
          {xfetch}
          {notifications}
          onNew={addRunbook}
        />
      {/key}
    {:else if atVerify && !form}
      {#key apiPrefix}
        <WikiVerifyReport wikiPath="{apiPrefix}/wiki" {basePath} {isAdmin} {xfetch} {notifications} />
      {/key}
    {:else if atChanges || (!pageId && landing && pages?.length)}
      {#key apiPrefix}
        <WikiChanges
          changesPath="{apiPrefix}/wiki/changes"
          {basePath}
          canSeeTrash={canWrite}
          {landing}
          onLanding={setLanding}
          {xfetch}
          {notifications}
        />
      {/key}
    {:else if page && history}
      <WikiHistory
        pagePath="{pagesPath}/{page.id}"
        current={page}
        canRestore={canWrite}
        {xfetch}
        {notifications}
        onRestore={restore}
        onClose={closeHistory}
      />
    {:else if page}
      {#if page.cover?.startsWith('color:')}
        <div
          class="mb-4 h-32 rounded-lg"
          style="background: {COVER_COLORS[page.cover.slice('color:'.length)]}"
          data-testid="wiki-cover"
        ></div>
      {:else if page.cover}
        <img src={page.cover} alt="" class="mb-4 h-48 w-full rounded-lg object-cover" data-testid="wiki-cover" />
      {/if}
      {#if pages}
        <WikiBreadcrumbs {pages} pageId={page.id} {basePath} />
      {/if}
      {#if canWrite && page.readOnly}
        <p class="mb-2 text-sm text-gray-600 dark:text-gray-400" role="status" data-testid="wiki-page-read-only">
          {$LL.wikiRestrictionReadOnly()}
        </p>
      {/if}
      <div class="mb-2 flex flex-wrap items-start justify-between gap-2">
        <h2 class="min-w-0 break-words text-3xl font-semibold dark:text-white" data-testid="wiki-page-title">
          {#if page.icon}<span class="me-2" aria-hidden="true">{page.icon}</span>{/if}{page.title}
          {#if page.restricted}
            <Lock
              class="ms-2 inline h-5 w-5 text-gray-500 dark:text-gray-400"
              aria-label={$LL.wikiRestricted()}
              data-testid="wiki-page-restricted"
            />
          {/if}
        </h2>
        <div class="flex flex-wrap items-center gap-1">
          {#if favorites}
            {@const marked = favorites.includes(page.id)}
            <button
              type="button"
              class="{moveClass} {marked ? 'text-amber-500' : ''}"
              aria-pressed={marked}
              aria-label={$LL.wikiFavorite()}
              title={$LL.wikiFavorite()}
              onclick={() => toggleFavorite(page!.id)}
            >
              <Star class="h-4 w-4" fill={marked ? 'currentColor' : 'none'} aria-hidden="true" />
            </button>
          {/if}
          {#if writable}
            <HollowButton onClick={() => addPage(page!.id)} testid="wiki-add-subpage">
              {$LL.wikiAddSubpage()}
            </HollowButton>
            <ActionsMenu
              Icon={FolderInput}
              label={$LL.wikiOrganize()}
              ariaLabel={$LL.wikiOrganize()}
              testId="wiki-organize"
              iconSize="medium"
              minWidthClass="min-w-64"
              actions={organizeActions}
            />
          {/if}
          <ActionsMenu
            label={$LL.wikiMore()}
            ariaLabel={$LL.wikiMore()}
            testId="wiki-more"
            iconSize="medium"
            minWidthClass="min-w-56"
            actions={moreActions}
          />
          <HollowButton onClick={() => (history = true)} testid="wiki-history-open">{$LL.wikiHistory()}</HollowButton>
          {#if writable}
            <SolidButton onClick={edit} testid="wiki-edit">{$LL.edit()}</SolidButton>
          {/if}
        </div>
      </div>
      {#if page.shared && AppConfig.FeatureWikiPublicLinks}
        <p class="mb-2 flex items-center gap-1 text-sm font-semibold text-amber-700 dark:text-amber-400" data-testid="wiki-public">
          <Globe class="h-4 w-4" aria-hidden="true" />
          {$LL.wikiSharePublic()}
        </p>
      {/if}
      <div class="mb-2 flex flex-wrap items-center gap-2 text-sm" data-testid="wiki-page-details">
        {#each page.labels ?? [] as label (label.id)}
          <span class="rounded-full bg-indigo-100 px-2 py-0.5 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-100">
            {label.name}
          </span>
        {/each}
        {#if page.ownerName}
          <span class="text-gray-600 dark:text-gray-400" data-testid="wiki-page-owner">
            {$LL.wikiOwnedBy({ name: page.ownerName })}
          </span>
        {/if}
        {#if page.reviewBy}
          <span
            class={page.reviewOverdue ? 'font-semibold text-red-700 dark:text-red-400' : 'text-gray-600 dark:text-gray-400'}
            data-testid="wiki-page-review"
          >
            {page.reviewOverdue
              ? $LL.wikiReviewOverdue({ date: page.reviewBy })
              : $LL.wikiReviewDue({ date: page.reviewBy })}
          </span>
        {/if}
        {#if writable}
          <button
            type="button"
            class="text-blue-600 hover:underline dark:text-sky-400"
            onclick={() => (editingDetails = true)}
            data-testid="wiki-details-open"
          >
            {$LL.wikiEditDetails()}
          </button>
        {/if}
      </div>
      {#key page.id}
        <WikiDecisionPanel
          path="{pagesPath}/{page.id}/decision"
          logPath="{apiPrefix}/wiki/decisions"
          {basePath}
          pageId={page.id}
          decision={page.decision}
          canManage={writable}
          {xfetch}
          {notifications}
          onChange={() => {
            loadPage(pageId);
            loadPages();
          }}
        />
      {/key}
      {#key page.id}
        <WikiRunbookPanel
          path="{pagesPath}/{page.id}/runbook"
          servicesPath="{apiPrefix}/wiki/runbooks/services"
          runbook={page.runbook}
          canManage={writable}
          progress={runbookProgress}
          onReset={() => runbookSteps?.reset()}
          {xfetch}
          {notifications}
          onChange={() => {
            loadPage(pageId);
            loadPages();
          }}
        />
      {/key}
      {#key page.id}
        <WikiVerification
          path="{pagesPath}/{page.id}/verification"
          verification={page.verification}
          canManage={writable}
          {xfetch}
          {notifications}
          onChange={() => {
            loadPage(pageId);
            loadPages();
          }}
        />
      {/key}
      {#key page.id}
        <WikiApproval
          path="{pagesPath}/{page.id}/approval"
          peoplePath="{apiPrefix}/wiki/mentionable"
          version={page.version}
          userId={$user.id ?? ''}
          canManage={writable}
          canSetup={canRestrict}
          canApprove={isAdmin || page.ownerId !== $user.id}
          {xfetch}
          {notifications}
          onChange={loadPages}
          onStale={() => loadPage(pageId)}
        />
      {/key}
      <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
        {$LL.wikiSavedBy({ name: page.updatedByName || '?', date: new Date(page.updatedAt).toLocaleString() })}
      </p>
      {#if dressing}
        <PageLook
          icon={page.icon ?? ''}
          cover={page.cover ?? ''}
          {uploadImage}
          onSave={saveLook}
          onClose={() => (dressing = false)}
        />
      {/if}
      {#if page.bodyHtml}
        {#if !hasBlock(page.bodyHtml, 'toc')}
          <PageContents root={shownBody} html={page.bodyHtml} />
        {/if}
        <div bind:this={shownBody}>
          <RichText html={page.bodyHtml} testid="wiki-body" />
        </div>
      {:else}
        <p class="text-gray-500 dark:text-gray-400">{$LL.wikiPageEmpty()}</p>
      {/if}
      {#if page.showChildren && pages && !hasBlock(page.bodyHtml, 'children')}
        <WikiSubpages {pages} pageId={page.id} {basePath} />
      {/if}
      {#if page.backlinks?.length}
        <section class="mt-8 border-t border-gray-300 pt-3 dark:border-gray-600" data-testid="wiki-backlinks">
          <h3 class="mb-1 font-semibold dark:text-white">{$LL.wikiBacklinks()}</h3>
          <ul>
            {#each page.backlinks as link (link.id)}
              <li>
                <a class="text-blue-600 hover:underline dark:text-sky-400" href="{basePath}/{link.id}">{link.title}</a>
              </li>
            {/each}
          </ul>
        </section>
      {/if}
      {#if editingDetails}
        <WikiPageDetails
          {apiPrefix}
          {page}
          {labels}
          {isAdmin}
          canSetOwner={canRestrict}
          {xfetch}
          {notifications}
          onSaved={(saved, all) => {
            page = saved;
            labels = all;
            loadPages();
          }}
          onClose={() => (editingDetails = false)}
        />
      {/if}
      {#if restricting}
        <WikiRestriction
          path="{pagesPath}/{page.id}/restriction"
          peoplePath="{apiPrefix}/wiki/mentionable"
          {xfetch}
          {notifications}
          onChange={restricted => {
            page = page && { ...page, restricted };
            loadPages();
          }}
          toggleClose={() => (restricting = false)}
        />
      {/if}
      {#if sharing}
        <WikiShare
          path="{pagesPath}/{page.id}/share"
          settingsPath="{apiPrefix}/wiki/share/settings"
          {xfetch}
          {notifications}
          onChange={shared => page && (page = { ...page, shared })}
          toggleClose={() => (sharing = false)}
        />
      {/if}
      {#if printLoading}
        <p class="mb-2 text-sm text-gray-500 dark:text-gray-400" role="status" data-testid="wiki-print-loading">
          {$LL.wikiPrintLoading()}
        </p>
      {/if}
      {#if printing}
        <PrintView
          title={printing[0].title}
          pages={printing}
          {apiPrefix}
          {xfetch}
          loadComments={loadPrintComments}
          onCommentsError={() => notifications.danger($LL.wikiPrintCommentsError())}
          onClose={() => {
            printingFromBrowser = false;
            printing = null;
          }}
        />
      {/if}
      {#if choosingPlace && pages}
        <WikiMoveTo {pages} pageId={page.id} onMove={moveTo} onClose={() => (choosingPlace = false)} />
      {/if}
      {#if cloning}
        <WikiClone
          title={page.title}
          hasChildren={!!pages?.some(other => other.parentId === page?.id)}
          saving={cloneSaving}
          onClone={clone}
          onClose={() => (cloning = false)}
        />
      {/if}
      {#if transferring}
        <WikiTransfer
          {apiPrefix}
          hasChildren={!!pages?.some(other => other.parentId === page?.id)}
          saving={transferSaving}
          {xfetch}
          {notifications}
          onTransfer={transfer}
          onClose={() => (transferring = false)}
        />
      {/if}
      {#key page.id}
        <WikiPageQuestions wikiPath="{apiPrefix}/wiki" {basePath} pageId={page.id} {canWrite} {xfetch} />
        <WikiComments
          path="{apiPrefix}/wiki"
          pageId={page.id}
          bodyRoot={shownBody}
          bodyHtml={page.bodyHtml}
          {canWrite}
          {isAdmin}
          {xfetch}
          {notifications}
        />
      {/key}
    {:else if missing || inTrash}
      <p data-testid="wiki-missing">{$LL.wikiPageMissing()}</p>
    {:else if !pageId && pages?.length && homeLoaded}
      <p class="text-gray-500 dark:text-gray-400">{$LL.wikiChoosePage()}</p>
    {/if}
  </article>
</div>

{#if leaving}
  <DiscardConfirmation onKeep={() => (leaving = null)} onDiscard={discard} />
{/if}

{#if discarding}
  <DiscardConfirmation
    onKeep={() => (discarding = null)}
    onDiscard={() => {
      const key = discarding!;
      discarding = null;
      if (form?.key === key) {
        startOver();
      } else {
        forget(key);
      }
    }}
  />
{/if}

{#if unrestricting}
  <DeleteConfirmation
    toggleDelete={() => (unrestricting = null)}
    handleDelete={moveConfirmed}
    confirmText={$LL.wikiMoveUnrestrictConfirm({ title: unrestricting.title })}
    confirmBtnText={$LL.wikiMoveAnyway()}
    ariaLabel={$LL.wikiMoveUnrestrictTitle()}
    permanent={false}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = false)}
    handleDelete={remove}
    confirmText={$LL.wikiDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    permanent={false}
  />
{/if}
