<script lang="ts" module>
 export type {FilterSettings as InjectionFilter} from './injection-filter';
</script>
<script lang="ts">
 import {onDestroy} from 'svelte';
 import {filterValues,filterStored,filterChanges,type FilterSettings,type FilterDraft} from './injection-filter';
 let {settings,reference,disabled=false,onreview,onediting}:{settings:FilterSettings;reference?:FilterSettings;disabled?:boolean;onreview:(changes:Record<string,number>)=>Promise<boolean>;onediting:(active:boolean)=>void}=$props();
 let version=$state<'before'|'after'>('after'),editing=$state(false),draft=$state<FilterDraft>({}),selected=$state('cell:0:0');
 const current=$derived(version==='before'&&reference?reference:settings);
 const validation=$derived(filterChanges(settings,draft));
 const changed=(r:number,c:number)=>editing?draft[`cell:${r}:${c}`]!==settings.values[r][c]:!!reference&&settings.values[r]?.[c]!==reference.values[r]?.[c];
 const shade=(value:number)=>`rgba(53,134,111,${.025+.15*Math.min(1,Math.max(0,value)/51)})`;
 function edit(){draft=filterValues(settings);selected='cell:0:0';version='after';editing=true;onediting(true);}
 function cancel(){editing=false;draft={};onediting(false);}
 async function review(){if(validation.valid&&Object.keys(validation.changes).length&&await onreview(validation.changes))cancel();}
 onDestroy(()=>onediting(false));
</script>

<details class="filter">
 <summary onclick={event=>{if(editing)event.preventDefault();}}>Petrol injection filter</summary>
 <div class="content">
  <div class:editing-toolbar={editing}>
  <div class="tools"><h2>Filter value</h2><div class="actions">
   {#if !editing}{#if reference}<div class="versions" aria-label="Injection filter comparison"><button class:chosen={version==='before'} onclick={()=>version='before'} {disabled}>Before</button><button class:chosen={version==='after'} onclick={()=>version='after'} {disabled}>After</button></div>{/if}<button class="edit-control" aria-label="Edit petrol injection filter" onclick={edit} disabled={disabled||version==='before'&&!!reference}>Edit</button>{/if}
  </div></div>
  {#if editing}<div class="selected-value"><label for="filter-cell">{settings.time_ms[Number(selected.split(':')[1])].toFixed(3)} ms · {settings.rpm[Number(selected.split(':')[2])]} RPM</label><input id="filter-cell" type="number" min="0" max="51" step="0.2" bind:value={draft[selected]} aria-label="Selected filter value" aria-invalid={filterStored(selected,draft[selected])===undefined} {disabled}/></div>{/if}
  </div>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll this wide table.) -->
  <div class="scroll" tabindex="0" role="region" aria-label="Petrol injection filter map">
   <table><thead><tr><th scope="col">ms / RPM</th>{#each current.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody>
    {#each current.values as row,r}<tr><th scope="row">{#if editing}{@const id=`time:${r}`}<input class="axis" type="number" min="0" max="3" step="0.001" bind:value={draft[id]} aria-label={`Filter time heading ${r+1} · ms`} aria-invalid={draft[id]!==settings.time_ms[r]&&filterStored(id,draft[id])===undefined} {disabled}/>{#if draft[id]!==settings.time_ms[r]&&filterStored(id,draft[id])!==undefined&&filterStored(id,draft[id])!==draft[id]}<small>Stores {filterStored(id,draft[id])!.toFixed(3)}</small>{/if}{:else}{current.time_ms[r].toFixed(3)}{/if}</th>{#each row as value,c}{@const id=`cell:${r}:${c}`}<td class:changed={changed(r,c)} style:background={shade(editing?draft[id]??value:value)}>{#if editing}<button class="cell" class:selected={selected===id} onclick={()=>selected=id} aria-label={`Filter value · row ${r+1} · ${current.rpm[c]} RPM`} aria-pressed={selected===id} {disabled}>{draft[id]?.toFixed(1)??'—'}</button>{:else}<span title={`${current.time_ms[r].toFixed(3)} ms · ${current.rpm[c]} RPM · Filter value ${value.toFixed(1)}`}>{value.toFixed(1)}</span>{/if}</td>{/each}</tr>{/each}
   </tbody></table>
  </div>
  <details class="advanced"><summary>Release and time limit</summary>
   <div class="limit"><label for="filter-maximum">Maximum injection time</label>{#if editing}<div><input id="filter-maximum" type="number" min="0.02" max="30" step="0.02" bind:value={draft.maximum_ms} aria-label="Maximum filter injection time · ms" aria-invalid={draft.maximum_ms!==settings.maximum_ms&&filterStored('maximum_ms',draft.maximum_ms)===undefined} {disabled}/> <small>ms</small></div>{:else}<strong>{current.maximum_ms.toFixed(2)} <small>ms</small></strong>{/if}</div>
   <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll this wide table.) -->
   <div class="scroll" tabindex="0" role="region" aria-label="Petrol injection release curve"><table><thead><tr><th scope="col">RPM</th>{#each current.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody><tr><th scope="row">Release value</th>{#each current.release as value,c}<td class:changed={editing?draft[`release:${c}`]!==value:!!reference&&settings.release[c]!==reference.release[c]}>{#if editing}<input class="release" type="number" min="0" max="255" step="1" bind:value={draft[`release:${c}`]} aria-label={`Filter release · ${current.rpm[c]} RPM`} aria-invalid={draft[`release:${c}`]!==value&&filterStored(`release:${c}`,draft[`release:${c}`])===undefined} {disabled}/>{:else}{value}{/if}</td>{/each}</tr></tbody></table></div>
  </details>
  {#if editing&&!validation.valid}<p class="error" role="status">{validation.reason}</p>{/if}
 {#if editing}<div class="editor-footer"><button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!validation.valid||!Object.keys(validation.changes).length}>Review changes</button>
   </div>{/if}
 </div>
</details>

<style>
 .editing-toolbar{position:sticky;top:0;z-index:3;background:var(--surface);padding:12px 0}.editing-toolbar .selected-value{margin-bottom:0} .actions{display:flex;gap:8px;align-items:center}.selected-value{display:flex;align-items:center;gap:16px;font-size:12px;color:var(--muted);margin-bottom:16px}input{font:inherit;color:inherit;width:92px;text-align:right;border:1px solid var(--line);border-radius:5px;padding:7px;background:var(--surface)}input.axis{width:80px}input.release{width:58px}input[aria-invalid="true"]{border-color:var(--danger)}.cell{display:block;width:100%;padding:10px 9px;margin:-10px -9px;box-sizing:content-box;background:none;border:0;font:inherit;color:inherit;text-align:right;cursor:pointer}.cell.selected{box-shadow:inset 0 0 0 2px var(--accent);background:var(--accent-bg)}.error{font-size:12px;color:var(--danger);margin:14px 0 0}button:disabled,input:disabled{opacity:.5;cursor:default}.tools{flex-wrap:wrap} .filter{background:var(--surface);border:1px solid var(--line);border-radius:9px;margin-bottom:20px}summary{padding:18px 20px;cursor:pointer;font-size:14px;font-weight:600;color:var(--text)}.content{padding:0 20px 20px}.tools{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:14px;min-height:32px}h2{font-size:12px;font-weight:500;color:var(--subtle);margin:0}.versions{display:flex;border:1px solid var(--line);border-radius:6px;padding:2px}.versions button{font:inherit;font-size:12px;border:0;border-radius:4px;background:none;color:var(--subtle);padding:6px 10px;cursor:pointer}.versions button.chosen{background:var(--accent-bg);color:var(--accent)}.scroll{overflow-x:auto;border:1px solid var(--divider);border-radius:6px}.scroll:focus-visible{outline:2px solid var(--accent);outline-offset:3px}table{border-collapse:separate;border-spacing:0;width:100%;min-width:750px;font-size:12px;font-variant-numeric:tabular-nums;text-align:right}th,td{padding:10px 9px;border-bottom:1px solid var(--divider);border-right:1px solid var(--divider);white-space:nowrap;font-weight:400}th{background:var(--soft);color:var(--subtle)}th:first-child{position:sticky;left:0;z-index:1;text-align:left;min-width:91px}td{color:var(--muted)}.changed{box-shadow:inset 0 -2px var(--accent);font-weight:650}tr:last-child td,tr:last-child th{border-bottom:0}tr>:last-child{border-right:0}.advanced{margin-top:18px}.advanced summary{padding:8px 0;font-size:12px;font-weight:500;color:var(--subtle)}.limit{display:flex;justify-content:space-between;align-items:center;font-size:12px;margin:14px 0 18px;max-width:330px;color:var(--muted)}.limit strong{font-size:14px;font-weight:500;color:var(--muted)}small{font-size:11px;font-weight:400;color:var(--subtle)}@media(max-width:760px){.content{padding:0 16px 16px}summary{padding:16px}}
</style>
