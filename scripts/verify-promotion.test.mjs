import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,writeFileSync,readFileSync,mkdirSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,resolve} from 'node:path';
import {spawnSync} from 'node:child_process';
import {createHash} from 'node:crypto';
import {verifySource, verifyImages} from './verify-promotion.mjs';
import {productionImageReceipt} from './production-image-build.mjs';

const sha='a'.repeat(40), run='123', hash='b'.repeat(64);
const actor={login:'justin-napolitano',id:55423093};
const repo={full_name:'justin-napolitano/jayburd-bookkeeping',id:1414515318};
const source={actor,triggering_actor:actor,repository:repo,head_repository:repo,
  head_sha:sha,id:123,run_attempt:1,event:'workflow_dispatch',head_branch:'main',
  status:'in_progress',path:'.github/workflows/build-production-images.yml'};
test('only original owner dispatch for exact main and run qualifies',()=>{
  verifySource(source,sha,run);
  for(const key of Object.keys(source)) assert.throws(()=>verifySource({...source,[key]:null},sha,run));
  assert.throws(()=>verifySource({...source,run_attempt:2},sha,run));
  assert.throws(()=>verifySource(source,'d'.repeat(40),run));
});

// Synthetic receipts with independent per-component registry locations.
const images={}, files={};
for(const component of ['api','web','worker','migrate']) {
  const imageID='sha256:'+'a'.repeat(64);
  images[component]='us-central1-docker.pkg.dev/jayburd-bookkeeping-dev/jayburd-prod/'+component+'@sha256:'+'e'.repeat(64);
  const build={'containerimage.config.digest':imageID,'buildx.build.provenance':{builder:'synthetic'}};
  const scan={SchemaVersion:2,Results:[{Vulnerabilities:[]}]};
  const proof=productionImageReceipt({component,project:'jayburd-bookkeeping-dev',commit:sha,run,attempt:'1',imageID,targetHash:hash},build,[images[component]],scan);
  for(const [name,data] of Object.entries({build,'repo-digests':[images[component]],'production-binding':proof.binding,
    candidate:proof.candidate,vulnerabilities:scan,'sbom.cdx':{bomFormat:'CycloneDX'}}))
    files['image-'+component+'-'+sha+'-123-1/'+name+'.json']=data;
}
test('every receipt, scan, inventory and commit must agree',()=>{
  assert.deepEqual(verifyImages(sha,run,hash,k=>files[k]),images);
  for(const path of Object.keys(files)) assert.throws(()=>verifyImages(sha,run,hash,k=>k===path?null:files[k]));
  assert.throws(()=>verifyImages(sha,run,'d'.repeat(64),k=>files[k]));
  assert.throws(()=>verifyImages(sha,run,hash,k=>k.endsWith('/vulnerabilities.json')?
    {SchemaVersion:2,Results:[{Vulnerabilities:[{Severity:'HIGH'}]}]}:files[k]));
});

// No ambient credentials, cloud calls or real service data in rollout tests.
for(const scenario of ['success','migration','digest','smoke','stale','stage','partial','wrong-event']) test('synthetic rollout '+scenario,t=>{
  const dir=mkdtempSync(join(tmpdir(),'promotion-'));
  t.after(()=>rmSync(dir,{recursive:true,force:true}));
  mkdirSync(join(dir,'deploy'));
  mkdirSync(join(dir,'scripts'));
  const bytes=JSON.stringify({schemaVersion:1,project:'jayburd-bookkeeping-dev',projectNumber:'9088794002',
    expiresAt:new Date(Date.now()+3600000).toISOString().replace(/\.\d+Z$/,'Z'),
    mandate:'https://github.com/justin-napolitano/jayburd-bookkeeping/issues/337#issuecomment-123'})+'\n';
  writeFileSync(join(dir,'deploy/production-build-target.json'),bytes);
  writeFileSync(join(dir,'scripts/production-image-build.mjs'),readFileSync('scripts/production-image-build.mjs'));
  writeFileSync(join(dir,'images.json'),JSON.stringify(images));
  const stub=(name,code)=>writeFileSync(join(dir,name),'#!/bin/bash\nset -eu\n'+code,{mode:0o700});
  stub('gh','if [[ "$CASE" == stale ]];then echo different; else echo "$GITHUB_SHA";fi');
  stub('curl','if [[ "$CASE" == smoke ]];then echo 503; else echo 200;fi');
  stub('gcloud',`
echo "$*" >> calls
case "$1 $2 $3" in
 "artifacts docker images") if [[ "$CASE" == digest ]]; then echo bad; else echo "\${5##*@}"; fi ;;
 "run jobs execute") if [[ "$CASE" == migration ]];then exit 1; fi ;;
 "run jobs update") ;;
 "run services update") [[ "$*" == *--no-traffic* ]] || exit 1
   if [[ "$CASE" == stage ]]; then exit 1; fi
   echo "$4-r123" > "$4.ready"; echo "\${5#--image=}" > "$4.image" ;;
 "run services update-traffic") rev="\${5#--to-revisions=}"; if [[ "$CASE" == partial && "$rev" == jayburd-prod-web-r123=100 ]]; then exit 1; fi; echo "\${rev%=100}" > "$4.traffic" ;;
 "run revisions describe")
   digest=$(cat "\${4%-r123}.image")
   echo '{"status":{"imageDigest":"'"$digest"'","conditions":[{"type":"Ready","status":"True"}]}}' ;;
 "run services describe")
   ready=$(cat "$4.ready" 2>/dev/null || echo "$4-old")
   traffic=$(cat "$4.traffic" 2>/dev/null || echo "$4-old")
   case "$5" in
    *value*image*) cat "$4.image";;
    *value*) echo "$ready";;
    *) echo '{"status":{"latestReadyRevisionName":"'"$traffic"'","latestCreatedRevisionName":"'"$ready"'","conditions":[{"type":"Ready","status":"True"}],"traffic":[{"percent":100,"revisionName":"'"$traffic"'"}]}}';;
   esac ;;
 *) exit 2;;
esac`);
  const out=spawnSync('bash',[resolve('scripts/promote-production.sh')],{cwd:dir,encoding:'utf8',env:{
    PATH:dir+':'+process.env.PATH,RUNNER_TEMP:dir,TARGET_SHA256:createHash('sha256').update(bytes).digest('hex'),
    GITHUB_ACTIONS:'true',GITHUB_REF:'refs/heads/main',GITHUB_EVENT_NAME:scenario==='wrong-event'?'push':'workflow_dispatch',
    CLOUDSDK_CORE_PROJECT:'jayburd-bookkeeping-dev',GITHUB_SHA:sha,GITHUB_RUN_ID:run,CASE:scenario}});
  assert.equal(out.status===0,scenario==='success',out.stderr);
  if(scenario==='stale'||scenario==='wrong-event')return;
  const calls=readFileSync(join(dir,'calls'),'utf8');
  if(['migration','digest','stage'].includes(scenario))assert.doesNotMatch(calls,/update-traffic/);
  else {
    assert.ok(calls.indexOf('action=up')<calls.indexOf('services update '));
    for(const c of ['api','web'])assert.equal(readFileSync(join(dir,'jayburd-prod-'+c+'.traffic'),'utf8').trim(),
      'jayburd-prod-'+c+(scenario==='success'?'-r123':'-old'));
  }
});
