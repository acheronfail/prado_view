<script lang="ts">
 import type {Sample,State} from './types';
 let {sample,sessionState}:{sample:Sample;sessionState:State}=$props();
 let busy=$state(false),error=$state('');
 const target=$derived(sample.mode==='gas'||sample.mode==='waiting'?'petrol':'gas');
 const unavailable=$derived(sessionState.injector?.state==='active'||!sample.rpm||sample.mode==='inactive'||sample.diagnosis?.gas_override_mask!==0);
 async function change(){
  if(busy)return;busy=true;error='';
  try{const r=await fetch('api/fuel',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,fuel:target})});if(!r.ok){const b=await r.json();throw new Error(b.error??'Fuel request failed');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
{#if (sessionState.status==='live'||sessionState.status==='recording')&&sessionState.can_change_fuel}
 <button onclick={change} disabled={busy||unavailable}>{busy?'Switching…':target==='gas'?'Use gas':'Use petrol'}</button>
 {#if error}<p role="alert">{error}</p>{/if}
{/if}
<style>button{font:inherit;font-size:12px;background:var(--surface);border:1px solid var(--line);border-radius:6px;color:var(--text);padding:6px 10px;white-space:nowrap;grid-column:2;grid-row:1/3;min-height:34px;cursor:pointer}button:hover:enabled{background:var(--inset)}button:disabled{opacity:.45;cursor:default}p{grid-column:1/-1;font-size:12px;line-height:1.4;color:var(--danger);margin:8px 0 0}</style>
