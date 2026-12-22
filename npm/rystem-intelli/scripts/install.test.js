'use strict';
const test = require('node:test');
const assert = require('node:assert');
const { plan } = require('./install.js');

test('maps every supported platform to its release asset', () => {
  assert.deepStrictEqual(plan('0.0.15', 'linux', 'x64'), { asset: 'intelli-0.0.15-linux-amd64.tar.gz', executable: 'intelli', gzip: true });
  assert.strictEqual(plan('0.0.15', 'linux', 'arm64').asset, 'intelli-0.0.15-linux-arm64.tar.gz');
  assert.deepStrictEqual(plan('0.0.15', 'darwin', 'arm64'), { asset: 'intelli-0.0.15-darwin-arm64.tar.gz', executable: 'intelli', gzip: true });
  assert.strictEqual(plan('0.0.15', 'darwin', 'x64').asset, 'intelli-0.0.15-darwin-amd64.tar.gz');
  assert.deepStrictEqual(plan('0.0.15', 'win32', 'x64'), { asset: 'intelli-0.0.15-windows-native-amd64.zip', executable: 'intelli.exe', gzip: false });
  assert.strictEqual(plan('0.0.15', 'win32', 'arm64').asset, 'intelli-0.0.15-windows-native-arm64.zip');
});

test('rejects unsupported platforms and architectures', () => {
  assert.throws(() => plan('0.0.15', 'freebsd', 'x64'), /unsupported platform/);
  assert.throws(() => plan('0.0.15', 'linux', 'ia32'), /unsupported architecture/);
});
