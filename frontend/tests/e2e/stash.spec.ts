import { expect, test } from '@playwright/test';

test.beforeEach(async ({ page }) => {
  await page.request.post('/api/entries/clear');
  await page.goto('/');
  await expect(page.getByLabel('New stash')).toBeVisible();
});

test('creates text and copies it from the recent list', async ({ context, page }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.getByLabel('New stash').fill('hello from e2e');
  await page.getByRole('button', { name: 'Save' }).click();

  await expect(page.getByText('hello from e2e').first()).toBeVisible();
  await page.getByRole('button', { name: 'Copy' }).first().click();
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe('hello from e2e');
});

test('creates a URL entry and opens a share QR modal', async ({ page }) => {
  await page.getByLabel('New stash').fill('https://example.com/stash');
  await page.getByRole('button', { name: 'Save' }).click();

  await expect(page.getByText('https://example.com/stash').first()).toBeVisible();
  await page.getByRole('button', { name: 'QR' }).first().click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await expect(page.getByRole('textbox').last()).toHaveValue(/\/s\//);
});

test('uploads and downloads a small file', async ({ page }) => {
  await page.locator('input[type="file"]').setInputFiles({
    name: 'note.txt',
    mimeType: 'text/plain',
    buffer: Buffer.from('file body')
  });

  await expect(page.getByText('note.txt', { exact: true }).first()).toBeVisible();
  const download = page.waitForEvent('download');
  await page.getByRole('link', { name: 'Download' }).first().click();
  const downloaded = await download;
  expect(downloaded.suggestedFilename()).toBe('note.txt');
});

test('deletes an entry', async ({ page }) => {
  await page.getByLabel('New stash').fill('delete me');
  await page.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByText('delete me').first()).toBeVisible();

  await page.locator('article').filter({ hasText: 'delete me' }).getByRole('button', { name: 'Delete', exact: true }).click();
  await expect(page.locator('article').filter({ hasText: 'delete me' })).toHaveCount(0);
});

test('keeps dialogs centered on every opening frame and restores focus on Escape', async ({ page }) => {
  await page.getByLabel('New stash').fill('A steady preview');
  await page.getByLabel('New stash').press('Control+Enter');
  const preview = page.getByRole('button', { name: 'Preview A steady preview' });
  await expect(preview).toBeVisible();

  for (const trigger of [preview, page.getByRole('button', { name: 'Share QR' })]) {
    await trigger.focus();
    const offset = await trigger.evaluate(async button => {
      (button as HTMLButtonElement).click();
      const frame = () => new Promise<void>(resolve => requestAnimationFrame(() => resolve()));
      await frame();
      const dialog = document.querySelector('dialog')!;
      let max = 0;
      const start = performance.now();
      do {
        const rect = dialog.getBoundingClientRect();
        max = Math.max(max, Math.abs(rect.x + rect.width / 2 - innerWidth / 2),
          Math.abs(rect.y + rect.height / 2 - innerHeight / 2));
        await frame();
      } while (performance.now() - start < 250);
      return max;
    });
    expect(offset).toBeLessThan(1);
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(trigger).toBeFocused();
  }
});

test('clears drafts locally and confirms clearing all entries', async ({ page }) => {
  const draft = page.getByLabel('New stash');
  await draft.fill('saved note');
  await draft.press('Meta+Enter');
  await expect(page.getByText('saved note')).toBeVisible();
  await draft.fill('unsaved note');
  await page.getByRole('button', { name: 'Clear draft' }).click();
  await expect(draft).toHaveValue('');
  await page.reload();
  await expect(page.getByText('saved note')).toBeVisible();
  await page.getByRole('button', { name: 'Clear all' }).click();
  await page.getByRole('button', { name: 'Cancel' }).click();
  await expect(page.getByText('saved note')).toBeVisible();
  await page.getByRole('button', { name: 'Clear all' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Clear all' }).click();
  await expect(page.getByText('Your stash is empty')).toBeVisible();
});

test('preserves the draft through a network failure and retries', async ({ page, context }) => {
  const draft = page.getByLabel('New stash');
  await draft.fill('Keep this text');
  await context.setOffline(true);
  await page.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByText('Could not save. Try again.')).toBeVisible();
  await expect(draft).toHaveValue('Keep this text');
  await context.setOffline(false);
  await page.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByText('Keep this text')).toBeVisible();
  await expect(draft).toHaveValue('');
});

test('filters and sorts entries and uses the selected expiry', async ({ page }) => {
  const draft = page.getByLabel('New stash');
  await page.getByLabel('Expires in').selectOption({ label: '10 minutes' });
  await draft.fill('short');
  await draft.press('Control+Enter');
  await expect(page.getByText('short', { exact: true })).toBeVisible();
  await page.getByLabel('Expires in').selectOption({ label: '7 days' });
  await draft.fill('https://example.com/docs');
  await draft.press('Control+Enter');
  const entries = page.getByRole('article');
  await expect(entries.first()).toContainText('example.com');
  await page.getByLabel('Sort entries').selectOption({ label: 'Expiring soon' });
  await expect(entries.first()).toContainText('short');
  await page.getByRole('button', { name: 'Links', exact: true }).click();
  await expect(entries).toHaveCount(1);
  await page.getByLabel('Search entries').fill('absent');
  await expect(page.getByText('No matching entries')).toBeVisible();
  await page.getByRole('button', { name: 'Clear filters' }).click();
  await expect(entries).toHaveCount(2);
});

test('opens the shared content directly and warns before replacing the link', async ({ page }) => {
  await page.getByLabel('New stash').fill('Read me on another device');
  await page.getByLabel('New stash').press('Control+Enter');
  const share = page.getByRole('button', { name: 'Share QR' });
  await share.click();
  await expect(page.getByRole('img', { name: 'QR code' })).toBeVisible();
  const link = await page.getByLabel('Share link').inputValue();
  const response = await page.request.get(link);
  expect(await response.text()).toBe('Read me on another device');
  await page.keyboard.press('Escape');
  await share.click();
  await page.getByRole('button', { name: 'Replace link' }).click();
  await expect(page.getByLabel('Share link')).toHaveValue(/\/content$/);
  expect((await page.request.get(link)).status()).toBe(404);
});

test('shows the server limits and keeps the theme after reload', async ({ page }) => {
  await page.getByRole('button', { name: 'Server status' }).click();
  await expect(page.getByRole('dialog')).toContainText('Upload limit');
  await page.getByRole('button', { name: 'Close', exact: true }).click();
  await page.getByRole('button', { name: 'Toggle theme' }).click();
  await page.reload();
  await expect(page.getByRole('button', { name: 'Toggle theme' })).toBeVisible();
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).colorScheme)).toBe('dark');
});

test('accepts page pastes without taking over search', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.evaluate(() => navigator.clipboard.writeText('from the clipboard'));
  await page.keyboard.press('ControlOrMeta+v');
  const draft = page.getByLabel('New stash');
  await expect(draft).toHaveValue('from the clipboard');
  await page.getByLabel('Search entries').press('ControlOrMeta+v');
  await expect(page.getByLabel('Search entries')).toHaveValue('from the clipboard');
  await expect(draft).toHaveValue('from the clipboard');
});

test('uploads, previews, and downloads an image', async ({ page }) => {
  const buffer = await page.getByRole('heading', { name: 'Stash', exact: true }).screenshot();
  await page.getByLabel('Choose files').setInputFiles({ name: 'stash.png', mimeType: 'image/png', buffer });
  await page.getByRole('button', { name: 'Preview stash.png' }).click();
  const dialog = page.getByRole('dialog');
  await expect.poll(() => dialog.getByRole('img', { name: 'stash.png' }).evaluate(img => (img as HTMLImageElement).naturalWidth)).toBeGreaterThan(0);
  const download = page.waitForEvent('download');
  await dialog.getByRole('link', { name: 'Download' }).click();
  expect((await download).suggestedFilename()).toBe('stash.png');
});

test('copies over plain HTTP, where navigator.clipboard is missing', async ({ context, page }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.getByLabel('New stash').fill('insecure copy');
  await page.getByRole('button', { name: 'Save' }).click();
  await page.evaluate(() => {
    const real = navigator.clipboard;
    Object.assign(window, { realClipboard: real });
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true });
  });
  const read = () => page.evaluate(() => (window as unknown as { realClipboard: Clipboard }).realClipboard.readText());
  await page.getByRole('button', { name: 'Copy', exact: true }).click();
  await expect.poll(read).toBe('insecure copy');

  // Inside a modal dialog the fallback has to work too.
  await page.evaluate(() => (window as unknown as { realClipboard: Clipboard }).realClipboard.writeText('reset'));
  await page.getByRole('button', { name: 'Preview insecure copy' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Copy', exact: true }).click();
  await expect.poll(read).toBe('insecure copy');
});
