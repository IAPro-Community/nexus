// GitHub Packages may require authentication even for a public repository.
// Check the exact published files, including the package metadata, in both
// distribution channels. Do not run package lifecycle scripts or load its JS.
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const version = '0.2.0';
const destination = resolve('node_modules/@iapro/sdk-react');
const verified = '468b7e8b5569d876a570734b81f7db87e2ad2f1bedd714fc08b96d05ad011602';

function files(directory) {
  const metadata = readFileSync(join(directory, 'package.json'));
  const pkg = JSON.parse(metadata);
  if (pkg.name !== '@iapro-community/sdk-react' || pkg.version !== version || !Array.isArray(pkg.files)) {
    throw new Error('Unexpected SDK React version');
  }
  const result = new Map([['package.json', metadata]]);
  for (const name of pkg.files) {
    if (!/^[\w-]+(?:\.[\w-]+)*$/.test(name)) throw new Error('Invalid SDK React file');
    result.set(name, readFileSync(join(directory, name)));
  }
  const digest = createHash('sha256');
  for (const [name, content] of result) {
    digest.update(name).update('\0').update(createHash('sha256').update(content).digest());
  }
  if (digest.digest('hex') !== verified) throw new Error('SDK React file integrity mismatch');
  return result;
}

if (existsSync(destination)) {
  files(destination);
} else {
  const module = 'github.com/IAPro-Community/IAPro-SDK';
  const { Dir, Sum } = JSON.parse(execFileSync('go', ['mod', 'download', '-json', `${module}@v${version}`], {
    encoding: 'utf8', cwd: tmpdir(), env: { ...process.env, GOWORK: 'off' },
  }));
  if (Sum !== 'h1:5e8KQV6800n/aMrQc70Ry5jynRRXbOOkdO+bdYT/b+U=') throw new Error('Unexpected Go module checksum');
  const published = files(join(Dir, 'ui', 'react'));
  mkdirSync(resolve('node_modules/@iapro'), { recursive: true });
  const staging = mkdtempSync(`${destination}-`);
  try {
    for (const [name, content] of published) writeFileSync(join(staging, name), content, { flag: 'wx' });
    renameSync(staging, destination);
    console.log('SDK React 0.2.0 installed from the verified Go module');
  } finally {
    rmSync(staging, { recursive: true, force: true });
  }
}
