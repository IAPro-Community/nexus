#!/usr/bin/env node
// Windows checkout compatibility guard.
//
// Runs on any OS (Linux CI included) and fails when the repository contains
// something that silently breaks a Windows clone or Windows PowerShell 5.1:
//
//   1. Tracked paths that differ only by letter case. NTFS is case-insensitive,
//      so both names map to one file and the working tree is permanently dirty.
//   2. Tracked paths with characters or names Windows cannot create.
//   3. PowerShell scripts that contain non-ASCII bytes without a UTF-8 BOM.
//      Windows PowerShell 5.1 decodes BOM-less files as the ANSI code page;
//      UTF-8 punctuation such as an em dash then contains byte 0x94, which
//      PowerShell treats as a closing double quote and the script fails to parse.
import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import process from 'node:process';

const root = process.cwd();
const ls = spawnSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
if (ls.status !== 0) {
  console.error('check-windows-compat: git ls-files failed');
  console.error(ls.stderr);
  process.exit(2);
}
const files = ls.stdout.split('\0').filter(Boolean);
const errors = [];

// 1. Case-insensitive collisions.
const seen = new Map();
for (const file of files) {
  const key = file.toLowerCase();
  if (seen.has(key) && seen.get(key) !== file) {
    errors.push(`case collision (breaks Windows/macOS checkouts): ${seen.get(key)} <-> ${file}`);
  } else {
    seen.set(key, file);
  }
}

// 2. Names Windows cannot represent.
const invalidChars = /[<>:"|?*\u0000-\u001f]/;
const reservedName = /^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\..*)?$/i;
for (const file of files) {
  for (const segment of file.split('/')) {
    if (invalidChars.test(segment)) errors.push(`invalid Windows path character: ${file}`);
    else if (reservedName.test(segment)) errors.push(`reserved Windows device name: ${file}`);
    else if (/[ .]$/.test(segment)) errors.push(`path segment ends with space or dot: ${file}`);
  }
}

// 3. PowerShell scripts must parse under Windows PowerShell 5.1.
for (const file of files) {
  if (path.extname(file).toLowerCase() !== '.ps1') continue;
  const bytes = readFileSync(path.join(root, file));
  const hasBom = bytes.length >= 3 && bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf;
  if (hasBom) continue;
  const offset = bytes.findIndex((b) => b > 0x7f);
  if (offset !== -1) {
    const line = bytes.subarray(0, offset).toString('latin1').split('\n').length;
    errors.push(`${file}:${line}: non-ASCII byte in BOM-less PowerShell script (Windows PowerShell 5.1 misparses it); use ASCII or save as UTF-8 with BOM`);
  }
}

if (errors.length > 0) {
  for (const error of errors) console.error(`ERROR ${error}`);
  console.error(`check-windows-compat: ${errors.length} problem(s)`);
  process.exit(1);
}
console.log(`check-windows-compat: OK (${files.length} tracked files)`);
