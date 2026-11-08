<script lang="ts">
 import {onMount} from 'svelte';
 type Readings={start:string;end:string;count:number;rpm:number;petrol:number;gas:number};
 type Result={session:string;reason?:string;before?:Readings;during?:Readings};
 let {sessionId,channelLabel}:{sessionId:string;channelLabel:string}=$props();
 let result=$state<Result|null>(null);let error=$state('');
 const span=(r:Readings)=>((Date.parse(r.end)-Date.parse(r.start))/1000).toFixed(1);
 onMount(()=>{
  const abort=new AbortController();
  (async()=>{try{const r=await fetch('api/injector/result',{method:'POST',signal:abort.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionId})});if(!r.ok)throw new Error('Result unavailable');const body:Result=await r.json();if(body.session===sessionId)result=body;}catch(e){if(!abort.signal.aborted)error=(e as Error).message;}})();
  return()=>abort.abort();
 });
</script>
{#if result?.before&&result?.during}
 <div class="result" aria-label="Injector check result">
  <h4>{channelLabel} · Mean readings</h4>
  <table><thead><tr><th></th><th>Before</th><th>During</th></tr></thead><tbody>
   <tr><th>Engine speed <small>rpm</small></th><td>{result.before.rpm.toFixed(0)}</td><td>{result.during.rpm.toFixed(0)}</td></tr>
   <tr><th>Petrol <small>ms</small></th><td>{result.before.petrol.toFixed(2)}</td><td>{result.during.petrol.toFixed(2)}</td></tr>
   <tr><th>Gas <small>ms</small></th><td>{result.before.gas.toFixed(2)}</td><td>{result.during.gas.toFixed(2)}</td></tr>
  </tbody></table>
  <p>{span(result.before)}s before · {span(result.during)}s during</p>
 </div>
{:else if result?.reason}<p>{result.reason}</p>
{:else if error}<p>{error}</p>{/if}
<style>
 .result{margin-top:16px;max-width:400px}h4{font-size:12px;font-weight:500;margin:0 0 8px;color:#526271}table{font-size:12px;width:100%;border-collapse:collapse;text-align:right;font-variant-numeric:tabular-nums}th,td{border-bottom:1px solid #edf0f3;padding:7px 0}th{font-weight:400;color:#72808d}th:first-child{text-align:left}td{color:#263743}small{font-size:10px;font-weight:400;margin-left:3px;color:#72808d}p{font-size:12px;color:#72808d;margin:10px 0 0}
</style>
