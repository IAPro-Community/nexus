#!/usr/bin/env node
/**
 * NEX joint release gate. Ordinary check only validates the honesty of status.
 * --require-ready fails until ALL 11 deliverables and explicit owner approval
 * have verifiable evidence. Does not deploy or change Nexus/HUD itself.
 */
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { readFileSync, existsSync } from 'node:fs';
import { dirname, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
const root=resolve(dirname(fileURLToPath(import.meta.url)), '..');
const manifestPath=resolve(root,'docs/design/nex/RELEASE_READINESS.json');
const m=JSON.parse(readFileSync(manifestPath,'utf8'));
const fail=[];
const check=(ok,msg)=>{if(!ok)fail.push(msg)};
// A commit claim must exist in this checkout: a fabricated SHA is not approval.
const commitExists=(sha)=>{try{execFileSync('git',['cat-file','-e',sha+'^{commit}'],{cwd:root,stdio:'ignore'});return true;}catch{return false;}};
// Hash the uncompressed, unprefixed tar stream defined by `git archive`.
const sourceArchiveSha256=(sha)=>createHash('sha256').update(execFileSync(
 'git',['archive','--format=tar',sha],{cwd:root,maxBuffer:256*1024*1024}
)).digest('hex');
// Every waiver must point at a real approval record committed in the repo.
const approvalRecordFor=(evidence)=>{for(const e of evidence||[]){if(typeof e!=='string')continue;const match=e.match(/(docs\/[A-Za-z0-9_./-]+\.md)/);if(match)return match[1];}return null;};
const ids=new Set();
const expectedGateIds = [
 'master_source','site_hero','hud_compact','behavior_8','operational_5',
 'interaction_safety','hud_integration','site_integration','runtime_qa',
 'site_qa','owner_visual_approval'
];
check(m.schema_version==='1.1','Expected Companion 2D readiness schema 1.1');
check(m.scope_contract==='docs/design/nex/COMPANION_2D_CLIPPY_LITE.md','Missing Companion 2D scope contract');
check(m.scope_version==='companion-2d-mvp-2026-11-01','Unexpected scope version');
check(Array.isArray(m.deferred_features) &&
 m.deferred_features.some(item=>item.id==='turnaround_360' &&
  item.status==='DEFERRED_FUTURE_NOT_A_RELEASE_GATE'),
 '360-degree feature must remain traceable as deferred (not a release gate)');

check(m.publication_policy==='ATOMIC_HUD_AND_SITE','Must release HUD and Site atomically');
check(m.status==='BLOCKED'||m.status==='READY','Invalid release readiness status');
check(Array.isArray(m.requirements)&&m.requirements.length===11,'Expected 11 hard release gates');
for(const item of m.requirements||[]){
 check(!ids.has(item.id),'Duplicate gate '+item.id);ids.add(item.id);
 check(item.status==='BLOCKED'||item.status==='PASSED'||item.status==='WAIVED_BY_OWNER','Invalid gate status '+item.id);
 check(Array.isArray(item.evidence),'Missing evidence array '+item.id);
 const path=resolve(root,item.contract||'');
 check(path.startsWith(root+sep)&&existsSync(path),'Missing normative document: '+item.contract);
 if(item.status==='PASSED'){
   check(item.evidence.length>0,'Gate PASSED without linked evidence: '+item.id);
   for(const e of item.evidence)check(typeof e==='string'&&e.trim().length>8,'Unusable evidence: '+item.id);
 }
}
check(expectedGateIds.every(id=>ids.has(id)) && ids.size===expectedGateIds.length,
 'Companion 2D readiness gate IDs differ from the approved scope');
// A waiver remains useful history, but it is not evidence that a deliverable
// passed. READY is reserved for a candidate with evidence on all 11 gates.
const allPassed=(m.requirements||[]).every(x=>x.status==='PASSED');
// The owner let exactly v1.1.0 ship with waived gates (2027-01-02); see the
// record. The public site stays closed, and an open gate still blocks.
const ownerException=!allPassed && m.release_target==='v1.1.0' &&
 existsSync(resolve(root,'docs/release-approvals/WAIVERS-V1.1.0-20270102.md')) &&
 (m.requirements||[]).every(x=>x.status==='PASSED'||x.status==='WAIVED_BY_OWNER');
for(const x of m.requirements||[]){
 if(x.status==='WAIVED_BY_OWNER'){
  const record=approvalRecordFor(x.evidence);
  check(record!==null && record.includes('approval-records/') && existsSync(resolve(root,record)),
   'Waived gate without an existing owner approval record: '+x.id);
 }
}
if(m.status==='READY'){
 check(allPassed||ownerException,'Release marked READY without PASSED evidence for all 11 gates; owner waivers do not substitute for evidence');
 if(ownerException)check(m.public_site_allowed===false&&m.replace_hud_allowed===true,'The v1.1.0 exception ships the HUD and keeps the public site closed');
 else check(m.public_site_allowed===true&&m.replace_hud_allowed===true,'READY state must activate both surfaces');
 const validReferenceCommit=typeof m.reference_commit==='string'&&/^[a-f0-9]{40}$/.test(m.reference_commit);
 check(validReferenceCommit,'Missing 40-char source SHA');
 const validArtifactSha=typeof m.release_artifact_sha256==='string'&&/^[a-f0-9]{64}$/.test(m.release_artifact_sha256);
 check(validArtifactSha,'Missing release artifact SHA-256');
 check(Boolean(m.approval?.approved_by&&m.approval.approved_at&&m.approval.approved_commit),'Missing explicit human approval');
 check(!/^(nobody|none|placeholder|x+)$/i.test(String(m.approval?.approved_by||'')),'Owner approval identity is a placeholder');
 const referenceCommitExists=validReferenceCommit&&commitExists(m.reference_commit);
 check(referenceCommitExists,'reference_commit does not exist in this checkout');
 if(referenceCommitExists&&validArtifactSha){
  try{
   const computedArtifactSha=sourceArchiveSha256(m.reference_commit);
   check(computedArtifactSha===m.release_artifact_sha256,
    'release_artifact_sha256 does not match git archive --format=tar of reference_commit');
  }catch{
   check(false,'could not compute git archive --format=tar for reference_commit');
  }
 }
 check(m.approval?.approved_commit===m.reference_commit,'Approval must bind to exact source SHA');
} else {
 check(m.public_site_allowed===false,'Site publication must be false while BLOCKED');
 check(m.replace_hud_allowed===false,'HUD replacement must be false while BLOCKED');
 check(!allPassed,'All requirements PASSED while release still BLOCKED; resolve state explicitly');
}
if(process.argv.includes('--require-ready'))check(m.status==='READY','NEX full HUD + Site release is BLOCKED');
if(fail.length){for(const error of fail)console.error('FAIL:',error);process.exitCode=1;}
else{
 const passedCount=m.requirements.filter(x=>x.status==='PASSED').length;
 const waivedCount=m.requirements.filter(x=>x.status==='WAIVED_BY_OWNER').length;
 const gateLabel=passedCount+' PASSED'+(waivedCount?' + '+waivedCount+' WAIVED_BY_OWNER':'')+' / '+m.requirements.length+' gates';
 console.log('NEX joint release:',m.status,'('+gateLabel+')','; public site:',m.public_site_allowed);
}
