#!/usr/bin/env node
'use strict';

const path = require('node:path');
const { spawnSync } = require('node:child_process');

const executable = path.join(__dirname, '..', 'vendor', process.platform === 'win32' ? 'intelli.exe' : 'intelli');
const result = spawnSync(executable, process.argv.slice(2), { stdio: 'inherit' });

if (result.error) {
  console.error(`Unable to start Intelli: ${result.error.message}`);
  console.error('Try reinstalling with npm install -g rystem-intelli.');
  process.exit(1);
}
process.exit(result.status === null ? 1 : result.status);
