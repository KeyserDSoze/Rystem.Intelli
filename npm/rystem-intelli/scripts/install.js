#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { pipeline } = require('node:stream/promises');
const { Readable } = require('node:stream');
const { spawnSync } = require('node:child_process');
const packageInfo = require('../package.json');

function fail(message) {
  console.error(`rystem-intelli install: ${message}`);
  process.exit(1);
}

async function download(url, destination) {
  const response = await fetch(url, { redirect: 'follow' });
  if (!response.ok || !response.body) {
    throw new Error(`download failed (${response.status}): ${url}`);
  }
  await pipeline(Readable.fromWeb(response.body), fs.createWriteStream(destination, { mode: 0o600 }));
}

// Maps Node's platform/arch to the release asset, the archive tool arguments and the executable name.
function plan(version, platform, arch) {
  const architectures = { x64: 'amd64', arm64: 'arm64' };
  const architecture = architectures[arch];
  if (!architecture) throw new Error(`unsupported architecture: ${arch}`);
  if (platform === 'linux') return { asset: `intelli-${version}-linux-${architecture}.tar.gz`, executable: 'intelli', gzip: true };
  if (platform === 'darwin') return { asset: `intelli-${version}-darwin-${architecture}.tar.gz`, executable: 'intelli', gzip: true };
  if (platform === 'win32') return { asset: `intelli-${version}-windows-native-${architecture}.zip`, executable: 'intelli.exe', gzip: false };
  throw new Error(`unsupported platform: ${platform}`);
}

async function main() {
  let target;
  try { target = plan(packageInfo.version, process.platform, process.arch); } catch (error) { fail(error.message); }
  if (!/^0\.0\.(0|[1-9][0-9]{0,8})$/.test(packageInfo.version)) {
    fail(`invalid package version: ${packageInfo.version}`);
  }

  const version = packageInfo.version;
  const tag = `v${version}`;
  const asset = target.asset;
  const base = `https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/${tag}`;
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'rystem-intelli-'));
  const archive = path.join(work, asset);
  const manifest = path.join(work, 'SHA256SUMS');
  const unpacked = path.join(work, 'unpacked');
  const vendor = path.join(__dirname, '..', 'vendor');
  const stagedBinary = path.join(unpacked, target.executable);
  const finalBinary = path.join(vendor, target.executable);

  try {
    await download(`${base}/SHA256SUMS`, manifest);
    const lines = fs.readFileSync(manifest, 'utf8').split(/\r?\n/);
    const matching = lines.filter((line) => line.trim().endsWith(`  ${asset}`));
    if (matching.length !== 1) throw new Error(`no unique checksum for ${asset}`);
    const match = matching[0].trim().match(/^([a-fA-F0-9]{64})  (\S+)$/);
    if (!match || match[2] !== asset) throw new Error('invalid checksum manifest entry');

    await download(`${base}/${asset}`, archive);
    const digest = crypto.createHash('sha256').update(fs.readFileSync(archive)).digest('hex');
    if (digest.toLowerCase() !== match[1].toLowerCase()) throw new Error('archive SHA-256 mismatch');

    fs.mkdirSync(unpacked, { recursive: true });
    // GNU tar (Linux) and bsdtar (macOS, Windows 10+) both read the archive; bsdtar detects zip itself.
    const tarArgs = ['--extract', ...(target.gzip ? ['--gzip'] : []), '--file', archive, '--directory', unpacked, '--no-same-owner', '--no-same-permissions', target.executable];
    // On Windows use the system bsdtar: a GNU tar earlier in PATH (Git for Windows) reads "C:\..." as host:path.
    const tarProgram = process.platform === 'win32' ? path.join(process.env.SystemRoot || 'C:\\Windows', 'System32', 'tar.exe') : 'tar';
    const extracted = spawnSync(tarProgram, tarArgs, { encoding: 'utf8' });
    if (extracted.error) throw extracted.error;
    if (extracted.status !== 0) throw new Error(extracted.stderr || 'could not extract Intelli');
    if (!fs.statSync(stagedBinary).isFile()) throw new Error('release archive did not contain ' + target.executable);

    const versionCheck = spawnSync(stagedBinary, ['--version'], { encoding: 'utf8' });
    if (versionCheck.error || versionCheck.status !== 0 || versionCheck.stdout.trim() !== version) {
      throw new Error('downloaded executable version does not match the npm package');
    }

    fs.mkdirSync(vendor, { recursive: true });
    if (process.platform !== 'win32') fs.chmodSync(stagedBinary, 0o755);
    fs.renameSync(stagedBinary, finalBinary);
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
}

module.exports = { plan };
if (require.main === module) main().catch((error) => fail(error.message));
