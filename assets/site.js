'use strict';
const tabs=['home','agent','terminal','docs'];
function route(){
 const id=location.hash.slice(1);const current=tabs.includes(id)?id:'home';
 document.querySelectorAll('.page').forEach(p=>p.hidden=p.id!==current);
 document.querySelectorAll('[data-tab]').forEach(a=>{if(a.dataset.tab===current)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current')});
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
  const res=await fetch('https://raw.githubusercontent.com/fuckcatto/geodex/main/registry/projects/'+id+'.json',{cache:'no-store'});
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
  box.append(el('code',cmd));
  const b=el('button','Copy install command');b.type='button';b.addEventListener('click',()=>copy(cmd));box.append(b);
  const a=el('a','Build logs ↗');a.href=r.logs;box.append(a);
  result.replaceChildren(box);
 }catch(err){if(token===generation)result.textContent='Could not load a valid registry record. Try again later.'}
});

const agentRoot='https://fuckcatto.github.io/geodex/';
const aiGuides={universal:'ai/',claude:'ai/claude/',chatgpt:'ai/chatgpt/',deepseek:'ai/deepseek/'};
const aiNames={universal:'your AI',claude:'Claude',chatgpt:'ChatGPT',deepseek:'DeepSeek'};
const aiApps={claude:'https://claude.ai/new',chatgpt:'https://chatgpt.com/',deepseek:'https://chat.deepseek.com/'};
function selectAI(provider){
 if(!Object.prototype.hasOwnProperty.call(aiGuides,provider))provider='universal';
 document.querySelectorAll('[data-ai]').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.ai===provider)));
 const link=agentRoot+aiGuides[provider];
 for(const id of ['agent-url','agent-url-2']){const a=document.getElementById(id);a.href=link;a.textContent=link;}
 document.getElementById('ai-link-label').textContent='Send this link to '+aiNames[provider]+'.';
 const open=document.getElementById('open-ai');open.hidden=!aiApps[provider];
 if(aiApps[provider]){open.href=aiApps[provider];open.firstChild.textContent='Open '+aiNames[provider]+' ';}
 else open.removeAttribute('href');
}
document.querySelectorAll('[data-ai]').forEach(b=>b.addEventListener('click',()=>selectAI(b.dataset.ai)));
document.querySelectorAll('[data-copy-href]').forEach(b=>b.addEventListener('click',()=>copy(document.getElementById(b.dataset.copyHref).href)));
const lookupButton=document.getElementById('show-lookup'),lookup=document.getElementById('lookup');
lookupButton.addEventListener('click',()=>{lookup.hidden=!lookup.hidden;lookupButton.setAttribute('aria-expanded',String(!lookup.hidden));if(!lookup.hidden)document.getElementById('project-id').focus();});
selectAI('universal');
