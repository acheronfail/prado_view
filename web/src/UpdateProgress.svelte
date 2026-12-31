<script module lang="ts">
 export type UpdateProgress={
  phase:'download'|'verify'|'unpack'|'restart';
  received?:number;
  total?:number;
  seconds_left?:number;
 };
</script>

<script lang="ts">
 import {elapsedLabel} from './chartData';
 let {version,progress}:{version:string;progress?:UpdateProgress}=$props();
 const labels={download:'Downloading',verify:'Verifying download',unpack:'Unpacking update',restart:'Preparing to restart'};
 const stage=$derived(progress?labels[progress.phase]:'Starting download');
 const total=$derived(progress?.phase==='download'?progress.total:undefined);
 const received=$derived(progress?.received??0);
 const left=$derived(progress?.seconds_left);
 const mb=(bytes:number)=>(bytes/1_000_000).toFixed(1);
</script>

<section class="update-progress" aria-label="Software update">
 <div>
  <strong role="status">{stage} · Prado View {version}</strong>
  {#if total}
   <span>{mb(received)} of {mb(total)} MB</span>
   {#if left}<span>About {elapsedLabel(left)} left</span>{/if}
   <b>{Math.floor(received/total*100)}%</b>
  {/if}
 </div>
 {#if total}
  <progress aria-label="Download progress" max={total} value={received}></progress>
 {:else}
  <progress aria-label={stage}></progress>
 {/if}
</section>

<style>
 .update-progress{margin-top:12px;padding:12px 14px;border:1px solid var(--accent-line);border-radius:8px;background:var(--surface)}
 div{display:flex;flex-wrap:wrap;align-items:center;gap:4px 14px;font-size:13px;font-variant-numeric:tabular-nums}
 strong{margin-right:auto;color:var(--ink);font-weight:620}
 span{color:var(--muted)}
 b{min-width:4ch;text-align:right;color:var(--accent)}
 progress{display:block;margin-top:9px;width:100%;height:9px;accent-color:var(--accent)}
 progress[value]{appearance:none;border:0;background:var(--track);border-radius:6px;overflow:hidden}
 progress[value]::-webkit-progress-bar{background:var(--track)}
 progress[value]::-webkit-progress-value{background:var(--accent);border-radius:6px}
 progress[value]::-moz-progress-bar{background:var(--accent);border-radius:6px}
</style>
