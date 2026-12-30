<script lang="ts">
 import type {Sample,State} from './types';
 let {sample,sessionState}:{sample:Sample;sessionState:State}=$props();
 let busy=$state(false),error=$state('');
 const count=$derived(sample.diagnosis?.emergency_starts_used);
 const actions=$derived(sessionState.actions?.filter(a=>a.operation==='reset_emergency_starts')??[]);
 const action=$derived(actions[actions.length-1]);
 const canReset=$derived((sessionState.status==='live'||sessionState.status==='recording')&&sessionState.can_reset_emergency_starts&&!sessionState.calibration?.active&&sessionState.injector?.state!=='active'&&(sample.diagnosis?.gas_override_mask??1)===0);
 async function reset(){
  if(busy||count===undefined||!canReset)return;busy=true;error='';
  try{const r=await fetch('api/emergency-starts/reset',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,expected:count})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Could not reset used starts');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
{#if count!==undefined}
 <details class="starts"><summary>Emergency starts</summary>
  <div class="counter"><span>Starts used</span><strong>{count}</strong>{#if canReset&&count>0}<button onclick={reset} disabled={busy}>{busy?'Resetting…':'Reset count'}</button>{/if}</div>
  {#if action?.result==='verified'}<p>Reset · {action.before?.emergency_starts_used} → 0</p>{/if}
  {#if action?.result==='unverified'}<p class="error">Reset not verified</p>{/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
 </details>
{/if}
<style>
 .starts{border-top:1px solid var(--divider);margin-top:16px;padding-top:13px}summary{cursor:pointer;color:var(--muted);font-size:12px;font-weight:550;min-height:22px}summary:focus-visible{outline:3px solid var(--accent);outline-offset:3px}.counter{display:flex;align-items:center;gap:12px;padding:10px 0;font-size:12px;color:var(--subtle)}.counter strong{margin-left:auto;color:var(--text);font-weight:600;font-variant-numeric:tabular-nums}button{font:inherit;font-size:12px;background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:7px 10px;color:var(--text);cursor:pointer}button:disabled{opacity:.45;cursor:default}p{font-size:12px;color:var(--subtle);margin:5px 0}.error{color:var(--danger)}
</style>
