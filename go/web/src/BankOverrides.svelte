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
  {#each banks as b}<div class="bank-row"><div><strong>Bank {b.bank}</strong><span>{b.channels.map(channelName).join(' · ')}</span></div><button role="switch" aria-checked={b.selected} aria-label={`Bank ${b.bank} on petrol`} onclick={()=>change(b.bank,!b.selected)} disabled={busy||conflict||!b.selected&&(sample.mode!=='gas'||sample.rpm===0)}>{b.selected?'Restore gas':'Use petrol'}</button></div>{/each}
  {#if error}<p role="alert">{error}</p>{/if}
 </section>
{/if}
{#if sessionState.status!=='recording'&&last?.operation==='close'}<p class="bank-result">{last.result==='verified'?'Bank overrides restored to gas':'Bank restoration unverified'}</p>{/if}
<style>
 .bank-overrides{border-top:1px solid #edf0f3;margin-top:20px;padding-top:18px}h3{font-size:14px;margin:0 0 12px}.bank-row{display:flex;align-items:center;justify-content:space-between;gap:16px;margin-top:10px;font-size:13px}.bank-row>div{display:flex;gap:12px;align-items:baseline;flex-wrap:wrap}strong{font-weight:500}span{font-size:12px;color:#72808d}button{font:inherit;white-space:nowrap;border:1px solid #dce2e8;border-radius:6px;background:white;color:#43515f;padding:8px 12px;cursor:pointer}button[aria-checked=true]{background:#137963;color:white;border-color:#137963}button:disabled{opacity:.45;cursor:default}p{font-size:12px;color:#9c4141;margin:10px 0 0}
</style>
