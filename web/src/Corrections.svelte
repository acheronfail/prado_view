<script lang="ts">
 import {railPressureStored} from './rail-pressure';
 import {storedPressure,validPressureAxes,pressureAxisEdits} from './pressure-axis';
 import {temperatureAxisChoice,validTemperatureAxes,temperatureAxisEdits,type TemperatureAxisValue} from './temperature-axis';
 export type CorrectionPoint={index:number;x?:number;label:string;value:number};
 export type CorrectionCurve={kind:string;title:string;unit:string;step:number;min:number;max:number;points:CorrectionPoint[];axis_values?:TemperatureAxisValue[];value_unit?:string};
 export type CorrectionEdit={index:number;value:number};
 export type PressureAxisEdit={index:number;mbar:number};
 export type TemperatureAxisEdit={index:number;celsius:number};
 let {curves,reference=[],disabled=false,onreview,onediting}:{curves:CorrectionCurve[];reference?:CorrectionCurve[];disabled?:boolean;onreview:(kind:string,edits:CorrectionEdit[],axes:PressureAxisEdit[],temperatureAxes:TemperatureAxisEdit[])=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let selected=$state('gas_pressure'),version=$state<'before'|'after'>('after'),editing=$state(false),values=$state<Record<number,number|undefined>>({}),axes=$state<Record<number,number|undefined>>({});
 const current=$derived(curves.find(c=>c.kind===selected)??curves[0]);
 const before=$derived(reference.find(c=>c.kind===current?.kind));
 const viewingBefore=$derived(version==='before'&&!!before);
 const curve=$derived(viewingBefore?before!:current);
 const edits=$derived(current?.points.filter(p=>values[p.index]!==p.value&&(current.kind!=='rail_pressure'||railPressureStored(values[p.index])!==p.value)).map(p=>({index:p.index,value:values[p.index] as number}))??[]);
 const axisEdits=$derived(current?.kind==='gas_pressure'?pressureAxisEdits(current.points,axes):[]);
 const temperatureEdits=$derived(current?.axis_values?temperatureAxisEdits(current.points,current.axis_values,axes):[]);
 const axisValid=$derived(!current|| (current.kind==='gas_pressure'?validPressureAxes(current.points,axes):!current.axis_values||validTemperatureAxes(current.points,current.axis_values,axes)));
 const valid=$derived(axisValid&&!!current&&current.points.every(p=>{const n=values[p.index];return n===p.value||(n!==undefined&&Number.isFinite(n)&&n>=current.min&&n<=current.max&&(current.step!==1||Number.isInteger(n)));}));
 function plottedAxis(p:CorrectionPoint):number|undefined {
  if(!editing||p.x===undefined||axes[p.index]===undefined||axes[p.index]===p.x)return p.x;
  if(current?.kind==='gas_pressure')return storedPressure(axes[p.index]!);
  return temperatureAxisChoice(current?.points??[],current?.axis_values??[],p.index,axes[p.index])??p.x;
 }
 const points=$derived(curve?.points.filter(p=>p.x!==undefined).map(p=>({...p,x:plottedAxis(p),label:editing?`${plottedAxis(p)!.toFixed(curve.kind==='gas_pressure'?3:0)} ${curve.unit}`:p.label,value:editing&&values[p.index]!==undefined?(curve.kind==='rail_pressure'&&values[p.index]!==p.value?railPressureStored(values[p.index])??p.value:values[p.index]!):p.value}))??[]);
 const over=$derived(curve?.points.find(p=>p.x===undefined));
 const overValue=$derived(over?(editing&&values[over.index]!==undefined?values[over.index]!:over.value):undefined);
 const minX=$derived(points[0]?.x??0),maxX=$derived(points[points.length-1]?.x??1);
 const overLabel=$derived(editing&&over?`Over ${maxX.toFixed(0)} °C`:over?.label);
 const minY=$derived(Math.min(0,...points.map(p=>p.value),...(overValue===undefined?[]:[overValue]))),maxY=$derived(Math.max(0,...points.map(p=>p.value),...(overValue===undefined?[]:[overValue])));
 const x=(n:number)=>42+(n-minX)/(maxX-minX||1)*(over?432:496);
 const y=(n:number)=>20+(maxY-n)/(maxY-minY||1)*168;
 const line=$derived(points.map(p=>`${x(p.x!)},${y(p.value)}`).join(' '));
 const valueUnit=$derived(curve?.value_unit??'%');
 const valueSuffix=$derived(valueUnit==='%'?'%':` ${valueUnit}`);
 const format=(n:number)=>n.toFixed(valueUnit==='bar'?3:curve?.step===1?0:2);
 function edit(){if(!current)return;version='after';values=Object.fromEntries(current.points.map(p=>[p.index,p.value]));axes=Object.fromEntries(current.points.map(p=>[p.index,p.x]));editing=true;onediting(true);}
 function cancel(){editing=false;values={};axes={};onediting(false);}
 async function review(){if(current&&valid&&(edits.length||axisEdits.length||temperatureEdits.length)&&await onreview(current.kind,edits,axisEdits,temperatureEdits))cancel();}
</script>
<div class="corrections">
 <header><div class="curve-tabs" aria-label="Correction table">{#each curves as c}<button class:chosen={current?.kind===c.kind} onclick={()=>{selected=c.kind;version='after';}} disabled={editing||disabled}>{c.title}</button>{/each}</div></header>
 {#if curve}
  <div class="tools"><h2>{curve.title}{valueUnit==='%'?' correction':''}</h2><div class="actions">
   {#if before&&!editing}<div class="versions" aria-label="Correction comparison"><button class:chosen={version==='before'} onclick={()=>version='before'}>Before</button><button class:chosen={version==='after'} onclick={()=>version='after'}>After</button></div>{/if}
   {#if !editing}<button class="edit-control" aria-label={'Edit '+curve.title.toLowerCase()} onclick={edit} disabled={disabled||viewingBefore}>Edit</button>{/if}
  </div></div>
  <div class="curve-layout">
   <svg viewBox="0 0 580 232" role="img" aria-label={`${curve.title} curve, ${valueUnit==='%'?'percent':valueUnit}`}>
    <line x1="42" x2="538" y1={y(0)} y2={y(0)} stroke="var(--line)"/>
    <polyline points={line} fill="none" stroke={viewingBefore?'var(--subtle)':'var(--accent)'} stroke-width="2"/>
    {#each points as p}<circle cx={x(p.x!)} cy={y(p.value)} r="3.5" fill={viewingBefore?'var(--subtle)':'var(--accent)'}><title>{p.label}: {format(p.value)}{valueSuffix}</title></circle>{/each}
    {#if over&&overValue!==undefined&&points.length}<path d={`M ${x(maxX)} ${y(points[points.length-1].value)} V ${y(overValue)} H 538`} fill="none" stroke={viewingBefore?'var(--subtle)':'var(--accent)'} stroke-width="2" stroke-dasharray="4 3"/><circle cx="538" cy={y(overValue)} r="3.5" fill={viewingBefore?'var(--subtle)':'var(--accent)'}><title>{overLabel}: {format(overValue)}{valueSuffix}</title></circle><text x="538" y="218" text-anchor="end">Over</text>{/if}
    <text x="42" y="218">{points[0]?.label??''}</text><text x={x(maxX)} y="218" text-anchor="end">{points[points.length-1]?.label??''}</text>
    <text x="42" y="12">{format(maxY)}{valueSuffix}</text><text x="42" y="204">{format(minY)}{valueSuffix}</text>
   </svg>
   <table><thead><tr><th>{curve.unit==='bar'?'Pressure · bar':curve.unit==='ms'?'Petrol injection · ms':'Temperature · °C'}</th><th>{valueUnit==='%'?'Correction · %':'Pressure · bar'}</th></tr></thead><tbody>{#each curve.points as p}<tr class:changed={editing&&(values[p.index]!==p.value||(p.x!==undefined&&axes[p.index]!==p.x))}><th>{#if editing&&curve.kind==='gas_pressure'}<input type="number" min="0.001" max="65.535" step="0.001" bind:value={axes[p.index]} aria-label={`Pressure point ${p.index+1} · bar`} disabled={disabled}/>{#if axes[p.index]!==undefined&&axes[p.index]!==p.x&&storedPressure(axes[p.index]!)!==axes[p.index]}<small>Stores {storedPressure(axes[p.index]!).toFixed(3)}</small>{/if}{:else if editing&&curve.axis_values&&p.x!==undefined}{@const stored=temperatureAxisChoice(curve.points,curve.axis_values,p.index,axes[p.index])}<input type="number" min={curve.axis_values[0]?.value} max={curve.axis_values[curve.axis_values.length-1]?.value} step="1" bind:value={axes[p.index]} aria-label={`Temperature point ${p.index} · °C`} aria-invalid={temperatureAxisChoice(curve.points,curve.axis_values,p.index,axes[p.index])===undefined} disabled={disabled}/>{#if stored!==undefined&&stored!==axes[p.index]}<small>Stores {stored} °C</small>{/if}{:else}{p.x===undefined?overLabel:p.label}{/if}</th><td>{#if editing}{@const stored=curve.kind==='rail_pressure'?(values[p.index]===p.value?p.value:railPressureStored(values[p.index])):undefined}<input type="number" min={curve.min} max={curve.max} step={curve.step} bind:value={values[p.index]} aria-label={`${p.x===undefined?overLabel:p.label} ${valueUnit==='%'?'correction':'pressure threshold'}`} disabled={disabled}/>{#if stored!==undefined&&stored!==values[p.index]}<small>Stores {stored.toFixed(3)} bar</small>{/if}{:else}{format(p.value)}{/if}</td></tr>{/each}</tbody></table>
  </div>
 {#if editing}<div class="editor-footer"><button class="button secondary" onclick={cancel} disabled={disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!valid||(!edits.length&&!axisEdits.length&&!temperatureEdits.length)}>Review changes</button></div>{/if}
 {:else}<p class="empty">No correction tables are available in this configuration.</p>{/if}
</div>
<style>
 .corrections{background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:20px;margin-bottom:20px}.curve-tabs{display:flex;gap:6px;flex-wrap:wrap}.curve-tabs button,.versions button{font:inherit;font-size:12px;color:var(--subtle);background:transparent;border:1px solid transparent;border-radius:5px;padding:8px 10px;cursor:pointer}.curve-tabs button.chosen{color:var(--accent);background:var(--accent-bg)}.tools{display:flex;justify-content:space-between;align-items:center;gap:12px;margin:24px 0 18px;flex-wrap:wrap}h2{font-size:14px;font-weight:650;margin:0}.actions{display:flex;align-items:center;gap:8px}.versions{display:flex;border:1px solid var(--line);border-radius:6px;padding:2px}.versions button{padding:6px 10px}.versions button.chosen{background:var(--accent-bg);color:var(--accent)}.curve-layout{display:grid;grid-template-columns:minmax(0,1.2fr) minmax(260px,1fr);gap:32px;align-items:start}svg{display:block;width:100%;position:sticky;top:20px;margin-top:12px}text{font:11px system-ui,sans-serif;fill:var(--subtle)}table{width:100%;border-collapse:collapse;font-size:12px;font-variant-numeric:tabular-nums}th,td{padding:10px 8px;border-bottom:1px solid var(--divider);text-align:right;font-weight:400}th:first-child{text-align:left;padding-left:0;color:var(--subtle)}thead th{font-size:11px;color:var(--subtle)}td{width:120px}input{font:inherit;text-align:right;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:100px}input[aria-invalid="true"]{border-color:var(--danger)}small{display:block;margin-top:4px;font-size:10px;color:var(--subtle)}.changed{background:var(--accent-bg)}.empty{font-size:13px;color:var(--subtle);text-align:center;padding:35px 0}button:disabled{opacity:.5;cursor:default}@media(max-width:760px){.curve-layout{grid-template-columns:1fr;gap:14px}svg{position:static;max-width:550px;margin:auto}.corrections{padding:16px}.tools{align-items:flex-start}.actions{flex-wrap:wrap}}
</style>
