'use strict';
const tabs=['home','terminal','docs','projects'];
function route(){
 const id=location.hash.slice(1);const current=tabs.includes(id)?id:'home';
 if(document.documentElement.dataset.page===current)return;
 document.documentElement.dataset.page=current;
 document.querySelectorAll('.page').forEach(p=>p.hidden=p.id!==current);
 document.querySelectorAll('[data-tab]').forEach(a=>{if(a.dataset.tab===current)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current')});
 if(!matchMedia('(prefers-reduced-motion: reduce)').matches){const page=document.getElementById(current);if(page.animate)page.animate([{opacity:0,transform:'translateY(6px)'},{opacity:1,transform:'translateY(0)'}],{duration:340,easing:'cubic-bezier(.22,1,.36,1)'});}
}
addEventListener('hashchange',route);route();
let toastTimer;
function toast(s){const t=document.getElementById('toast');t.textContent=s;t.classList.add('show');clearTimeout(toastTimer);toastTimer=setTimeout(()=>t.classList.remove('show'),1700)}
async function copy(s){try{await navigator.clipboard.writeText(s);toast('Copied')}catch{toast('Clipboard unavailable. Select and copy the text.')}}
document.querySelectorAll('[data-copy]').forEach(b=>b.addEventListener('click',()=>copy(document.getElementById(b.dataset.copy).textContent)));
const form=document.getElementById('lookup-form'),result=document.getElementById('lookup-result');
let generation=0;
function el(tag,s){const n=document.createElement(tag);n.textContent=s;return n}
form.addEventListener('submit',async e=>{
 e.preventDefault();const token=++generation,id=document.getElementById('project-id').value.trim();
 result.replaceChildren();
 if(!/^[1-9][0-9]{15,19}$/.test(id)){result.textContent='Enter a 16–20 digit project ID.';return}
 result.textContent='Looking up project…';
 try{
  const cloud='https://geodex-api.formline-app-d6e2.workers.dev/v1/projects/'+id;
  let preview=null;
  try{const p=await fetch(cloud,{cache:'no-store',signal:AbortSignal.timeout(5000)});if(p.ok)preview=await p.json();}catch{}
  if(token!==generation)return;
  if(preview!==null){
   if(preview.schema!==1||preview.id!==id||preview.status!=='source-reviewed'||preview.compiled!==false||typeof preview.name!=='string'||typeof preview.version!=='string'||!Number.isSafeInteger(preview.expiresAt)||preview.expiresAt*1000<=Date.now()||!Number.isInteger(preview.bytes)||preview.bytes<4||preview.bytes>524288||!/^[a-f0-9]{64}$/.test(preview.sha256)||preview.source!==cloud+'/source')throw Error('Invalid source record');
   const box=el('div','');box.className='result';
   box.append(el('h3',preview.name+' · '+preview.version),el('p','Source preview · GD '+preview.gd+' · Geode '+preview.geode),el('p','Expires '+new Date(preview.expiresAt*1000).toLocaleString()+' · '+Math.max(0.1,Math.round(preview.bytes/1024*10)/10)+' KiB'),el('p','Auto-deletes after 24 hours without a source download.'),el('p','Compilation pending — not installable yet.'));
   result.replaceChildren(box);return;
  }
  const res=await fetch('https://raw.githubusercontent.com/fuckcatto/geodex/main/registry/projects/'+id+'.json',{cache:'no-store',signal:AbortSignal.timeout(5000)});
  if(token!==generation)return;
  if(res.status===404){result.textContent='No published build for this ID.';return}
  if(!res.ok)throw Error('Registry unavailable');
  const r=await res.json();if(token!==generation)return;
  const ver=typeof r.version==='string'?r.version.replace(/^v/,''):'';
  const mod=typeof r.modId==='string'?r.modId:'';
  const expected='https://github.com/fuckcatto/geodex/releases/download/project-'+id+'-v'+ver+'/'+mod+'.geode';
  if(r.schema!==1||r.id!==id||r.platform!=='win'||typeof r.name!=='string'||!/^[a-z0-9_-]+\.[a-z0-9_.-]+$/.test(mod)||!/^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$/.test(ver)||r.asset!==expected||!/^[a-f0-9]{64}$/.test(r.sha256)||!/^https:\/\/github\.com\/fuckcatto\/geodex\/actions\/runs\/[0-9]+$/.test(r.logs))throw Error('Invalid registry record');
  const box=el('div','');box.className='result';
  box.append(el('h3',r.name+' · '+r.version),el('p','GD '+r.gd+' · Geode '+r.geode+' · Windows'),el('p',r.runtimeTested===true?'Runtime tested (registry declaration)':'Compiled; runtime test not recorded'));
  const cmd='geodex install '+id;
  const command=el('div','');command.className='project-command';command.append(el('code',cmd));
  const b=el('button','Copy');b.type='button';b.setAttribute('aria-label','Copy install command');b.addEventListener('click',()=>copy(cmd));command.append(b);box.append(command);
  const links=el('div','');links.className='project-links';
  const a=el('a','Build logs ↗');a.href=r.logs;links.append(a);
  if(/^[a-f0-9]{40}$/.test(r.commit)){const source=el('a','Source ↗');source.href='https://github.com/fuckcatto/geodex/tree/'+r.commit+'/projects/'+id;links.append(source);}
  box.append(links);
  result.replaceChildren(box);
 }catch(err){if(token===generation)result.textContent='Could not load a valid registry record. Try again later.'}
});

const agentRoot='https://geodex.work/';
const aiGuides={universal:'ai/',claude:'ai/claude/',chatgpt:'ai/chatgpt/',deepseek:'ai/deepseek/'};
const aiNames={universal:'your AI',claude:'Claude',chatgpt:'ChatGPT',deepseek:'DeepSeek'};
const aiApps={claude:'https://claude.ai/new',chatgpt:'https://chatgpt.com/',deepseek:'https://chat.deepseek.com/'};
function selectAI(provider){
 if(!Object.prototype.hasOwnProperty.call(aiGuides,provider))provider='universal';
 document.querySelectorAll('[data-ai]').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.ai===provider)));
 const link=agentRoot+aiGuides[provider];
 for(const id of ['agent-url']){const a=document.getElementById(id);a.href=link;a.textContent=link;}
 for(const id of ['ai-link-label'])document.getElementById(id).textContent='Give this link to '+aiNames[provider]+'.';
 for(const id of ['open-ai']){const open=document.getElementById(id);open.hidden=!aiApps[provider];if(aiApps[provider]){open.href=aiApps[provider];open.setAttribute('aria-label','Open '+aiNames[provider]);open.title='Open '+aiNames[provider];}else open.removeAttribute('href');}
}
document.querySelectorAll('[data-ai]').forEach(b=>b.addEventListener('click',()=>{selectAI(b.dataset.ai);if(!matchMedia('(prefers-reduced-motion: reduce)').matches){const link=document.getElementById('agent-url');if(link.animate)link.animate([{opacity:.35,transform:'translateY(2px)'},{opacity:1,transform:'translateY(0)'}],{duration:210,easing:'ease-out'});}}));
document.querySelectorAll('[data-copy-href]').forEach(b=>b.addEventListener('click',()=>copy(document.getElementById(b.dataset.copyHref).href)));
selectAI('universal');

/* Native details semantics, with measured height transitions in both directions. */
document.querySelectorAll('.doc-expand').forEach(details=>{
 const summary=details.querySelector('summary');
 const motion=matchMedia('(prefers-reduced-motion: reduce)');
 let animation=null, target=details.open;
 function finish(open){
  details.open=open;
  details.style.height='';
  details.removeAttribute('data-animating');
  details.removeAttribute('data-closing');
 }
 summary.addEventListener('click',event=>{
  if(motion.matches||typeof details.animate!=='function'){
   if(animation){animation.cancel();animation=null;finish(target);}
   return;
  }
  event.preventDefault();
  const next=animation?!target:!details.open;
  const start=details.getBoundingClientRect().height;
  const summaryHeight=summary.getBoundingClientRect().height;
  const borderHeight=details.offsetHeight-details.clientHeight;
  if(animation){animation.cancel();animation=null;}
  target=next;
  details.style.height='';
  details.open=true;
  details.setAttribute('data-animating','');
  if(next)details.removeAttribute('data-closing');else details.setAttribute('data-closing','');
  const end=next?details.getBoundingClientRect().height:summaryHeight+borderHeight;
  details.style.height=start+'px';
  const current=details.animate([{height:start+'px'},{height:end+'px'}],{
   duration:Math.abs(start-end)<1?0:360,
   easing:'cubic-bezier(.22,1,.36,1)',fill:'both'
  });
  animation=current;
  current.onfinish=()=>{
   if(animation!==current)return;
   animation=null;
   finish(next);
   current.cancel();
  };
 });
 motion.addEventListener('change',()=>{
  if(motion.matches&&animation){animation.cancel();animation=null;finish(target);}
 });
});
