<script lang="ts">
 import type {Snapshot} from './obd-connection.svelte';
 import {positions,requests,captureProblem,comparePosition,captureText} from './seat-comparison';
 let {read,disabled,busy,close}:{read:()=>Promise<Snapshot|undefined>;disabled:boolean;busy:boolean;close:()=>void}=$props();
 let samples=$state<Snapshot[]>([]);
 let problem=$state('');
 let copied=$state(false);
 let raw=$state<HTMLTextAreaElement>();
 const complete=$derived(samples.length===positions.length);
 async function capture(){
  if(disabled||complete)return;
  problem='';
  copied=false;
  const sample=await read();
  if(!sample)return;
  problem=captureProblem(samples,sample);
  if(!problem)samples.push(sample);
 }
 async function copy(){
  try{await navigator.clipboard.writeText(captureText(samples));copied=true;}
  catch{raw?.focus();raw?.select();}
 }
</script>
<section aria-labelledby="seat-title">
 <h3 id="seat-title">Compare seat positions</h3>
 <p>Keep the car parked and the buckle state unchanged. Move only the driver’s seat, then wait for it to stop before each read.</p>
 <div class="steps">
  {#each positions as position,i}
   <div class:current={i===samples.length} class:done={i<samples.length}>
    <strong>{i+1} · {position}</strong>
    <small>{samples[i]?.captured??(i===samples.length?'Next reading':'Waiting')}</small>
   </div>
  {/each}
 </div>
 {#if !complete}
  <p>Move the seat fully {samples.length===1?'backwards':'forwards'} within its normal travel.</p>
 {/if}
 <div class="actions">
  {#if !complete}
   <button class="button primary" disabled={disabled} onclick={capture}>Capture {positions[samples.length].toLowerCase()}</button>
  {/if}
  {#if samples.length}
   <button class="button secondary" disabled={disabled} onclick={()=>{samples=[];problem='';copied=false;}}>Start over</button>
  {/if}
  <button class="button secondary" disabled={busy} onclick={close}>Exit comparison</button>
 </div>
 {#if problem}<p role="alert">{problem}</p>{/if}
 {#if samples.length}
  <div class="results" aria-live="polite">
   <div class="row"><small>Read</small>{#each positions as position}<small>{position}</small>{/each}</div>
   {#each requests as id}
    <div class="row">
     <strong>{id}</strong>
     {#each samples as sample}
      {@const reply=sample.report.reads?.find(r=>r.request===id)}
      <code>{reply?.local_data?.join(' / ')||reply?.candidate_dtcs?.join(', ')||reply?.frames.join(' / ')}</code>
     {/each}
    </div>
    {#if complete}
     {#if id==='13'}
      {@const frames=samples.map(s=>s.report.reads?.[2].frames.join())}
      <small>Fault response · {new Set(frames).size===1?'Unchanged':'Changed'}</small>
     {:else}<small>{comparePosition(samples,id)}</small>{/if}
    {/if}
   {/each}
  </div>
  <p>These diagnostic replies may only describe faults. A matching pattern cannot confirm a seat signal, and unchanged data cannot diagnose a failed sensor.</p>
  <details>
   <summary>Raw frames</summary>
   <textarea aria-label="Seat comparison frames" bind:this={raw} readonly value={captureText(samples)} rows={samples.length*5}></textarea>
   <button class="button secondary" onclick={copy}>{copied?'Copied':'Copy frames'}</button>
  </details>
 {/if}
</section>
<style>
 section{border-top:1px solid #dce3ea;padding:18px 0;margin-top:12px}
 h3{font-size:18px;font-weight:650}
 p,small{color:#536577;line-height:1.55}
 p{margin-top:8px}
 .steps,.row{display:grid;gap:8px;grid-template-columns:repeat(3,minmax(0,1fr));margin-top:12px}
 .steps div{padding:10px;border-radius:8px;background:#f4f7fa;border:1px solid transparent}
 .steps small{display:block}
 .steps .current{border-color:#158167}
 .steps .done{background:#e7f6f0}
 .row{grid-template-columns:56px repeat(3,minmax(0,1fr));border-top:1px solid #e1e6eb;padding-top:10px}
 .actions{display:flex;gap:8px;flex-wrap:wrap;margin-top:12px}
 code,textarea{font:13px/1.55 monospace;user-select:text;overflow-wrap:anywhere}
 summary{cursor:pointer;margin-top:12px}
 textarea{display:block;padding:10px;margin:8px 0;width:100%;background:#f4f7fa}
 [role=alert]{color:#a12b32}
</style>
