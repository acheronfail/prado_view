<script lang="ts" module>
 export type CorrectionMap={rpm:number[];petrol_ms:number[];petrol_raw:number[];values:number[][]};
</script>
<script lang="ts">
 let {map,reference=null}:{map:CorrectionMap;reference?:CorrectionMap|null}=$props();
 let display=$state<'values'|'before'|'difference'>('values');
 const compatible=$derived(!!reference&&map.rpm.length===reference.rpm.length&&map.petrol_raw.length===reference.petrol_raw.length&&map.rpm.every((n,i)=>n===reference!.rpm[i])&&map.petrol_raw.every((n,i)=>n===reference!.petrol_raw[i]));
 const shown=$derived(display==='before'&&reference?reference:map);
 const changes=$derived(compatible?map.values.flatMap((row,r)=>row.filter((n,c)=>n!==reference!.values[r][c])).length:0);
 const mode=$derived(display==='difference'&&!compatible?'values':display);
 function value(r:number,c:number){return mode==='difference'?map.values[r][c]-reference!.values[r][c]:shown.values[r][c];}
 function colour(n:number){return n<0?`hsl(208 55% ${97-Math.min(Math.abs(n),50)*.44}%)`:n>0?`hsl(32 65% ${97-Math.min(n,50)*.44}%)`:'#f3f6f7';}
</script>
<section class="correction-map" aria-label="Correction map">
 <header><div class="title"><h2>Correction map</h2><span>Read-only</span></div>{#if reference}<div class="view-switch" aria-label="Correction map comparison"><button class:chosen={mode==='before'} onclick={()=>display='before'}>Before</button><button class:chosen={mode==='values'} onclick={()=>display='values'}>After</button>{#if compatible}<button class:chosen={mode==='difference'} onclick={()=>display='difference'}>Changes{changes?` (${changes})`:''}</button>{/if}</div>{/if}</header>
 {#if reference&&!compatible}<p>The maps have different axes.</p>{/if}
 <div class="map-scroll"><table><caption class="sr-only">Signed correction values by petrol injection time and engine speed</caption><thead><tr><th scope="col">ms / rpm</th>{#each shown.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody>{#each shown.values as row,r}<tr><th scope="row">{shown.petrol_ms[r].toFixed(2)}</th>{#each row as _,c}<td style:background={colour(value(r,c))} title={`${shown.petrol_ms[r].toFixed(2)} ms, ${shown.rpm[c]} rpm, ${mode==='difference'?'change':'correction'} ${value(r,c)}`}>{value(r,c)>0?'+':''}{value(r,c)}</td>{/each}</tr>{/each}</tbody></table></div>
</section>
<style>
 .correction-map{background:white;border:1px solid #e0e6eb;border-radius:9px;padding:20px;margin-top:18px}header{display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:12px}.title{display:flex;align-items:center;gap:12px}h2{font-size:15px;font-weight:650;margin:0}.title span{font-size:11px;color:#788690;background:#f3f6f7;border-radius:4px;padding:4px 7px}.view-switch{display:flex;border:1px solid #dce3e8;border-radius:5px;padding:2px;gap:2px}.view-switch button{border:0;background:transparent;border-radius:3px;color:#71808d;font:inherit;font-size:11px;padding:6px 10px;cursor:pointer}.view-switch button.chosen{background:#eaf5f1;color:#28755e}.view-switch button:focus-visible{outline:2px solid #287b65}.map-scroll{overflow:auto;padding:3px}table{width:100%;border-collapse:separate;border-spacing:3px;table-layout:fixed;min-width:420px;font-variant-numeric:tabular-nums}th{font-size:11px;color:#71808d;font-weight:500;text-align:center;padding:7px 2px}th:first-child{width:65px;text-align:left}td{font-size:12px;font-weight:550;color:#334d49;text-align:center;height:33px;border-radius:3px}p{font-size:12px;color:#8c6529;margin:0 0 14px}@media(max-width:600px){.correction-map{padding:14px}header{flex-wrap:wrap}.view-switch{margin-left:auto}}
</style>
