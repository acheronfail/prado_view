<script lang="ts">
 import {onMount} from 'svelte';
 import {channelName,type Sample,type State} from './types';
 import InjectorResult from './InjectorResult.svelte';
 let {sample,sessionState}:{sample:Sample;sessionState:State}=$props();
 let channel=$state('');let busy=$state(false);let error=$state('');let now=$state(Date.now());
 const control=$derived(sessionState.injector);
 const running=$derived(control?.state==='active'&&control.kind!=='bank');
 const available=$derived(sample.channels.filter(c=>c.petrol!==null&&c.petrol>=0&&c.gas!==null&&c.gas>=0));
 const signalActive=$derived(available.some(c=>c.id===channel&&(c.petrol??0)>0&&(c.gas??0)>0));
 const actions=$derived(sessionState.actions?.filter(a=>a.kind==='injector_action')??[]);
 const last=$derived(actions[actions.length-1]);
 const remaining=$derived(Math.min(20,Math.max(0,Math.ceil((Date.parse(control?.expires??'')-now)/1000)))||0);
 const label=(id?:string)=>{const c=sample.channels.find(c=>c.id===id);return c?channelName(c):id??''};
 $effect(()=>{if(!available.some(c=>c.id===channel))channel=available[0]?.id??'';});
 onMount(()=>{const timer=setInterval(()=>now=Date.now(),250);return()=>clearInterval(timer);});
 async function act(operation:'start'|'restore'){
  if(busy)return;busy=true;error='';
  try{const r=await fetch('api/injector',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionState.session,channel,operation})});if(!r.ok){const body=await r.json();throw new Error(body.error??'Injector action failed');}}
  catch(e){error=(e as Error).message;}finally{busy=false;}
 }
</script>
{#if control?.supported||last}
 <div class="injector-check">
  <h3>Check one injector</h3>
  {#if sessionState.status==='recording'&&control?.supported}
   {#if running}
    <div class="controls"><strong>{label(control.channel)} on petrol · {remaining}s</strong><button onclick={()=>act('restore')} disabled={busy}>Restore gas</button></div>
   {:else}
    <div class="controls"><label>Channel <select bind:value={channel} disabled={busy||!available.length}>{#each available as c}<option value={c.id}>{channelName(c)}</option>{/each}</select></label><button onclick={()=>act('start')} disabled={busy||!channel||!signalActive||sample.mode!=='gas'||sample.rpm===0||control.state==='unverified'||control.kind==='bank'&&control.state==='active'}>Run on petrol</button></div>
    <p>Switches one channel to petrol for 20 seconds.</p>
   {/if}
  {/if}
  {#if last&&!running}<p class:warning={last.result==='unverified'}>{label(last.channel)} · {last.result==='unverified'?'Restoration unverified':last.result==='rejected'?'Check not started':last.operation==='start'?'Petrol selected':'Gas restored'}{#if last.simulated} · Demo{/if}</p>{/if}
  {#if last?.result==='verified'&&last.operation!=='start'&&!running}{#key sessionState.session+last.time+last.operation}<InjectorResult sessionId={sessionState.session} channelLabel={label(last.channel)}/>{/key}{/if}
  {#if error}<p role="alert" class="warning">{error}</p>{/if}
 </div>
{/if}
<style>
 .injector-check{border-top:1px solid #edf0f3;margin-top:20px;padding-top:18px}h3{font-size:14px;margin:0 0 12px}.controls{display:flex;align-items:center;gap:12px;flex-wrap:wrap;font-size:13px}label{display:flex;align-items:center;gap:8px;color:#526271}select,button{border:1px solid #dce2e8;border-radius:6px;background:white;padding:8px 12px;font-size:inherit;font-weight:inherit}button{background:#137963;color:white;border-color:#137963;cursor:pointer}button:disabled{opacity:.45;cursor:default}p{font-size:12px;color:#72808d;margin:10px 0 0}.warning{color:#9c4141}strong{font-weight:500}
</style>
