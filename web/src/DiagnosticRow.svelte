<script lang="ts">
 import Icon from './Icon.svelte';
 import {binary,difference,fieldValue,localTime,received,resultText,statusNames,type DiagnosticRead} from './diagnostic-data';
 let {read,previous,checked,selectable,toggleWatch}:{
  read:DiagnosticRead;previous?:DiagnosticRead;checked:boolean;selectable:boolean;toggleWatch:(id:string)=>void;
 }=$props();
 let open=$state(false);
 const values=$derived(read.fields??[]);
 const multi=$derived(values.length>1);
 const diff=$derived(difference(previous,read));
 const changed=$derived(diff!==''&&diff!=='Unchanged');
 const candidate=$derived(!!read.codes?.some(c=>c.candidate)||!!values.length&&values.every(f=>f.candidate));
 const old=$derived(new Map(previous?.fields?.map(f=>[f.label,f])));
</script>
<article class:changed class:open class:issue={!received(read)} aria-label={read.request+' '+read.name}>
 <div class="row">
  <button class="disclose" aria-expanded={open} aria-label={'Details for '+read.request+' '+read.name} onclick={()=>open=!open}>
   <code>{read.request}</code>
   <span class="name">{read.name}
    {#if candidate}<small class="hint">Candidate</small>{/if}
    {#if read.status==='raw'}<small class="hint">Raw only</small>{/if}
    {#if changed}<small class="change">Changed</small>{/if}
   </span>
   <span class="value" class:muted={multi} class:mask={read.page||read.status==='raw'}>
    {resultText(read)}
    {#if read.status==='incomplete'&&read.codes?.length} · Incomplete{/if}
   </span>
   <span class="time">{localTime(read.time)}</span>
   <span class="toggle"><Icon name="chevron" size={15}/></span>
  </button>
  {#if read.watchable}
   <label title={'Watch '+read.request}><input type="checkbox" aria-label={'Watch '+read.request} {checked}
    disabled={!selectable} onchange={()=>toggleWatch(read.request)}/>Watch</label>
  {/if}
 </div>
 {#if multi}
  <div class="values">
   {#each values as f}
    {@const before=old.get(f.label)}
    <div class="field" class:diff={before&&before.value!==f.value} title={[f.source,f.candidate?'Candidate':'',before?'Previously '+fieldValue(before):''].filter(Boolean).join(' · ')}>
     <span>{f.label}{#if f.candidate&&!candidate} <small class="hint">Candidate</small>{/if}</span>
     <strong>{fieldValue(f)}</strong>
    </div>
   {/each}
  </div>
 {/if}
 {#each read.codes??[] as c}
  <p class="code"><strong>{c.code}</strong> {c.meaning||'No description in the Prado reference'}</p>
 {/each}
 {#if read.note}<p class="note">{read.note}</p>{/if}
 {#if read.initial_lines?.length}
  <p class="retry">First handshake failed.{#if read.slow_init_lines?.length} Slow start · {read.slow_init_lines.join(' ')}{/if}{#if read.fast_init_lines?.length} · Fast start · {read.fast_init_lines.join(' ')}{/if} · See adapter traffic for timing.</p>
 {/if}
 {#if open}
  <div class="detail">
   <div class="line">
    <strong>{statusNames[read.status]}</strong> · {read.time} · {read.duration_ms} ms
    {#if previous} · {diff}{/if}
   </div>
   <dl>
    <dt>Request</dt><dd>{read.request}</dd>
    {#if read.initial_lines?.length}
     <dt>First try</dt><dd>{read.initial_lines.join('\n')}</dd>
    {/if}
    <dt>Reply</dt><dd>{read.lines?.join('\n')||'—'}</dd>
    {#each read.data??[] as line}
     <dt>Data</dt><dd>{line||'—'}</dd>
     <dt>Bits</dt><dd>{binary(line)||'—'}</dd>
    {/each}
    {#if previous}
     <dt>Previous</dt><dd>{previous.lines?.join('\n')||'—'}</dd>
    {/if}
   </dl>
   {#if values.length}
    <div class="scroll">
     <table>
      <thead><tr><th>Signal</th><th>Value</th>{#if previous}<th>Previous</th>{/if}<th>Source</th></tr></thead>
      <tbody>
       {#each values as f}
        {@const before=old.get(f.label)}
        <tr class:diff={before&&before.value!==f.value}>
         <td>{f.label}</td><td>{f.value} {f.unit??''}</td>
         {#if previous}<td>{before?fieldValue(before):'—'}</td>{/if}
         <td>{f.source??(read.group==='adapter'?'Adapter':'OBD')}{f.candidate?' · Candidate':''}</td>
        </tr>
       {/each}
      </tbody>
     </table>
    </div>
   {/if}
  </div>
 {/if}
</article>

<style>
 article{border-top:1px solid var(--divider);--inset:88px;color:var(--text);min-width:0;scroll-margin-top:calc(var(--results-top) + 58px)}
 article:hover{background:var(--soft)}
 .issue{background:var(--warning-bg)}
 .changed{box-shadow:inset 3px 0 var(--warning)}
 .row,.disclose,label,.field{display:flex;align-items:center;gap:10px}
 .row{padding:0 15px;min-height:42px}
 .disclose{flex:1;min-width:0;display:grid;grid-template-columns:63px minmax(156px,1.2fr) minmax(130px,1fr) 90px 16px;text-align:left;min-height:42px;padding:9px 0;line-height:1.4;user-select:text}
 .disclose:hover .name,.open .name{color:var(--accent)}
 .disclose:hover .toggle{color:var(--accent)}
 .disclose:focus-visible{outline-offset:0}
 .name{font-weight:550;color:var(--ink);overflow-wrap:anywhere}
 .value, .field strong{font-weight:640;color:var(--ink);overflow-wrap:anywhere;font-variant-numeric:tabular-nums}
 .mask,.muted,.time{font-weight:450;color:var(--muted);font-size:12px}
 .mask{font-family:ui-monospace,monospace}
 .time{font-size:11px;text-align:right;font-variant-numeric:tabular-nums}
 .toggle{color:var(--muted)}
 .open .toggle{transform:rotate(180deg)}
 code,dd{font-family:ui-monospace,monospace;color:var(--ink);font-size:12px}
 code{color:var(--accent);font-weight:570}
 label{font-size:11px;cursor:pointer;gap:5px;min-width:59px;justify-content:end;color:var(--muted)}
 label input{width:14px;height:14px;accent-color:var(--accent)}
 .values{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr));gap:3px 24px;padding:0 18px 12px var(--inset)}
 .field{justify-content:space-between;padding:4px 0;color:var(--muted);font-size:12px;border-top:1px solid var(--divider)}
 .field strong{text-align:right}
 .field.diff,tr.diff{background:var(--warning-bg)}
 .hint,.change{display:inline-block;color:var(--warning);background:var(--warning-bg);font-size:10px;padding:2px 5px;border-radius:4px;vertical-align:middle;margin-left:4px}
 .change{color:var(--warning);background:var(--warning-selected)}
 .issue .value,.issue .note{color:var(--warning)}
 p{margin:0 14px 10px var(--inset);font-size:12px;overflow-wrap:anywhere;color:var(--muted)}
 .code{color:var(--text);font-size:13px}
 .code strong{font:600 13px ui-monospace,monospace;color:var(--warning);margin-right:8px}
 .detail{padding:12px 16px 13px var(--inset);background:var(--soft);color:var(--muted);line-height:1.6;border-top:1px solid var(--divider);font-size:12px;overflow-wrap:anywhere}
 dl{display:grid;grid-template-columns:70px 1fr;margin-top:6px}
 dd{white-space:pre-wrap;min-width:0}
 dt,.line{color:var(--muted)}
 .scroll{margin-top:8px;overflow:auto}
 table{width:100%;white-space:nowrap;text-align:left}
 th,td{border-top:1px solid var(--divider);padding:4px 12px 4px 0;font-variant-numeric:tabular-nums}
 @media(max-width:900px){article{--inset:74px}.row{padding:0 11px}.disclose{grid-template-columns:53px minmax(154px,1.2fr) minmax(100px,1fr) 80px 16px;font-size:12px}.values{gap:2px 16px}.field{font-size:12px}}
 @media(max-width:700px){article{--inset:14px}.disclose{grid-template-columns:52px 1fr .8fr 15px;gap:5px}.time{display:none}.hint{margin-left:0}}
</style>
