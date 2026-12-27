<script lang="ts">
  // A mask (issue #112) that shows the plaintext for 10 s on right click
  // (issue #114, ADR-0018). The value lives only in this component's state and
  // is dropped when the time is up or the component goes away. Word- and
  // name-list entries (ADR-0021) and private keys are never asked for.
  import { api } from '../api';

  let { traceId, type, placeholder, mask }: { traceId: string; type: string; placeholder: string; mask: string } = $props();

  const SHOW_MS = 10_000;
  const NEVER = ['word', 'kunde', 'vorname', 'nachname', 'private_key'];
  const revealable = $derived(!!placeholder && !!traceId && !NEVER.includes(type));

  let shown = $state<{ text: string; error: boolean } | undefined>();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let seq = 0;

  function show(text: string, error: boolean) {
    clearTimeout(timer);
    shown = { text, error };
    timer = setTimeout(() => (shown = undefined), SHOW_MS);
  }

  async function reveal(e: MouseEvent) {
    if (!revealable) return;
    e.preventDefault();
    e.stopPropagation();
    const n = ++seq;
    try {
      const r = await api.reveal(traceId, placeholder);
      if (n === seq) show(r.value, false);
    } catch (err) {
      if (n === seq) show((err as Error).message, true);
    }
  }

  $effect(() => () => {
    seq++;
    clearTimeout(timer);
    shown = undefined;
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<span
  class="rm"
  class:shown={shown && !shown.error}
  class:err={shown?.error}
  title="Maske"
  aria-live="polite"
  oncontextmenu={reveal}>{shown ? shown.text : mask || '–'}</span>

<style>
  .rm { border-radius: 4px; transition: background-color 0.15s ease; }
  .shown { background: var(--c-accent-soft); color: var(--c-accent); padding: 0 0.2rem; }
  .err { color: var(--c-muted); font-style: italic; }
</style>
