<script lang="ts">
 import {channelName,type Sample,type State} from './types';
 let {sample,sessionState}:{sample:Sample;sessionState:State}=$props();
 let busy=$state(false),error=$state('');
 const control=$derived(sessionState.injector);
 const actions=$derived(sessionState.actions?.filter(a=>a.kind==='bank_action')??[]);
 const last=$derived(actions[actions.length-1]);
 const mask=$derived(control?.kind==='bank'?control.mask??0:0);
 const banks=$derived([1,2].map(bank=>({bank,channels:sample.channels.filter(c=>c.group===bank&&(c.petrol!==null||c.gas!==null)),selected:!!(mask&(bank===1?0x10f:0x2f0))})).filter(b=>b.channels.length||b.selected));
 const conflict=$derived(control?.state==='active'&&control.kind!=='bank'||control?.state==='unverified'||(sample.diagnosis?.gas_override_mask??0)!==0&&control?.kind!=='bank');
 async function change(bank:number,petrol:boolean){
  if(busy)return;busy=true;error='';
  try{const r=await fetch('api/bank',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,bank,petrol})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Bank selection failed');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
{#if control?.supported&&sessionState.status==='recording'}
 <section class="bank-overrides" aria-label="Petrol bank overrides">
  <h3>Petrol override</h3>
  {#each banks as b}<div class="bank-row"><div><strong>Bank {b.bank}</strong><span>{b.channels.map(channelName).join(' · ')}</span></div><button role="switch" aria-checked={b.selected} aria-label={`Bank ${b.bank} on petrol`} onclick={()=>change(b.bank,!b.selected)} disabled={busy||conflict||!b.selected&&(sample.mode!=='gas'||sample.rpm===0)}><span class="toggle-state" aria-hidden="true">{b.selected?'On':'Off'}</span><span class="toggle-track" aria-hidden="true"><span class="toggle-thumb"></span></span></button></div>{/each}
  {#if error}<p role="alert">{error}</p>{/if}
 </section>
{/if}
{#if sessionState.status!=='recording'&&last?.operation==='close'}<p class="bank-result">{last.result==='verified'?'Bank overrides restored to gas':'Bank restoration unverified'}</p>{/if}
<style>
 .bank-overrides{border-top:1px solid #edf0f3;margin-top:20px;padding-top:18px}
 h3{font-size:14px;margin:0 0 12px}
 .bank-row{display:flex;align-items:center;justify-content:space-between;gap:16px;min-height:44px;font-size:13px}
 .bank-row>div{display:flex;gap:12px;align-items:baseline;flex-wrap:wrap}
 strong{font-weight:500}.bank-row>div>span{font-size:12px;color:#72808d}
 button{font:inherit;display:inline-flex;align-items:center;gap:9px;min-height:44px;min-width:80px;justify-content:flex-end;border:0;background:transparent;color:#72808d;padding:6px 0 6px 10px;cursor:pointer;border-radius:6px}
 .toggle-state{font-size:12px;min-width:20px;text-align:left}
 .toggle-track{display:flex;align-items:center;width:38px;height:23px;padding:3px;border-radius:14px;background:#c2cbd2;transition:background .15s}
 .toggle-thumb{display:block;width:17px;height:17px;background:white;border-radius:50%;box-shadow:0 1px 3px #14263825;transition:transform .15s}
 button[aria-checked=true]{color:#137963}
 button[aria-checked=true] .toggle-track{background:#137963}
 button[aria-checked=true] .toggle-thumb{transform:translateX(15px)}
 button:hover:enabled .toggle-track{box-shadow:0 0 0 3px #13796312}
 button:disabled{opacity:.45;cursor:default}
 p{font-size:12px;color:#9c4141;margin:10px 0 0}
 @media(prefers-reduced-motion:reduce){.toggle-track,.toggle-thumb{transition:none}}
</style>
