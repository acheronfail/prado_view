<script lang="ts" module>
 export type CorrectionMap={rpm:number[];petrol_ms:number[];petrol_raw:number[];values:number[][];editable:boolean};
</script>
<script lang="ts">
 import {dark} from './appearance';
 import {onDestroy} from 'svelte';
 import {adjustCorrectionRegion,validCorrectionInput,type CorrectionOperation} from './correction-map';
 import {mapRegion,inMapRegion,type MapPoint} from './mapData';
 let {map,reference=null,disabled=false,onreview,onediting}:{map:CorrectionMap;reference?:CorrectionMap|null;disabled?:boolean;onreview:(values:Record<string,number>)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let display=$state<'values'|'before'|'difference'>('values'),editing=$state(false),draftValues=$state<number[][]|null>(null);
 let anchor=$state<MapPoint|null>(null),extent=$state<MapPoint|null>(null),dragging=$state(false),dragMoved=false,operation=$state<CorrectionOperation>('add'),amount=$state<number|undefined>(1);
 let previous:CorrectionMap|undefined;
 $effect(()=>{if(map!==previous){previous=map;editing=false;draftValues=null;anchor=null;extent=null;display='values';}});
 $effect(()=>onediting(editing));onDestroy(()=>onediting(false));
 const compatible=$derived(!!reference&&map.rpm.length===reference.rpm.length&&map.petrol_raw.length===reference.petrol_raw.length&&map.rpm.every((n,i)=>n===reference!.rpm[i])&&map.petrol_raw.every((n,i)=>n===reference!.petrol_raw[i]));
 const shown=$derived(display==='before'&&reference?reference:map);
 const changes=$derived(compatible?map.values.flatMap((row,r)=>row.filter((n,c)=>n!==reference!.values[r][c])).length:0);
 const mode=$derived(display==='difference'&&!compatible?'values':display);
 const region=$derived(anchor&&extent?mapRegion(anchor,extent):null);
 const selectionCount=$derived(region?(region.bottom-region.top+1)*(region.right-region.left+1):0);
 const staged=$derived(Object.fromEntries((draftValues??map.values).flatMap((row,r)=>row.flatMap((n,c)=>n!==map.values[r][c]?[[`${r}:${c}`,n]]:[]))));
 const stagedCount=$derived(Object.keys(staged).length);
 function value(r:number,c:number){return editing&&draftValues?draftValues[r][c]:mode==='difference'?map.values[r][c]-reference!.values[r][c]:shown.values[r][c];}
 function colour(n:number){
  if(!n)return 'var(--inset)';
  const amount=Math.min(Math.abs(n),50);
  const lightness=$dark?15+amount*.26:97-amount*.44;
  return `hsl(${n<0?'208 55%':'32 65%'} ${lightness}%)`;
 }
 function start(){editing=true;display='values';draftValues=map.values.map(row=>[...row]);anchor={row:0,column:0};extent={...anchor};operation='add';amount=1;}
 function cancel(){editing=false;draftValues=null;anchor=null;extent=null;}
 function choose(r:number,c:number,extend=false){if(!extend||!anchor)anchor={row:r,column:c};extent={row:r,column:c};}
 function pointerStart(e:PointerEvent,r:number,c:number){if(e.button!==0||e.pointerType==='touch')return;dragMoved=false;dragging=true;choose(r,c,e.shiftKey);}
 function pointerEnter(r:number,c:number){if(dragging){dragMoved=true;extent={row:r,column:c};}}
 function clickCell(e:MouseEvent,r:number,c:number){if(dragMoved&&e.detail>0){dragMoved=false;return;}choose(r,c,e.shiftKey);}
 function selectAll(){anchor={row:0,column:0};extent={row:11,column:5};}
 function apply(){if(anchor&&extent&&draftValues&&validCorrectionInput(amount))draftValues=adjustCorrectionRegion(draftValues,anchor,extent,operation,amount);}
 async function review(){if(stagedCount&&await onreview(staged))cancel();}
</script>
<svelte:window onpointerup={()=>dragging=false} onblur={()=>dragging=false}/>
<section class="correction-map" aria-label="Correction map">
 <header><h2>Correction map</h2><div class="actions">{#if reference&&!editing}<div class="view-switch" aria-label="Correction map comparison"><button class:chosen={mode==='before'} onclick={()=>display='before'}>Before</button><button class:chosen={mode==='values'} onclick={()=>display='values'}>After</button>{#if compatible}<button class:chosen={mode==='difference'} onclick={()=>display='difference'}>Changes{changes?` (${changes})`:''}</button>{/if}</div>{/if}{#if !editing&&map.editable}<button class="edit-control" aria-label="Edit correction map" onclick={start} {disabled}>Edit</button>{/if}</div></header>
 {#if reference&&!compatible}<p>The maps have different axes.</p>{/if}
 {#if editing}<div class="selection-tools"><div class="selection"><span>{selectionCount} {selectionCount===1?'cell selected':'cells selected'}</span><button class="text-button" onclick={selectAll} {disabled}>Select all</button></div><div class="adjustment"><label for="correction-operation" class="sr-only">Correction operation</label><select id="correction-operation" bind:value={operation} {disabled}><option value="set">Set to</option><option value="add">Add</option><option value="percent">Change by %</option></select><input aria-label="Correction adjustment" type="number" step="1" bind:value={amount} aria-invalid={!validCorrectionInput(amount)} {disabled}/><button class="button secondary" onclick={apply} disabled={disabled||!validCorrectionInput(amount)||!selectionCount}>Apply to selection</button></div></div>{/if}
 <div class="map-scroll"><table><caption class="sr-only">Signed correction values by petrol injection time and engine speed</caption><thead><tr><th scope="col">ms / rpm</th>{#each shown.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody>{#each shown.values as row,r}<tr><th scope="row">{shown.petrol_ms[r].toFixed(2)}</th>{#each row as _,c}<td>{#if editing}<button class:selected={inMapRegion({row:r,column:c},anchor,extent)} class:edited={draftValues?.[r][c]!==map.values[r][c]} style:background={colour(value(r,c))} title={`${shown.petrol_ms[r].toFixed(2)} ms, ${shown.rpm[c]} rpm, correction ${value(r,c)}`} aria-label={`${shown.petrol_ms[r].toFixed(2)} ms, ${shown.rpm[c]} rpm, correction ${value(r,c)}`} aria-pressed={inMapRegion({row:r,column:c},anchor,extent)} onpointerdown={e=>pointerStart(e,r,c)} onpointerenter={()=>pointerEnter(r,c)} onclick={e=>clickCell(e,r,c)} {disabled}>{value(r,c)>0?'+':''}{value(r,c)}</button>{:else}<span class="value" style:background={colour(value(r,c))} title={`${shown.petrol_ms[r].toFixed(2)} ms, ${shown.rpm[c]} rpm, ${mode==='difference'?'change':'correction'} ${value(r,c)}`}>{value(r,c)>0?'+':''}{value(r,c)}</span>{/if}</td>{/each}</tr>{/each}</tbody></table></div>
 {#if editing}<div class="edit-footer"><span>Drag or Shift-click to select cells. Results: −50 to 50.</span><div class="actions"><span>{stagedCount} {stagedCount===1?'cell changed':'cells changed'}</span><button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!stagedCount}>Review changes</button></div></div>{/if}
</section>
<style>
 .correction-map{background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:20px;margin-top:18px}header,.actions,.selection-tools,.selection,.adjustment,.edit-footer{display:flex;align-items:center;gap:12px}header,.selection-tools,.edit-footer{justify-content:space-between}header{margin-bottom:12px}h2{font-size:15px;font-weight:650;margin:0}.actions .button,.adjustment .button{height:34px;font-size:12px;padding:0 12px}.selection-tools{margin:16px 0 10px;flex-wrap:wrap;font-size:12px;color:var(--muted)}.adjustment{gap:8px}.adjustment input,.adjustment select{font:inherit;color:var(--text);border:1px solid var(--control-line);border-radius:5px;background:var(--surface);height:34px;padding:6px 8px}.adjustment input{width:90px}.adjustment input[aria-invalid="true"]{border-color:var(--danger)}.text-button{font:inherit;color:var(--accent);background:none;border:0;padding:4px;cursor:pointer}.edit-footer{gap:10px;margin-bottom:16px;flex-wrap:wrap}.edit-footer>span,.actions>span{font-size:11px;color:var(--subtle)}.view-switch{display:flex;border:1px solid var(--line);border-radius:5px;padding:2px;gap:2px}.view-switch button{border:0;background:transparent;border-radius:3px;color:var(--subtle);font:inherit;font-size:11px;padding:6px 10px;cursor:pointer}.view-switch button.chosen{background:var(--accent-bg);color:var(--accent)}.view-switch button:focus-visible{outline:2px solid var(--accent)}.map-scroll{overflow:auto;padding:3px}table{width:100%;border-collapse:separate;border-spacing:3px;table-layout:fixed;min-width:420px;font-variant-numeric:tabular-nums}th{font-size:11px;color:var(--subtle);font-weight:500;text-align:center;padding:7px 2px}th:first-child{width:65px;text-align:left}td{padding:0}td button,.value{font:inherit;font-size:12px;font-weight:550;color:var(--text);text-align:center;height:33px;border-radius:3px;width:100%;border:1px solid transparent}.value{display:flex;align-items:center;justify-content:center}td button{cursor:pointer;user-select:none}td button.selected{outline:2px solid var(--info);outline-offset:0}td button.edited{border-bottom:3px solid var(--warning)}td button:focus-visible{outline:2px solid var(--accent)}button:disabled,input:disabled,select:disabled{opacity:.5;cursor:default}p{font-size:12px;color:var(--warning);margin:0 0 14px}@media(max-width:800px){header,.edit-footer{flex-wrap:wrap}.edit-footer .actions{margin-left:auto}}@media(max-width:600px){.correction-map{padding:14px}.actions{margin-left:auto}.adjustment{flex-wrap:wrap}.adjustment .button{margin-left:auto}}
</style>
