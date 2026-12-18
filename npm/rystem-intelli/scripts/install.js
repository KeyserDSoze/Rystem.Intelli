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

async function main() {
  if (process.platform !== 'linux') fail('only Linux is supported.');
  const architectures = { x64: 'amd64', arm64: 'arm64' };
  const architecture = architectures[process.arch];
  if (!architecture) fail(`unsupported architecture: ${process.arch}`);
  if (!/^0\.0\.(0|[1-9][0-9]{0,8})$/.test(packageInfo.version)) {
    fail(`invalid package version: ${packageInfo.version}`);
  }

  const version = packageInfo.version;
  const tag = `v${version}`;
  const asset = `intelli-${version}-linux-${architecture}.tar.gz`;
  const base = `https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/${tag}`;
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'rystem-intelli-'));
  const archive = path.join(work, asset);
  const manifest = path.join(work, 'SHA256SUMS');
  const unpacked = path.join(work, 'unpacked');
  const vendor = path.join(__dirname, '..', 'vendor');
  const stagedBinary = path.join(unpacked, 'intelli');
  const finalBinary = path.join(vendor, 'intelli');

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
    const extracted = spawnSync('tar', [
      '--extract', '--gzip', '--file', archive, '--directory', unpacked,
      '--no-same-owner', '--no-same-permissions', 'intelli'
    ], { encoding: 'utf8' });
    if (extracted.error) throw extracted.error;
    if (extracted.status !== 0) throw new Error(extracted.stderr || 'could not extract Intelli');
    if (!fs.statSync(stagedBinary).isFile()) throw new Error('release archive did not contain intelli');

    const versionCheck = spawnSync(stagedBinary, ['--version'], { encoding: 'utf8' });
    if (versionCheck.error || versionCheck.status !== 0 || versionCheck.stdout.trim() !== version) {
      throw new Error('downloaded executable version does not match the npm package');
    }

    fs.mkdirSync(vendor, { recursive: true });
    fs.chmodSync(stagedBinary, 0o755);
    fs.renameSync(stagedBinary, finalBinary);
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
}

main().catch((error) => fail(error.message));
