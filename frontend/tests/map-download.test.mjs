import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import test from 'node:test';
import vm from 'node:vm';

const ts = createRequire(import.meta.url)('typescript');
const code = ts.transpileModule(readFileSync(new URL('../src/services/api.ts', import.meta.url), 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
}).outputText;

function downloadClient(response) {
  const requests = [];
  const downloads = [];
  const revoked = [];
  const timers = [];
  let loggedOut = false;
  const store = { password: 'test-credential', logout: () => { loggedOut = true; } };
  const context = {
    exports: {}, FormData, File, DOMException,
    require: () => ({ useAuthStore: () => store }),
    fetch: async (...args) => { requests.push(args); return response; },
    URL: {
      createObjectURL(blob) { downloads.push({ blob }); return 'blob:map-download'; },
      revokeObjectURL(url) { revoked.push(url); },
    },
    document: {
      body: { appendChild() {} },
      createElement: () => ({ click() { downloads[0].name = this.download; }, remove() {} }),
    },
    setTimeout(callback) { timers.push(callback); },
  };
  vm.runInNewContext(code, context);
  return { api: context.exports.api, requests, downloads, revoked, timers, loggedOut: () => loggedOut };
}

test('VPK download sends Bearer credentials and preserves the filename and file bytes', async () => {
  const client = downloadClient(new Response(new Uint8Array([86, 80, 75, 0, 255])));
  const controller = new AbortController();
  await client.api.downloadMap('测试 地图.vpk', controller.signal);
  const [path, options] = client.requests[0];
  assert.equal(path, '/maps/download');
  assert.equal(options.method, 'POST');
  assert.equal(options.headers.Authorization, 'Bearer test-credential');
  assert.equal(options.body.get('map'), '测试 地图.vpk');
  assert.equal(options.signal, controller.signal);
  assert.equal(client.downloads[0].name, '测试 地图.vpk');
  assert.deepEqual([...new Uint8Array(await client.downloads[0].blob.arrayBuffer())], [86, 80, 75, 0, 255]);
  for (const callback of client.timers) callback();
  assert.deepEqual(client.revoked, ['blob:map-download']);
});

test('failed map downloads show the server error and never save it as a VPK', async () => {
  const client = downloadClient(new Response('地图文件不存在', { status: 404 }));
  await assert.rejects(client.api.downloadMap('missing.vpk'), /地图文件不存在/);
  assert.equal(client.downloads.length, 0);
});

test('expired authentication logs out before attempting to save a map', async () => {
  const client = downloadClient(new Response('unauthorized', { status: 401 }));
  await assert.rejects(client.api.downloadMap('map.vpk'), /认证失效/);
  assert.equal(client.loggedOut(), true);
  assert.equal(client.downloads.length, 0);
});

test('a cancelled download never triggers a file save', async () => {
  const client = downloadClient(new Response('map'));
  const controller = new AbortController();
  controller.abort();
  await assert.rejects(client.api.downloadMap('map.vpk', controller.signal), { name: 'AbortError' });
  assert.equal(client.downloads.length, 0);
});
