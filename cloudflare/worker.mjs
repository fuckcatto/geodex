const MAX_BYTES=512*1024, TTL_DAYS=14, MAX_STORAGE=700*1000*1000;
const PUBLIC_ORIGIN="https://geodex-api.formline-app-d6e2.workers.dev";
const headers={"Access-Control-Allow-Origin":"*","Access-Control-Expose-Headers":"ETag, X-Geodex-SHA256","X-Content-Type-Options":"nosniff","Referrer-Policy":"no-referrer","Cache-Control":"no-store"};
function json(data,status=200,head=false){return new Response(head?null:JSON.stringify(data),{status,headers:{...headers,"Content-Type":"application/json; charset=utf-8"}})}
function valid(m,id,size,now){
 return !!m && m.schema===1 && m.id===id && m.status==="source-reviewed" && typeof m.name==="string" && m.name.length>0 && m.name.length<=120 && !/[\p{C}]/u.test(m.name) && typeof m.modId==="string" && m.modId.length<=100 && /^[a-z0-9_-]+\.[a-z0-9_.-]+$/.test(m.modId) && !m.modId.includes("..") && !m.modId.endsWith(".") && !/^(con|prn|aux|nul|com[1-9]|lpt[1-9])\./i.test(m.modId) && typeof m.version==="string" && m.version.length<=80 && /^v?\d+\.\d+\.\d+(?:[-+][a-zA-Z0-9.-]+)?$/.test(m.version) && m.platform==="win" && m.gd==="2.2091" && m.geode==="6.0.0" && /^[a-f0-9]{64}$/.test(m.sha256) && Number.isInteger(m.bytes) && m.bytes===size && size>3 && size<=MAX_BYTES && Number.isSafeInteger(m.expiresAt) && m.expiresAt>now && m.expiresAt<=now+TTL_DAYS*86400+300;
}
export default {async fetch(request,env){
 const url=new URL(request.url),head=request.method==="HEAD";
 if(request.method!=="GET"&&!head)return json({error:"read-only API; authorized publisher required"},405);
 const now=Math.floor(Date.now()/1000);
 if(url.pathname==="/health")return json({service:"geodex",api:1,storage:"kv",mode:"source-preview",publicUploads:false,defaultTtlDays:TTL_DAYS,maxCompressedBytes:MAX_BYTES,publisherBudgetBytes:MAX_STORAGE},200,head);
 const match=url.pathname.match(/^\/v1\/projects\/([1-9][0-9]{15,19})(\/source)?$/);
 if(!match)return json({error:"not found"},404,head);
 try{
  const id=match[1];
  const {value,metadata:m}=await env.PROJECTS.getWithMetadata("project:"+id,{type:"arrayBuffer",cacheTtl:30});
  if(!value||!m||!Number.isSafeInteger(m.expiresAt)||m.expiresAt<=now)return json({error:"project missing or expired"},404,head);
  if(!valid(m,id,value.byteLength,now))return json({error:"project unavailable"},409,head);
  const b=new Uint8Array(value);
  if(b[0]!==80||b[1]!==75||b[2]!==3||b[3]!==4)return json({error:"invalid source archive"},409,head);
  if(!match[2])return json({schema:1,id,name:m.name,modId:m.modId,version:m.version,platform:m.platform,gd:m.gd,geode:m.geode,sha256:m.sha256,bytes:m.bytes,expiresAt:m.expiresAt,status:"source-reviewed",compiled:false,runtimeTested:false,source:PUBLIC_ORIGIN+"/v1/projects/"+id+"/source"},200,head);
  const actual=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",value)),n=>n.toString(16).padStart(2,"0")).join("");
  if(actual!==m.sha256)return json({error:"source integrity mismatch"},409,head);
  const etag='"'+actual+'"';
  const h={...headers,"Content-Type":"application/zip","Content-Disposition":'attachment; filename="geodex-'+id+'.zip"',"ETag":etag,"X-Geodex-SHA256":actual};
  if(request.headers.get("If-None-Match")===etag)return new Response(null,{status:304,headers:h});
  return new Response(head?null:value,{headers:{...h,"Content-Length":String(value.byteLength)}});
 }catch{return json({error:"storage temporarily unavailable"},503,head);}
}};
