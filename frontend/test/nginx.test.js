import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const config = await readFile(new URL('../nginx.conf', import.meta.url), 'utf8');

test('nginx proxies API and MCP to the backend service without buffering MCP', () => {
  for (const path of ['/api/', '= /mcp']) {
    const location = config.match(new RegExp(`location ${path.replace('/', '\\/')} \\{(?<body>[\\s\\S]*?)\\n    \\}`));
    assert.ok(location, `${path} location is required`);
    assert.match(location.groups.body, /proxy_pass http:\/\/digital-diary-backend:80;/);
    assert.match(location.groups.body, /client_max_body_size 12m;/);
    assert.match(location.groups.body, /proxy_set_header X-Forwarded-Proto \$scheme;/);
  }
  const mcp = config.match(/location = \/mcp \{(?<body>[\s\S]*?)\n    \}/);
  assert.match(mcp.groups.body, /proxy_buffering off;/);
});
