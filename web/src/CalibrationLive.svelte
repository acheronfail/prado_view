<script lang="ts">
 import type {State} from './types';
 import {calibrationInstruction} from './calibration';
 let {session}:{session:State}=$props();
 let pending=$state(false),error=$state('');
 const calibration=$derived(session.calibration);
 async function stop(){pending=true;error='';try{const response=await fetch('api/calibration/stop',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:session.session})});if(!response.ok){const body=await response.json();throw new Error(body.error);}}catch(e){error=(e as Error).message;}finally{pending=false;}}
</script>
{#if calibration?.active}
 <div class="calibration-live" role="status"><span class="title">Calibration</span><strong>{calibrationInstruction(calibration)}</strong><span class="percent">{calibration.percent}%</span><button class="button secondary" onclick={stop} disabled={pending||!calibration.can_stop}>{calibration.can_stop?'Stop calibration':'Finishing…'}</button></div>
 {#if error}<div class="message error" role="alert">{error}</div>{/if}
{/if}
<style>
 .calibration-live{display:flex;align-items:center;gap:18px;padding:10px 14px;margin-bottom:16px;border:1px solid var(--accent-line);border-radius:8px;background:var(--accent-bg);color:var(--text);font-size:13px}.title{color:var(--muted)}strong{font-weight:500}.percent{margin-left:auto;color:var(--accent);font-variant-numeric:tabular-nums}.calibration-live .button{padding:7px 12px;font-size:12px}@media(max-width:650px){.calibration-live{flex-wrap:wrap;gap:10px}.title{display:none}.percent{margin-left:auto}}
</style>
