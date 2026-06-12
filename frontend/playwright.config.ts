import { defineConfig, devices } from '@playwright/test';
import path from 'node:path';

const port = 4187;
const root = path.resolve('..');
const dataDir = '/private/tmp/stash-e2e-data';
const go = 'GOROOT=/opt/homebrew/Cellar/go/1.25.6/libexec GOCACHE=/private/tmp/stash-go-cache /opt/homebrew/bin/go';

export default defineConfig({
  testDir: './tests/e2e',
  timeout: 30_000,
  workers: 1,
  expect: {
    timeout: 5_000
  },
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    trace: 'on-first-retry'
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] }
    },
    {
      name: 'mobile',
      use: { ...devices['Pixel 5'] }
    }
  ],
  webServer: {
    command: `pnpm build && cd ${root} && STASH_AUTH_REQUIRED=false STASH_ADDR=127.0.0.1:${port} STASH_DATA_DIR=${dataDir} STASH_PUBLIC_URL=http://127.0.0.1:${port} ${go} run ./backend/cmd/stash`,
    url: `http://127.0.0.1:${port}/healthz`,
    reuseExistingServer: false,
    timeout: 30_000
  }
});
