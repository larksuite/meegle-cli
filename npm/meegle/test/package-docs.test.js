// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

// Exercise the actual publish hook so private contributor instructions cannot
// enter the public npm package through either README or the changelog.
test('publish hook strips internal documentation and preserves public content', t => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'package-docs-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const destination = path.join(root, 'npm/meegle');
  fs.mkdirSync(destination, { recursive: true });
  for (const name of ['README.md', 'README.zh-CN.md']) {
    fs.writeFileSync(path.join(root, name), 'Public before\n<!-- internal-only-begin -->\nPrivate instructions\n<!-- internal-only-end -->\nPublic after\n');
  }
  for (const name of ['LICENSE', 'THIRD_PARTY_NOTICES.md']) fs.writeFileSync(path.join(root, name), name);
  const changelog = fs.readFileSync(path.join(__dirname, '../../../CHANGELOG.md'), 'utf8');
  fs.writeFileSync(path.join(root, 'CHANGELOG.md'), changelog);
  fs.mkdirSync(path.join(root, 'third_party_licenses'));
  fs.writeFileSync(path.join(root, 'third_party_licenses/dependency.txt'), 'MIT');
  const manifest = JSON.parse(fs.readFileSync(path.join(__dirname, '../package.json'), 'utf8'));
  execFileSync('sh', ['-c', manifest.scripts.prepublishOnly], { cwd: destination });
  for (const name of ['README.md', 'README.zh-CN.md']) {
    assert.equal(fs.readFileSync(path.join(destination, name), 'utf8'), 'Public before\nPublic after\n');
    assert.match(fs.readFileSync(path.join(root, name), 'utf8'), /Private instructions/);
  }
  const publishedChangelog = fs.readFileSync(path.join(destination, 'CHANGELOG.md'), 'utf8');
  assert.equal(publishedChangelog, changelog);
  assert.doesNotMatch(publishedChangelog, /codem|sidecar|builtin-meegle-cli|builtin credential/i);
  assert.equal(fs.readFileSync(path.join(destination, 'third_party_licenses/dependency.txt'), 'utf8'), 'MIT');
});
