<script lang="ts">
 import {dark} from './appearance';
 import {onMount} from 'svelte';
 import type {Sample} from './types';
 import {operatingCell,sameMapAxes,mapChanges,inMapRegion,mapRegion,stepMapRegion,type CalibrationMap,type MapEdit} from './mapData';
 let {map,reference=null,sample,disabled=false,onreview,onediting,onreset}:{map:CalibrationMap;reference?:CalibrationMap|null;sample?:Sample;disabled?:boolean;onreview:(edits:MapEdit[])=>Promise<boolean>;onediting?:(editing:boolean)=>void;onreset?:()=>Promise<boolean>}=$props();
 let editing=$state(false),edits=$state<Record<string,MapEdit>>({}),selected=$state<{row:number;column:number}|null>(null),entryValue=$state<number|null>(null),display=$state<'values'|'difference'|'before'>('values'),now=$state(Date.now());
 let anchor=$state<{row:number;column:number}|null>(null),extent=$state<{row:number;column:number}|null>(null),dragging=$state(false),dragMoved=false,step=$state<number|undefined>(1),underflow=$state(0);
 let previous:CalibrationMap|undefined;
 $effect(()=>{if(map!==previous){previous=map;editing=false;edits={};selected=null;anchor=null;extent=null;entryValue=null;underflow=0;display='values';}});
 onMount(()=>{const timer=setInterval(()=>now=Date.now(),1000);return()=>{clearInterval(timer);onediting?.(false);};});
 $effect(()=>onediting?.(editing));
 const compatible=$derived(!!reference&&sameMapAxes(reference,map));
 const shown=$derived(display==='before'&&reference?reference:map);
 const point=$derived(display==='before'?null:operatingCell(map,sample,now));
 const changed=$derived(reference&&compatible?mapChanges(reference,map).length:0);
 const draft=$derived(Object.values(edits));
 const region=$derived(anchor&&extent?mapRegion(anchor,extent):null);
 const selectionCount=$derived(region?(region.bottom-region.top+1)*(region.right-region.left+1):0);
 const validStep=$derived(step!==undefined&&Number.isInteger(step)&&step>=1&&step<=254);
 const valid=$derived(entryValue===null?selected===null:Number.isInteger(entryValue)&&entryValue>=0&&entryValue<=255);
 const flat=$derived(shown.values.flat());
 const min=$derived(Math.min(...flat)),max=$derived(Math.max(...flat));
 function key(row:number,column:number){return `${row}:${column}`;}
 function cellValue(row:number,column:number){return edits[key(row,column)]?.value??shown.values[row][column];}
 function choose(row:number,column:number,extend=false){selected={row,column};if(!extend||!anchor)anchor={row,column};extent={row,column};entryValue=cellValue(row,column);underflow=0;}
 function pointerStart(event:PointerEvent,row:number,column:number){if(!editing||event.button!==0||event.pointerType==='touch')return;dragMoved=false;dragging=true;choose(row,column,event.shiftKey);}
 function pointerEnter(row:number,column:number){if(dragging){dragMoved=true;extent={row,column};selected={row,column};entryValue=cellValue(row,column);}}
 function selectCell(event:MouseEvent,row:number,column:number){if(dragMoved&&event.detail>0){dragMoved=false;return;}choose(row,column,editing&&event.shiftKey);}
 function selectAll(){anchor={row:0,column:0};extent={row:map.values.length-1,column:map.rpm.length-1};selected={...anchor};entryValue=cellValue(0,0);underflow=0;}
 function adjust(up:boolean){if(!anchor||!extent||!validStep||step===undefined||!valid)return;
  const values=map.values.map((row,r)=>row.map((_,c)=>cellValue(r,c))),result=stepMapRegion(values,anchor,extent,step,up),next={...edits};
  for(const edit of result.edits){const id=key(edit.row,edit.column);if(edit.value===map.values[edit.row][edit.column])delete next[id];else next[id]=edit;}
  edits=next;underflow=result.underflow;if(selected)entryValue=cellValue(selected.row,selected.column);
 }
 function setValue(text:string){
  if(!selected)return;entryValue=text===''?null:Number(text);
  if(entryValue===null||!Number.isInteger(entryValue)||entryValue<0||entryValue>255)return;
  underflow=0;const next={...edits},id=key(selected.row,selected.column);
  if(entryValue===map.values[selected.row][selected.column])delete next[id];else next[id]={...selected,value:entryValue};edits=next;
 }
 function cancel(){editing=false;edits={};selected=null;anchor=null;extent=null;entryValue=null;underflow=0;}
 function start(){editing=true;display='values';choose(point?.row??0,point?.column??0);}
 async function review(){if(!draft.length||!valid)return;if(await onreview(draft))cancel();}
 function difference(row:number,column:number){return reference&&compatible?cellValue(row,column)-reference.values[row][column]:0;}
 function background(row:number,column:number){
  if(display==='difference'){const d=difference(row,column);return d>0?'var(--warning-bg)':d<0?'var(--info-bg)':'var(--inset)';}
  const proportion=max===min?0.4:(cellValue(row,column)-min)/(max-min);return `hsl(165 29% ${$dark?14+proportion*16:97-proportion*21}%)`;
 }
 function label(row:number,column:number){return `${shown.petrol_ms[row].toFixed(2)} ms, ${shown.rpm[column]} rpm, K ${cellValue(row,column)}`;}
</script>
<svelte:window onpointerup={()=>dragging=false} onblur={()=>dragging=false}/>
<section class="map-panel" aria-label="Calibration map">
 <header><div><h2>Calibration map</h2></div><div class="map-actions">
  {#if reference&&!editing}<div class="view-switch" aria-label="Map comparison view"><button class:chosen={display==='before'} onclick={()=>{display='before';selected=null;}}>Before</button><button class:chosen={display==='values'} onclick={()=>{display='values';selected=null;}}>After</button>{#if compatible}<button class:chosen={display==='difference'} onclick={()=>{display='difference';selected=null;}}>Changes{changed?` (${changed})`:''}</button>{/if}</div>{/if}
  {#if !editing&&onreset}<button class="reset-button" onclick={()=>onreset?.()} {disabled}>Reset map</button>{/if}
  {#if !editing&&map.editable}<button class="edit-control" aria-label="Edit calibration map" onclick={start} disabled={disabled}>Edit</button>{/if}
 </div></header>
 {#if reference&&!compatible}<p class="map-note">The maps have different axes.</p>{/if}
 {#if editing}<div class="region-tools"><div class="region-selection"><span>{selectionCount} {selectionCount===1?'cell selected':'cells selected'}</span><button class="select-all" onclick={selectAll} {disabled}>Select all</button></div><div class="step-tools"><label>Step <input type="number" min="1" max="254" step="1" bind:value={step} aria-label="Map adjustment step" aria-invalid={!validStep} {disabled}/></label><button class="button secondary" onclick={()=>adjust(false)} disabled={disabled||!validStep||!valid} aria-label="Decrease selected K values">−</button><button class="button secondary" onclick={()=>adjust(true)} disabled={disabled||!validStep||!valid} aria-label="Increase selected K values">+</button></div></div><p class="selection-hint">Drag across cells or Shift-click to select a region.</p>{#if underflow}<p class="map-note" role="status">{underflow} {underflow===1?'value below zero stores':'values below zero store'} 255, as in AEB.</p>{/if}{/if}

 <div class="map-scroll"><table><caption class="sr-only">K correction values by petrol injection time and engine speed</caption><thead><tr><th scope="col">ms / rpm</th>{#each shown.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody>
 {#each shown.values as row,r}<tr><th scope="row">{shown.petrol_ms[r].toFixed(2)}</th>{#each row as _,c}<td><button class:operating={point?.row===r&&point?.column===c} class:selected={editing?inMapRegion({row:r,column:c},anchor,extent):selected?.row===r&&selected?.column===c} class:edited={!!edits[key(r,c)]} style:background={background(r,c)} title={label(r,c)} aria-label={label(r,c)} aria-pressed={editing?inMapRegion({row:r,column:c},anchor,extent):selected?.row===r&&selected?.column===c} onpointerdown={event=>pointerStart(event,r,c)} onpointerenter={()=>pointerEnter(r,c)} onclick={event=>selectCell(event,r,c)} disabled={disabled}>{#if display==='difference'}{difference(r,c)>0?'+':''}{difference(r,c)}{:else}{cellValue(r,c)}{/if}{#if point?.row===r&&point?.column===c}<i aria-label="Live operating cell"></i>{/if}</button></td>{/each}</tr>{/each}
 </tbody></table></div>

 {#if editing||selected||point} <footer>
  <div class="map-status">{#if selected}<span>{#if editing&&selectionCount>1&&region}{shown.petrol_ms[region.top].toFixed(2)}–{shown.petrol_ms[region.bottom].toFixed(2)} ms <b>·</b> {shown.rpm[region.left]}–{shown.rpm[region.right]} rpm{:else}{shown.petrol_ms[selected.row].toFixed(2)} ms <b>·</b> {shown.rpm[selected.column]} rpm{/if}</span>{:else if point&&sample}<span class="live-point"><i></i>Live <b>·</b> {sample.rpm} rpm <b>·</b> {sample.petrol_ms?.toFixed(2)} ms</span>{/if}
   {#if selected&&editing&&selectionCount===1}<label>K value <input type="number" min="0" max="255" step="1" value={entryValue??''} oninput={e=>setValue(e.currentTarget.value)} aria-label="Selected cell K value" disabled={disabled}/></label>{:else if selected&&!editing}<strong>K {cellValue(selected.row,selected.column)}</strong>{/if}
  </div>
  {#if editing}<div class="map-edit-actions"><span>{draft.length} {draft.length===1?'cell changed':'cells changed'}</span><button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!draft.length||!valid}>Review changes</button></div>{/if}
 </footer>{/if}
</section>
<style>
 .region-tools,.region-selection,.step-tools{display:flex;align-items:center;gap:12px}.region-tools{justify-content:space-between;margin:14px 0 8px;font-size:12px;color:var(--muted);flex-wrap:wrap}.step-tools{gap:6px}.step-tools label{display:flex;align-items:center;gap:7px}.step-tools input{font:inherit;width:65px;padding:7px;border:1px solid var(--control-line);border-radius:5px}.step-tools input[aria-invalid="true"]{border-color:var(--danger)}.step-tools .button{height:32px;padding:0 12px}.select-all{font:inherit;color:var(--accent);background:none;border:0;cursor:pointer}.selection-hint{font-size:11px;color:var(--subtle);margin:0 0 14px}td button{user-select:none}
 .reset-button{font:inherit;font-size:12px;color:var(--muted);background:none;border:0;padding:8px;cursor:pointer}.reset-button:disabled{opacity:.5;cursor:default}
 .map-panel{background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:20px;margin-top:18px}.map-panel header{display:flex;justify-content:space-between;align-items:center;gap:18px;margin-bottom:12px}h2{font-size:15px;font-weight:650;margin:0 0 6px}.map-actions,.map-edit-actions{display:flex;align-items:center;gap:10px}.map-edit-actions .button{height:34px;font-size:12px;padding:0 12px}.map-scroll{overflow:auto;padding:3px}table{width:100%;border-collapse:separate;border-spacing:3px;table-layout:fixed;min-width:650px;font-variant-numeric:tabular-nums}th{font-size:11px;color:var(--subtle);font-weight:500;text-align:center;padding:7px 2px}th:first-child{width:65px;text-align:left}td{padding:0}td button{font:inherit;font-size:12px;font-weight:550;color:var(--text);position:relative;width:100%;height:33px;border:1px solid transparent;border-radius:3px;cursor:pointer;transition:background .12s}td button:hover{border-color:var(--accent)}td button:focus-visible{outline:2px solid var(--accent);outline-offset:1px}td button.operating{box-shadow:inset 0 0 0 2px var(--accent)}td button.selected{outline:2px solid var(--info);outline-offset:0}td button.edited{border-bottom:3px solid var(--warning)}td button i{position:absolute;right:4px;top:4px;width:4px;height:4px;border-radius:50%;background:var(--accent)}footer{display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:38px;margin-top:0;margin-bottom:12px}.map-status{display:flex;align-items:center;gap:14px;font-size:12px;color:var(--muted)}.map-status b{color:var(--subtle);font-weight:400;margin:0 5px}.map-status strong{font-weight:600;color:var(--text)}.map-status label{display:flex;align-items:center;gap:8px}.map-status input{font:inherit;color:var(--ink);border:1px solid var(--control-line);border-radius:5px;background:var(--surface);padding:6px 8px;height:34px;width:80px}.live-point{display:flex;align-items:center}.live-point i{width:6px;height:6px;border-radius:50%;background:var(--accent);margin-right:7px}.map-edit-actions>span{color:var(--subtle);font-size:11px}.view-switch{display:flex;border:1px solid var(--line);border-radius:5px;padding:2px;gap:2px}.view-switch button{border:0;background:transparent;border-radius:3px;color:var(--subtle);font:inherit;font-size:11px;padding:6px 10px;cursor:pointer}.view-switch button.chosen{background:var(--accent-bg);color:var(--accent)}.map-note{font-size:12px;color:var(--warning);margin:0 0 14px}
 @media(max-width:800px){.map-panel{padding:14px}.map-panel header,footer{flex-wrap:wrap}.map-actions{margin-left:auto}.map-edit-actions{margin-left:auto}.map-scroll{margin:0 -4px}}
</style>
