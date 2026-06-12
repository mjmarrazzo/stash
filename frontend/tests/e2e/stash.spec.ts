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
