import { test } from 'node:test';
import assert from 'node:assert/strict';
import { webcrypto } from 'node:crypto';
import worker from '../cloudflare/worker.mjs';

if (!globalThis.crypto) globalThis.crypto = webcrypto;
const id = '731850126053739885';
const origin = 'https://geodex-api.formline-app-d6e2.workers.dev';
const bytes = Uint8Array.from([80,75,3,4,1,2,3]);
const sha = Buffer.from(await crypto.subtle.digest('SHA-256',bytes)).toString('hex');

function fixture({ state='published', expired=false, deleting=false, fail=false, missing=false }={}) {
  const expires_at = Math.floor(Date.now()/1000)+(expired?-60:600);
  const row = { id, sha256:sha, bytes:bytes.length, expires_at };
  const meta = { schema:1,id,name:'Dash Chaos fixture',modId:'formline.dash-chaos',version:'v0.5.3',platform:'win',gd:'2.2091',geode:'6.0.0',status:'source-reviewed',sha256:sha,bytes:bytes.length,expiresAt:expires_at };
  const queries = [];
  let reads=0;
  const env = {
    QUOTA:{prepare(sql){queries.push(sql);return {bind(value){return {async first(){
      if(fail) throw Error('database unavailable');
      assert.match(sql,/state='published'/);
      assert.match(sql,/deleting=0/);
      assert.match(sql,/expires_at>unixepoch\(\)/);
      if(state!=='published'||expired||deleting) return null;
      if(sql.startsWith('SELECT id FROM')) return value===sha?{id}:null;
      if(sql.startsWith('SELECT expires_at,')) return value===id?row:null;
      throw Error('unexpected SQL: '+sql);
    }}}}}},
    PROJECTS:{async getWithMetadata(key){reads++;assert.equal(key,'project:'+id);return missing?{value:null,metadata:null}:{value:bytes.buffer,metadata:meta};}}
  };
  return {env,queries,get reads(){return reads;}};
}
const req=(f,path,method='GET')=>worker.fetch(new Request(origin+path,{method}),f.env);
const project='/v1/projects/'+id;
const resolve='/v1/projects/resolve/';

test('exact source resolves to existing ID and identical metadata without renewing expiry',async()=>{
  const f=fixture();
  const direct=await req(f,project), found=await req(f,resolve+sha);
  assert.equal(direct.status,200); assert.equal(found.status,200);
  const data=await found.json();
  assert.equal(data.id,id); assert.equal(data.compiled,false);
  assert.deepEqual(data,await direct.json());
  assert.equal(f.reads,2);
  assert.ok(f.queries.every(q=>q.startsWith('SELECT ')));
});
test('HEAD is read-only and returns no body',async()=>{
  const f=fixture(); const r=await req(f,resolve+sha,'HEAD');
  assert.equal(r.status,200); assert.equal(await r.text(),'');
  assert.ok(f.queries.every(q=>q.startsWith('SELECT ')));
});
test('missing, expired, deleting and unpublished identities cannot resolve',async()=>{
  const cases=[fixture(),fixture({expired:true}),fixture({deleting:true}),fixture({state:'reserved'}),fixture({state:'claimed'})];
  for(const [i,f] of cases.entries()){
    const r=await req(f,resolve+(i===0?'0'.repeat(64):sha));
    assert.equal(r.status,404); assert.equal(f.reads,0);
  }
});
test('database failure is not a missing project; missing KV remains unavailable',async()=>{
  assert.equal((await req(fixture({fail:true}),resolve+sha)).status,503);
  assert.equal((await req(fixture({missing:true}),resolve+sha)).status,404);
});
test('resolver rejects writes and source uploads require authorization before touching storage',async()=>{
  const f=fixture();
  assert.equal((await req(f,resolve+sha,'POST')).status,405);
  assert.equal((await req(f,project+'/source','POST')).status,401);
  assert.equal(f.queries.length,0); assert.equal(f.reads,0);
});
