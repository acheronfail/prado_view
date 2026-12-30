<script lang="ts">
 import type {State} from './types';
 import {calibrationInstruction} from './calibration';
 let {session,data,targetRPM,disabled=false}:{session:State;data:string;targetRPM?:number;disabled?:boolean}=$props();
 let pending=$state(false),error=$state('');
 const calibration=$derived(session.calibration);
 const instruction=$derived(calibrationInstruction(calibration,calibration?.target_rpm??targetRPM));
 async function command(operation:'start'|'stop'){
  pending=true;error='';
  try{const response=await fetch(`api/calibration/${operation}`,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(operation==='start'?{session:session.session,expected:data}:{session:session.session})});if(!response.ok){const b=await response.json();throw new Error(b.error);}}
  catch(e){error=(e as Error).message;}finally{pending=false;}
 }
</script>
<section class="calibration-panel" aria-label="Automatic calibration">
 <header><h2>Automatic calibration</h2></header>
 {#if calibration?.active}
  <div class="calibration-status" role="status"><strong>{instruction}</strong><span>{calibration.percent}%</span></div>
  {#if calibration.stage==='Calibrating'&&calibration.rpm!==undefined}<div class="engine-speed"><span>Engine speed</span><strong>{calibration.rpm.toLocaleString()} <small>rpm</small></strong></div>{/if}
  <progress max="100" value={calibration.percent} aria-label="Calibration progress"></progress>
 {:else if calibration?.result}
  <div class="outcome" class:success={calibration.result==='verified'} role="status">{calibration.result==='verified'?'Calibration completed':calibration.result==='cancelled'?'Calibration stopped':'Calibration did not complete'}</div>
 {:else}<p>Warm the engine and select petrol.</p>{/if}
 {#if error||calibration?.error}<p class="error" role="alert">{error||calibration?.error}</p>{/if}
 {#if calibration?.problems?.length}<ul>{#each calibration.problems as problem}<li>{problem}</li>{/each}</ul>{/if}
 <footer>
  <div class="files">{#if calibration?.backup}<a href={'api/calibration/files/'+encodeURIComponent(calibration.backup)} download>Before calibration</a>{/if}{#if calibration?.after}<a href={'api/calibration/files/'+encodeURIComponent(calibration.after)} download>After calibration</a>{/if}</div>
  {#if calibration?.active}<button class="button secondary" onclick={()=>command('stop')} disabled={pending||!calibration.can_stop}>{calibration.can_stop?'Stop calibration':'Finishing…'}</button>
  {:else}<button class="button primary" onclick={()=>command('start')} disabled={disabled||pending}>Start calibration</button>{/if}
 </footer>
</section>
<style>
 .engine-speed{display:flex;justify-content:space-between;align-items:center;font-size:12px;color:var(--muted);margin-bottom:15px}.engine-speed strong{font-size:17px;color:var(--text);font-variant-numeric:tabular-nums}.engine-speed small{font-weight:400;font-size:12px}
 .calibration-panel{background:var(--surface);border:1px solid var(--line);border-radius:10px;padding:26px;max-width:700px}header{display:flex;align-items:center;gap:10px;margin-bottom:24px}h2{margin:0;color:var(--text);font-size:18px}p{color:var(--muted);font-size:14px;margin:0 0 22px}.calibration-status{display:flex;justify-content:space-between;gap:20px;color:var(--text);font-size:17px;margin-bottom:14px}.calibration-status span{color:var(--accent);font-variant-numeric:tabular-nums}progress{display:block;width:100%;height:9px;accent-color:var(--accent);margin-bottom:26px;border:0;border-radius:8px;overflow:hidden}progress::-webkit-progress-bar{background:var(--accent-bg)}progress::-webkit-progress-value{background:var(--accent)}.outcome{font-size:17px;margin-bottom:24px;color:var(--warning)}.success{color:var(--accent)}.error{color:var(--danger);line-height:1.5}ul{padding-left:18px;color:var(--danger);font-size:14px;line-height:1.8}footer{display:flex;justify-content:space-between;align-items:center;gap:20px}.files{display:flex;gap:16px;flex-wrap:wrap}.files a{font-size:12px;color:var(--accent);text-decoration:underline;text-underline-offset:3px}@media(max-width:600px){.calibration-panel{padding:20px}footer{align-items:flex-start;flex-direction:column}.calibration-status{font-size:15px}}
</style>
