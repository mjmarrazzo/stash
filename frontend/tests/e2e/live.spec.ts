import { expect, test } from '@playwright/test';

test.beforeEach(async ({ request }) => {
  await request.post('/api/entries/clear');
});

test('updates another device while preserving its draft, filters and sort', async ({ page, browser }) => {
  const writer = await browser.newPage({ baseURL: test.info().project.use.baseURL });
  try {
    await page.goto('/');
    await writer.goto('/');
    await expect(page.getByRole('button', { name: 'Server status' })).toHaveText('Live');
    await page.getByLabel('New stash').fill('unfinished draft');
    await page.getByRole('button', { name: 'Text', exact: true }).click();
    await page.getByLabel('Search entries').fill('handoff');
    await page.getByLabel('Sort entries').selectOption('largest');
    await expect(page.getByText('No matching entries')).toBeVisible();

    const draft = writer.getByLabel('New stash');
    for (const body of ['https://example.org/handoff', 'handoff across devices', 'handoff']) {
      await draft.fill(body);
      await draft.press('Control+Enter');
      await expect(draft).toHaveValue('');
    }
    const entries = page.getByRole('article');
    await expect(entries).toHaveCount(2);
    await expect(entries.first()).toContainText('handoff across devices');
    await expect(page.getByLabel('Search entries')).toHaveValue('handoff');
    await expect(page.getByLabel('Sort entries')).toHaveValue('largest');
    await expect(page.getByLabel('New stash')).toHaveValue('unfinished draft');

    await page.getByRole('button', { name: 'Preview handoff across devices' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await writer.getByRole('article').filter({ hasText: 'handoff across devices' })
      .getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(entries).toHaveCount(1);
    await writer.getByRole('button', { name: 'Clear all' }).click();
    await writer.getByRole('dialog').getByRole('button', { name: 'Clear all' }).click();
    await expect(page.getByText('No matching entries')).toBeVisible();
    await expect(page.getByLabel('New stash')).toHaveValue('unfinished draft');
  } finally {
    await writer.close();
  }
});

test('shows a remote upload and stops polling while live', async ({ page, request }) => {
  await page.clock.install();
  await page.goto('/');
  await expect(page.getByRole('button', { name: 'Server status' })).toHaveText('Live');
  await request.post('/api/entries/upload', {
    multipart: { file: { name: 'remote.txt', mimeType: 'text/plain', buffer: Buffer.from('notes') } }
  });
  await expect(page.getByText('remote.txt')).toBeVisible();

  const reads: string[] = [];
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (path === '/api/entries' || path === '/api/status') reads.push(path);
  });
  await page.clock.fastForward(31_000);
  await page.getByRole('button', { name: 'Server status' }).click();
  await expect(page.getByRole('dialog')).toContainText('Live');
  expect(reads).toEqual([]);
});

test('polls when the network blocks SSE and catches up when the stream returns', async ({ page, request }) => {
  const network = await page.context().newCDPSession(page);
  await network.send('Network.enable');
  await network.send('Network.setBlockedURLs', { urls: ['*/api/events'] });
  await page.clock.install();
  await page.goto('/');
  const status = page.getByRole('button', { name: 'Server status' });
  await expect(status).toHaveText('Polling');
  await request.post('/api/entries/text', { data: { body: 'while blocked' } });
  await page.clock.fastForward(31_000);
  await expect(page.getByText('while blocked')).toBeVisible();

  await request.post('/api/entries/text', { data: { body: 'missed change' } });
  await network.send('Network.setBlockedURLs', { urls: [] });
  await page.clock.fastForward(31_000);
  await expect(status).toHaveText('Live');
  await expect(page.getByText('missed change')).toBeVisible();
  await request.post('/api/entries/text', { data: { body: 'live again' } });
  await expect(page.getByText('live again')).toBeVisible();
});
