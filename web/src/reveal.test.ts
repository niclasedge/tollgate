import { afterEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, within } from '@testing-library/svelte';
import App from './App.svelte';
import RevealMask from './lib/components/RevealMask.svelte';
import { auth, logout } from './lib/auth.svelte';
import { json, mockFetch, redaction, sseResponse, stage, trace } from './test-helpers';

// Invented value only.
const VALUE = 'nora.beispiel@example.org';

afterEach(() => {
  logout();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function revealRoute(res: () => Response) {
  const calls: unknown[] = [];
  return {
    calls,
    route: (init: RequestInit | undefined) => {
      calls.push(JSON.parse(String(init?.body)));
      return res();
    },
  };
}

describe('Maske aufdecken (#114)', () => {
  it('shows the value for 10 s on right click, then the mask again', async () => {
    vi.useFakeTimers();
    auth.token = 'tok';
    const r = revealRoute(() => json({ value: VALUE }));
    const f = mockFetch({ 'POST /api/reveal': r.route });
    render(RevealMask, { traceId: 'abc', type: 'email', placeholder: '<redacted:email_1>', mask: 'n•••@e•••.org' });
    const el = screen.getByTitle('Maske');
    expect(el).toHaveTextContent('n•••@e•••.org');

    const ev = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
    el.dispatchEvent(ev);
    expect(ev.defaultPrevented).toBe(true);
    await vi.advanceTimersByTimeAsync(0);
    expect(el).toHaveTextContent(VALUE);
    expect(r.calls).toEqual([{ trace_id: 'abc', placeholder: '<redacted:email_1>' }]);
    const init = f.mock.calls[0][1] as RequestInit;
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer tok');

    await vi.advanceTimersByTimeAsync(9_900);
    expect(el).toHaveTextContent(VALUE);
    await vi.advanceTimersByTimeAsync(100);
    expect(el).toHaveTextContent('n•••@e•••.org');
    expect(el).not.toHaveTextContent(VALUE);
  });

  it('shows "nicht mehr verfügbar" for 10 s when the value is gone', async () => {
    vi.useFakeTimers();
    auth.token = 'tok';
    const r = revealRoute(() => json({ error: 'nicht mehr verfügbar' }, 404));
    mockFetch({ 'POST /api/reveal': r.route });
    render(RevealMask, { traceId: 'abc', type: 'email', placeholder: '<redacted:email_1>', mask: 'n•••@e•••.org' });
    const el = screen.getByTitle('Maske');
    await fireEvent.contextMenu(el);
    await vi.advanceTimersByTimeAsync(0);
    expect(el).toHaveTextContent('nicht mehr verfügbar');
    await vi.advanceTimersByTimeAsync(10_000);
    expect(el).toHaveTextContent('n•••@e•••.org');
  });

  it('never asks for word- and name-list entries, private keys or matches without placeholder', async () => {
    auth.token = 'tok';
    const f = mockFetch({});
    render(RevealMask, { traceId: 'abc', type: 'word', placeholder: '<redacted:word_1>', mask: '••• (13)' });
    render(RevealMask, { traceId: 'abc', type: 'private_key', placeholder: '<redacted:private_key_1>', mask: '••• (1704)' });
    for (const t of ['kunde', 'vorname', 'nachname']) render(RevealMask, { traceId: 'abc', type: t, placeholder: `<redacted:${t}_1>`, mask: '••• (5)' });
    render(RevealMask, { traceId: 'abc', type: 'email', placeholder: '', mask: '' });
    for (const el of screen.getAllByTitle('Maske')) {
      const ev = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
      el.dispatchEvent(ev);
      expect(ev.defaultPrevented).toBe(false);
    }
    await Promise.resolve();
    expect(f).not.toHaveBeenCalled();
    expect(screen.getAllByTitle('Maske').map((e) => e.textContent?.trim())).toEqual(['••• (13)', '••• (1704)', '••• (5)', '••• (5)', '••• (5)', '–']);
  });

  it('works on the mask in the live timeline', async () => {
    auth.token = 'tok';
    location.hash = '#/live';
    const sse = sseResponse();
    const r = revealRoute(() => json({ value: VALUE }));
    mockFetch({
      'GET /api/traces': () => json({ traces: [trace({ id: 'abc', client_name: 'laptop' })], next_before: '', next_before_id: '' }),
      'GET /api/traces/events': () => sse.response,
      'GET /api/traces/abc': () =>
        json({
          trace: trace({ id: 'abc' }),
          stages: [stage({ matches: [{ offset: 1, length: 18, type: 'email', rule: 'email', placeholder: '<redacted:email_1>', mask: 'n•••@e•••.org' }] })],
        }),
      'POST /api/reveal': r.route,
    });
    render(App);
    await fireEvent.click((await screen.findByText('laptop')).closest('button')!);
    const hits = await screen.findByRole('table', { name: 'Treffer der Stufe Redact' });
    await fireEvent.contextMenu(within(hits).getByTitle('Maske'));
    expect(await within(hits).findByText(VALUE)).toBeInTheDocument();
    expect(r.calls).toEqual([{ trace_id: 'abc', placeholder: '<redacted:email_1>' }]);
  });

  it('works on the mask in "Letzte Redactions"', async () => {
    auth.token = 'tok';
    location.hash = '#/home';
    const r = revealRoute(() => json({ value: VALUE }));
    mockFetch({
      'GET /api/status': () => json({ tollgate: { ok: true, message: '', version: 'v' }, cliproxyapi: { ok: true, message: '', version: 'v' }, accounts: [], limits: null }),
      'GET /api/costs': () => json({ from: '2026-10-04', to: '2026-10-04', rows: [] }),
      'GET /api/traces': () => json({ traces: [], next_before: '', next_before_id: '' }),
      'GET /api/redactions': () => json({ redactions: [redaction({ trace_id: 'def' })] }),
      'POST /api/reveal': r.route,
    });
    render(App);
    const panel = await screen.findByRole('region', { name: 'Letzte Redactions' });
    const [item] = await within(panel).findAllByRole('listitem');
    await fireEvent.contextMenu(within(item).getByTitle('Maske'));
    expect(await within(item).findByText(VALUE)).toBeInTheDocument();
    expect(r.calls).toEqual([{ trace_id: 'def', placeholder: '<redacted:email_1>' }]);
  });

  // The list reloads every 30 s; a value must never move to another redaction.
  it.each(['shown', 'pending'])('drops a %s value when a new redaction takes the row', async (state) => {
    auth.token = 'tok';
    location.hash = '#/home';
    let list = [redaction({ trace_id: 'def' })];
    let answer = (_: Response) => {};
    mockFetch({
      'GET /api/status': () => json({ tollgate: { ok: true, message: '', version: 'v' }, cliproxyapi: { ok: true, message: '', version: 'v' }, accounts: [], limits: null }),
      'GET /api/costs': () => json({ from: '2026-10-04', to: '2026-10-04', rows: [] }),
      'GET /api/traces': () => json({ traces: [], next_before: '', next_before_id: '' }),
      'GET /api/redactions': () => json({ redactions: list }),
      'POST /api/reveal': () => (state === 'shown' ? json({ value: VALUE }) : new Promise<Response>((res) => (answer = res))),
    });
    render(App);
    const panel = await screen.findByRole('region', { name: 'Letzte Redactions' });
    const [item] = await within(panel).findAllByRole('listitem');
    await fireEvent.contextMenu(within(item).getByTitle('Maske'));
    if (state === 'shown') await within(panel).findByText(VALUE);

    list = [redaction({ trace_id: 'new', client_name: 'neu' }), ...list];
    await fireEvent.click(screen.getByRole('button', { name: 'Aktualisieren' }));
    await within(panel).findByText('neu');
    answer(json({ value: VALUE }));
    await new Promise((r) => setTimeout(r, 20));
    expect(within(panel).queryByText(VALUE)).not.toBeInTheDocument();
  });
});
