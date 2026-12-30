<script lang="ts">
 import Icon from './Icon.svelte';
 import {commandText,received,type DiagnosticReport} from './diagnostic-data';
 let {name,now,started,command,report,stop,watching=false,samples=0,scanning=false}:{
  name:string;now:number;started:number;command?:string;report?:DiagnosticReport;
  stop?:()=>void;watching?:boolean;samples?:number;scanning?:boolean;
 }=$props();
 const elapsed=$derived(Math.max(0,Math.floor((now-started)/1000)));
 const done=$derived(report?.reads.length??0);
 const replies=$derived(report?.reads.filter(received).length??0);
 const stage=$derived(commandText(command));
</script>

<div class="progress" aria-label="Read progress">
 <div class="status">
  <span class="dot"></span>
  <strong>{name}</strong>
  <span class="time">{elapsed}s</span>
 </div>
 <div class="details">
  {#if watching}
   <span role="status">{samples} {samples===1?'sample':'samples'}</span>
  {:else if report}
   <span role="status">{done} {done===1?'request':'requests'} completed<span class="received"> · {replies} received</span></span>
  {/if}
  <span class="stage">{stage}</span>
 </div>
 {#if stop}
  <button class="button stop" onclick={stop}><Icon name="stop" size={14}/>{watching?'Stop watch':scanning?'Cancel scan':'Cancel read'}</button>
 {/if}
</div>

<style>
 .progress,.status,.details{display:flex;align-items:center;gap:10px;min-width:0}
 .progress{flex:1;min-height:36px;color:var(--accent);font-size:13px;font-variant-numeric:tabular-nums}
 .status{gap:7px}
 .details{flex:1;color:var(--muted);font-size:12px}
 strong,.stage{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
 .details>span:first-child,.time{white-space:nowrap}
 .time{font-weight:550;min-width:3ch}
 .dot{flex:none;width:8px;height:8px;border-radius:50%;background:var(--accent);box-shadow:0 0 0 4px var(--accent-line)}
 .stage{min-width:0;color:var(--accent);margin-left:auto;font-weight:550}
 .button.stop{height:36px;padding-inline:13px}
 @media(max-width:950px){.received{display:none}}
 @media(max-width:760px){
  .progress{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:1px 10px}
  .details{font-size:11px;gap:6px;grid-area:2/1}
  .stage{margin-left:0}.button{grid-column:2;grid-row:1 / span 2}
 }
</style>
