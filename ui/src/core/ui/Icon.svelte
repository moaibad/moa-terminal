<script lang="ts">
  // Every icon in moa is Lucide's (@lucide/svelte, ISC licence), so they
  // share one drawing style. moa names them by what they do here; this maps
  // a name to its Lucide icon, and each is imported on its own so only the
  // icons used are bundled. Provider logos are not icons: ProviderLogo.
  import type { Component } from "svelte";
  import ArrowDown from "@lucide/svelte/icons/arrow-down";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import Bot from "@lucide/svelte/icons/bot";
  import Brain from "@lucide/svelte/icons/brain";
  import Camera from "@lucide/svelte/icons/camera";
  import Check from "@lucide/svelte/icons/check";
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import ChevronUp from "@lucide/svelte/icons/chevron-up";
  import ChevronsDownUp from "@lucide/svelte/icons/chevrons-down-up";
  import CircleCheck from "@lucide/svelte/icons/circle-check";
  import CircleDashed from "@lucide/svelte/icons/circle-dashed";
  import CircleDot from "@lucide/svelte/icons/circle-dot";
  import CloudDownload from "@lucide/svelte/icons/cloud-download";
  import CloudUpload from "@lucide/svelte/icons/cloud-upload";
  import CodeXml from "@lucide/svelte/icons/code-xml";
  import Copy from "@lucide/svelte/icons/copy";
  import Crosshair from "@lucide/svelte/icons/crosshair";
  import Ellipsis from "@lucide/svelte/icons/ellipsis";
  import ExternalLink from "@lucide/svelte/icons/external-link";
  import File from "@lucide/svelte/icons/file";
  import FilePlus from "@lucide/svelte/icons/file-plus";
  import Folder from "@lucide/svelte/icons/folder";
  import FolderOpen from "@lucide/svelte/icons/folder-open";
  import FolderPlus from "@lucide/svelte/icons/folder-plus";
  import Gamepad2 from "@lucide/svelte/icons/gamepad-2";
  import Gauge from "@lucide/svelte/icons/gauge";
  import GitBranch from "@lucide/svelte/icons/git-branch";
  import GitCommitVertical from "@lucide/svelte/icons/git-commit-vertical";
  import Globe from "@lucide/svelte/icons/globe";
  import GlobeOff from "@lucide/svelte/icons/globe-off";
  import History from "@lucide/svelte/icons/history";
  import Keyboard from "@lucide/svelte/icons/keyboard";
  import List from "@lucide/svelte/icons/list";
  import LoaderCircle from "@lucide/svelte/icons/loader-circle";
  import Maximize from "@lucide/svelte/icons/maximize";
  import MessageSquare from "@lucide/svelte/icons/message-square";
  import Minimize from "@lucide/svelte/icons/minimize";
  import Minus from "@lucide/svelte/icons/minus";
  import MousePointer2 from "@lucide/svelte/icons/mouse-pointer-2";
  import Palette from "@lucide/svelte/icons/palette";
  import PanelLeft from "@lucide/svelte/icons/panel-left";
  import Paperclip from "@lucide/svelte/icons/paperclip";
  import Pencil from "@lucide/svelte/icons/pencil";
  import Play from "@lucide/svelte/icons/play";
  import Plus from "@lucide/svelte/icons/plus";
  import RefreshCw from "@lucide/svelte/icons/refresh-cw";
  import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
  import Save from "@lucide/svelte/icons/save";
  import Search from "@lucide/svelte/icons/search";
  import Send from "@lucide/svelte/icons/send";
  import Settings from "@lucide/svelte/icons/settings";
  import Square from "@lucide/svelte/icons/square";
  import SquareCheck from "@lucide/svelte/icons/square-check";
  import Terminal from "@lucide/svelte/icons/terminal";
  import Trash2 from "@lucide/svelte/icons/trash-2";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import X from "@lucide/svelte/icons/x";

  const icons: Record<string, Component<Record<string, unknown>>> = {
    alert: TriangleAlert,
    "arrow-down": ArrowDown,
    "arrow-left": ArrowLeft,
    "arrow-right": ArrowRight,
    bot: Bot,
    brain: Brain,
    camera: Camera,
    check: Check,
    "chevron-down": ChevronDown,
    "chevron-right": ChevronRight,
    "chevron-up": ChevronUp,
    "circle-check": CircleCheck,
    "cloud-download": CloudDownload,
    "cloud-upload": CloudUpload,
    code: CodeXml,
    collapse: ChevronsDownUp,
    commit: GitCommitVertical,
    copy: Copy,
    crosshair: Crosshair,
    external: ExternalLink,
    file: File,
    "file-plus": FilePlus,
    folder: Folder,
    "folder-open": FolderOpen,
    "folder-plus": FolderPlus,
    gamepad: Gamepad2,
    gauge: Gauge,
    "git-branch": GitBranch,
    globe: Globe,
    "globe-off": GlobeOff,
    history: History,
    keyboard: Keyboard,
    list: List,
    loader: LoaderCircle,
    maximize: Maximize,
    message: MessageSquare,
    minimize: Minimize,
    minus: Minus,
    more: Ellipsis,
    palette: Palette,
    paperclip: Paperclip,
    pencil: Pencil,
    play: Play,
    plus: Plus,
    pointer: MousePointer2,
    refresh: RefreshCw,
    save: Save,
    search: Search,
    send: Send,
    settings: Settings,
    sidebar: PanelLeft,
    stop: Square,
    terminal: Terminal,
    "todo-doing": CircleDot,
    "todo-done": SquareCheck,
    "todo-open": CircleDashed,
    trash: Trash2,
    undo: RotateCcw,
    x: X,
  };

  let { name, size = 16, spin = false }: { name: string; size?: number; spin?: boolean } = $props();
  const Glyph = $derived(icons[name]);
</script>

{#if Glyph}<Glyph {size} strokeWidth={1.8} class={spin ? "moa-icon moa-spin" : "moa-icon"} aria-hidden="true" />{/if}

<style>
  :global(.moa-icon) { flex: none; vertical-align: -3px; }
  :global(.moa-spin) { animation: moa-spin 0.9s linear infinite; }
  @keyframes -global-moa-spin { to { transform: rotate(360deg); } }
</style>
