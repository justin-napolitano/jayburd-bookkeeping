import assert from 'node:assert/strict';
import {readFileSync, readdirSync} from 'node:fs';
import {pathToFileURL} from 'node:url';
import {buildTarget, productionImageReceipt} from './production-image-build.mjs';

// The release job runs inside the original, still active, successful matrix run.
export function verifySource(r, commit, run) {
  assert.match(commit, /^[a-f0-9]{40}$/);
  assert.match(run, /^[1-9][0-9]*$/);
  assert.equal(String(r.id), run);
  assert.equal(r.head_sha, commit);
  assert.equal(r.run_attempt, 1);
  assert.equal(r.event, 'workflow_dispatch');
  assert.equal(r.head_branch, 'main');
  assert.equal(r.status, 'in_progress');
  assert.equal(r.path, '.github/workflows/build-production-images.yml');
  for (const actor of [r.actor, r.triggering_actor]) {
    assert.equal(actor.id, 55423093);
    assert.equal(actor.login, 'justin-napolitano');
  }
  for (const repo of [r.repository, r.head_repository]) {
    assert.equal(repo.id, 1414515318);
    assert.equal(repo.full_name, 'justin-napolitano/jayburd-bookkeeping');
  }
}

// Accept only all four receipts from this exact run. Treat artifacts as data.
export function verifyImages(commit, run, targetHash, read) {
  const images = {};
  for (const component of ['api', 'web', 'migrate', 'worker']) {
    const json = name => read(`image-${component}-${commit}-${run}-1/${name}.json`);
    const binding = json('production-binding');
    const scan = json('vulnerabilities');
    assert.ok(scan.Results.length > 0);
    const proof = productionImageReceipt({
      project: 'jayburd-bookkeeping-dev', component, commit, run, attempt:'1',
      imageID: binding.testedImageID, targetHash
    }, json('build'), json('repo-digests'), scan);
    assert.deepEqual(binding, proof.binding);
    assert.deepEqual(json('candidate'), proof.candidate);
    assert.equal(json('sbom.cdx').bomFormat, 'CycloneDX');
    images[component] = proof.candidate.image;
  }
  return images;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const {RUNNER_TEMP:root, GITHUB_SHA:sha, GITHUB_RUN_ID:run, TARGET_SHA256:hash} = process.env;
  const json = file => JSON.parse(readFileSync(root + '/' + file, 'utf8'));
  verifySource(json('run.json'), sha, run);
  const target = buildTarget(readFileSync('deploy/production-build-target.json'), hash);
  assert.equal(target.project, 'jayburd-bookkeeping-dev');
  const versions = readdirSync('db/migrations').filter(n => n.endsWith('.up.sql')).sort();
  assert.equal(versions.at(-1), '000057_category_history.up.sql');
  console.log(JSON.stringify(verifyImages(sha, run, hash, path => json('proof/' + path))));
}
