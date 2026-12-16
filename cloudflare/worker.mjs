const MAX_BYTES=512*1024, IDLE_SECONDS=86400, MAX_STORAGE=700*1000*1000;
const PUBLIC_ORIGIN="https://geodex-api.formline-app-d6e2.workers.dev";
const headers={"Access-Control-Allow-Origin":"*","Access-Control-Expose-Headers":"ETag, X-Geodex-SHA256, X-Geodex-Expires-At","X-Content-Type-Options":"nosniff","Referrer-Policy":"no-referrer","Cache-Control":"no-store"};
function json(data,status=200,head=false){return new Response(head?null:JSON.stringify(data),{status,headers:{...headers,"Content-Type":"application/json; charset=utf-8"}})}
function valid(m,id,size,now){
 return !!m && m.schema===1 && m.id===id && m.status==="source-reviewed" && typeof m.name==="string" && m.name.length>0 && m.name.length<=120 && !/[\p{C}]/u.test(m.name) && typeof m.modId==="string" && m.modId.length<=100 && /^[a-z0-9_-]+\.[a-z0-9_.-]+$/.test(m.modId) && !m.modId.includes("..") && !m.modId.endsWith(".") && !/^(con|prn|aux|nul|com[1-9]|lpt[1-9])\./i.test(m.modId) && typeof m.version==="string" && m.version.length<=80 && /^v?\d+\.\d+\.\d+(?:[-+][a-zA-Z0-9.-]+)?$/.test(m.version) && m.platform==="win" && m.gd==="2.2091" && m.geode==="6.0.0" && /^[a-f0-9]{64}$/.test(m.sha256) && Number.isInteger(m.bytes) && m.bytes===size && size>3 && size<=MAX_BYTES && Number.isSafeInteger(m.expiresAt);
}

async function digest(bytes){return Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",bytes)),n=>n.toString(16).padStart(2,"0")).join("");}
async function upload(request,env,id,now){
 const token=(request.headers.get("Authorization")||"").match(/^Bearer ([a-f0-9]{64})$/)?.[1];
 if(!token)return json({error:"single-use upload authorization required"},401);
 const th=await digest(new TextEncoder().encode(token));
 const row=await env.QUOTA.prepare("SELECT * FROM reservations WHERE id=? AND token_hash=? AND state='reserved' AND deleting=0 AND upload_until>?").bind(id,th,now).first();
 if(!row)return json({error:"invalid, used or expired authorization"},403);
 let m;try{m=JSON.parse(row.metadata)}catch{return json({error:"invalid reservation"},409);}
 if(!valid(m,id,row.bytes,now)||m.sha256!==row.sha256||m.expiresAt!==row.expires_at||row.expires_at<=now)return json({error:"invalid reservation"},409);
 const length=request.headers.get("Content-Length");
 if(length!==null&&Number(length)!==row.bytes)return json({error:"incorrect archive size"},413);
 if(!request.body)return json({error:"archive required"},400);
 const reader=request.body.getReader(),b=new Uint8Array(row.bytes);let offset=0;
 try{for(;;){const {done,value}=await reader.read();if(done)break;if(offset+value.length>b.length){await reader.cancel();return json({error:"archive exceeds reservation"},413);}b.set(value,offset);offset+=value.length;}}finally{reader.releaseLock();}
 if(offset!==b.length||b[0]!==80||b[1]!==75||b[2]!==3||b[3]!==4||await digest(b)!==row.sha256)return json({error:"archive does not match approved hash"},409);
 const claimed=await env.QUOTA.prepare("UPDATE reservations SET state='claimed' WHERE id=? AND token_hash=? AND state='reserved' AND upload_until>unixepoch()").bind(id,th).run();
 if(claimed.meta.changes!==1)return json({error:"authorization already used"},409);
 // Keep reservation even if upload fails: no quota refund or duplicate writes.
 await env.PROJECTS.put("project:"+id,b,{metadata:m});
 const published=await env.QUOTA.prepare("UPDATE reservations SET state='published',expires_at=unixepoch()+86400 WHERE id=? AND state='claimed' AND deleting=0 RETURNING expires_at").bind(id).first();
 if(!published)return json({error:"publication unavailable"},503);
 return json({id,status:"source-reviewed",expiresAt:published.expires_at,sha256:row.sha256,compiled:false},201);
}

export default {async fetch(request,env){
 const url=new URL(request.url),head=request.method==="HEAD";
 if(request.method!=="GET"&&!head&&request.method!=="POST")return json({error:"method not allowed"},405);
 const now=Math.floor(Date.now()/1000);
 if(url.pathname==="/health"&&request.method!=="POST")return json({service:"geodex",api:1,storage:"kv",mode:"source-preview",publicUploads:false,authorizedUploads:true,atomicReservations:true,idleExpiryHours:24,cleanupIntervalMinutes:15,maxCompressedBytes:MAX_BYTES,publisherBudgetBytes:MAX_STORAGE},200,head);
 const resolve=url.pathname.match(/^\/v1\/projects\/resolve\/([a-f0-9]{64})$/);
 if(resolve){
  if(request.method==="POST")return json({error:"method not allowed"},405);
  try{
   const row=await env.QUOTA.prepare("SELECT id FROM reservations WHERE sha256=? AND state='published' AND deleting=0 AND expires_at>unixepoch()").bind(resolve[1]).first();
   if(!row)return json({error:"project missing or expired"},404,head);
   return await this.fetch(new Request(PUBLIC_ORIGIN+"/v1/projects/"+row.id,{method:request.method}),env);
  }catch{return json({error:"storage temporarily unavailable"},503,head);}
 }
 const match=url.pathname.match(/^\/v1\/projects\/([1-9][0-9]{15,19})(\/source)?$/);
 if(!match)return json({error:"not found"},404,head);
 try{
  const id=match[1];
  if(request.method==="POST"){if(!match[2])return json({error:"method not allowed"},405);return await upload(request,env,id,now);}
  const row=await env.QUOTA.prepare("SELECT expires_at,sha256,bytes FROM reservations WHERE id=? AND state='published' AND deleting=0 AND expires_at>unixepoch()").bind(id).first();
  if(!row)return json({error:"project missing or expired"},404,head);
  const {value,metadata:m}=await env.PROJECTS.getWithMetadata("project:"+id,{type:"arrayBuffer",cacheTtl:30});
  if(!value||!m)return json({error:"project missing or expired"},404,head);
  if(!valid(m,id,value.byteLength,now)||row.sha256!==m.sha256||row.bytes!==m.bytes)return json({error:"project unavailable"},409,head);
  const b=new Uint8Array(value);
  if(b[0]!==80||b[1]!==75||b[2]!==3||b[3]!==4)return json({error:"invalid source archive"},409,head);
  if(!match[2])return json({schema:1,id,name:m.name,modId:m.modId,version:m.version,platform:m.platform,gd:m.gd,geode:m.geode,sha256:m.sha256,bytes:m.bytes,expiresAt:row.expires_at,idleExpiryHours:24,status:"source-reviewed",compiled:false,runtimeTested:false,source:PUBLIC_ORIGIN+"/v1/projects/"+id+"/source"},200,head);
  const actual=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",value)),n=>n.toString(16).padStart(2,"0")).join("");
  if(actual!==m.sha256)return json({error:"source integrity mismatch"},409,head);
  let expiry=row.expires_at;
  if(!head){const touched=await env.QUOTA.prepare("UPDATE reservations SET expires_at=unixepoch()+86400 WHERE id=? AND state='published' AND deleting=0 AND expires_at>unixepoch() RETURNING expires_at").bind(id).first();if(!touched)return json({error:"project expired"},404);expiry=touched.expires_at;}
  const etag='"'+actual+'"';
  const h={...headers,"Content-Type":"application/zip","Content-Disposition":'attachment; filename="geodex-'+id+'.zip"',"ETag":etag,"X-Geodex-SHA256":actual,"X-Geodex-Expires-At":String(expiry)};
  if(request.headers.get("If-None-Match")===etag)return new Response(null,{status:304,headers:h});
  return new Response(head?null:value,{headers:{...h,"Content-Length":String(value.byteLength)}});
 }catch{return json({error:"storage temporarily unavailable"},503,head);}
},async scheduled(event,env,ctx){
 const {results}=await env.QUOTA.prepare("SELECT id FROM reservations WHERE deleting=1 OR (expires_at<=unixepoch() AND (state='published' OR expires_at<=unixepoch()-3600)) ORDER BY expires_at LIMIT 10").all();
 for(const {id} of results){
  try{
   const claimed=await env.QUOTA.prepare("UPDATE reservations SET deleting=1 WHERE id=? AND (deleting=1 OR (expires_at<=unixepoch() AND (state='published' OR expires_at<=unixepoch()-3600)))").bind(id).run();
   if(claimed.meta.changes!==1)continue;
   await env.PROJECTS.delete("project:"+id);
   await env.QUOTA.prepare("DELETE FROM reservations WHERE id=? AND deleting=1").bind(id).run();
  }catch(e){console.error("Geodex cleanup failed",id,String(e));}
 }
}};
