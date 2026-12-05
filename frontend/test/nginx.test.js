import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const config = await readFile(new URL('../nginx.conf', import.meta.url), 'utf8');

test('nginx proxies MCP to the backend without buffering', () => {
  const location = config.match(/location = \/mcp \{(?<body>[\s\S]*?)\n    \}/);
  assert.ok(location, 'exact /mcp location is required');
  assert.match(location.groups.body, /proxy_pass http:\/\/digital-diary-backend:8080;/);
  assert.match(location.groups.body, /client_max_body_size 12m;/);
  assert.match(location.groups.body, /proxy_buffering off;/);
  assert.match(location.groups.body, /proxy_set_header X-Forwarded-Proto \$scheme;/);
});
