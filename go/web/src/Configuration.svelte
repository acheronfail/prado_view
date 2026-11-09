<script lang="ts">
 import {onDestroy} from 'svelte';
 import Icon from './Icon.svelte';
 import type {State} from './types';
 type Difference={section:string;key:string;label:string;before:string;after:string;supported:boolean;detail?:string};
 type Comparison={current:Configuration;target:Configuration;source:'ecu'|'file';session?:string;comparison:{differences:Difference[];blocked:number;can_restore:boolean;reason?:string}};
 type Changeover={speed:number;delay:number;temperature?:number};
 type TemperatureOption={celsius:number;raw:number;actual:number};
 type Configuration={temperature_options?:TemperatureOption[];changeover?:Changeover;name:string;source:'ecu'|'file'|'demo';session?:string;time:string;notes?:string;data:string;groups:{title:string;fields:{label:string;value:string|null;unit?:string}[]}[]};
 let {session}:{session:State}=$props();
 let configuration=$state.raw<Configuration|null>(null),busy=$state(false),saving=$state(false),error=$state(''),notice=$state('');
 let editing=$state(false),reviewing=$state(false),invalidated=$state(false),mode=$state('acceleration'),rpm=$state(1500),delay=$state(20),threshold=$state(30);
 const live=$derived(session.status==='live'||session.status==='recording');
 const canRead=$derived(live&&(session.can_save_configuration||session.source==='demo'));
 const progress=$derived(session.configuration_progress);
 const percent=$derived(progress&&progress.total>0?Math.min(100,Math.floor(progress.completed/progress.total*100)):null);
 const editable=$derived(!!configuration?.changeover&&configuration.session===session.session&&canRead&&!invalidated);
 const canEditTemperature=$derived(configuration?.changeover?.temperature!==undefined&&!!configuration?.temperature_options?.length);
 const originalTemperature=$derived(Number(configuration?.groups.flatMap(g=>g.fields).find(f=>f.label==='Reducer temperature')?.value));
 const temperatureOption=$derived(configuration?.temperature_options?.find(o=>o.celsius===threshold));
 const targetTemperature=$derived(threshold===originalTemperature?configuration?.changeover?.temperature:temperatureOption?.raw);
 const validTemperature=$derived(!canEditTemperature||(Number.isInteger(threshold)&&threshold>=-40&&threshold<=120&&targetTemperature!==undefined));
 const storedTemperature=$derived(threshold===originalTemperature?originalTemperature:temperatureOption?.actual);
 const valid=$derived(validTemperature&&Number.isInteger(rpm)&&rpm>=400&&rpm<=3000&&rpm%50===0&&Number.isInteger(delay)&&delay>=0&&delay<=250);
 const desired=$derived<Changeover>({speed:rpm+(mode==='deceleration'?1:0),delay,...(canEditTemperature?{temperature:targetTemperature}:{})});
 const changes=$derived(configuration?.changeover?[...(configuration.changeover.speed%2!==(desired.speed%2)?[{label:'Changeover mode',before:configuration.changeover.speed%2?'Deceleration':'Acceleration',after:mode==='deceleration'?'Deceleration':'Acceleration'}]:[]),...((configuration.changeover.speed&65534)!==rpm?[{label:'Engine speed',before:`${configuration.changeover.speed&65534} rpm`,after:`${rpm} rpm`}]:[]),...(configuration.changeover.delay!==delay?[{label:'Petrol-to-gas delay',before:`${configuration.changeover.delay} s`,after:`${delay} s`}]:[]),...(canEditTemperature&&configuration.changeover.temperature!==desired.temperature?[{label:'Reducer temperature',before:`${originalTemperature} °C`,after:`${storedTemperature} °C`}]:[])]:[]);
 function edit(){if(!configuration?.changeover)return;mode=configuration.changeover.speed%2?'deceleration':'acceleration';rpm=configuration.changeover.speed&65534;delay=configuration.changeover.delay;threshold=originalTemperature;editing=true;reviewing=false;error='';notice='';}
 function cancelEdit(){editing=false;reviewing=false;}
 async function apply(){
  if(!configuration?.changeover||!valid||!changes.length||busy)return;
  const id=++request,sessionId=session.session,expected={...configuration.changeover},next={...desired};abort?.abort();abort=new AbortController();busy=true;error='';notice='';
  try{const result=await response(await fetch('api/configuration/apply',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionId,expected,desired:next}),signal:abort.signal}));if(id===request&&sessionId===session.session){configuration=result.configuration;cancelEdit();notice=configuration?.source==='demo'?'Demo changes saved.':`Changes verified. Backup saved to ${result.folder.split(/[\\/]/).filter(Boolean).pop()}.`;}}
  catch(e){if(id===request&&(e as Error).name!=='AbortError'){error=`${(e as Error).message.replace(/[.]+$/,'')}. Read ECU again before making further changes.`;invalidated=true;cancelEdit();}}
  finally{if(id===request)busy=false;}
 }
 let comparison=$state.raw<Comparison|null>(null),comparisonInvalidated=$state(false),openedFileName=$state(''),leftFileName=$state(''),workingLabel=$state('Reading…');
 let compareInput:HTMLInputElement;
 const fileLoaded=$derived(!!configuration&&!configuration.session);
 const supportedDifferences=$derived(comparison?.comparison.differences.filter(d=>d.supported||d.label!==d.key)??[]);
 const otherDifferences=$derived(comparison?.comparison.differences.filter(d=>!d.supported&&d.label===d.key)??[]);
 $effect(()=>{if(comparison?.session&&comparison.session!==session.session){request++;abort?.abort();comparison=null;busy=false;error='';}});
 async function compareFile(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file||!configuration)return;
  const current=configuration,oldName=openedFileName||current.name,id=++request;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparisonInvalidated=true;workingLabel='Comparing…';
  try{
   if(file.size>1024*1024)throw new Error('Choose a configuration smaller than 1 MB.');
   const target=await response(await fetch('api/configuration/open',{method:'POST',headers:{'X-Configuration-Name':encodeURIComponent(file.name)},body:file,signal:abort.signal}));
   const result=await response(await fetch('api/configuration/compare',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({current:current.data,target:target.data}),signal:abort.signal}));
   if(id===request){comparison=result;configuration=result.target;leftFileName=oldName;openedFileName=file.name;comparisonInvalidated=false;}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;compareInput.value='';}
 }
 async function loadConfiguration(){
  if(!comparison||comparison.source!=='ecu'||!comparison.comparison.can_restore||comparisonInvalidated||busy)return;
  const candidate=comparison,id=++request,sessionId=session.session;abort?.abort();abort=new AbortController();busy=true;error='';notice='';workingLabel='Loading…';
  try{const result=await response(await fetch('api/configuration/restore',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionId,expected:candidate.current.data,target:candidate.target.data}),signal:abort.signal}));
   if(id===request&&sessionId===session.session){configuration=result.configuration;comparison=null;openedFileName='';notice=`${configuration?.source==='demo'?'Demo configuration loaded.':'Configuration loaded and verified.'} Backup saved to ${result.folder.split(/[\\/]/).filter(Boolean).pop()}.`;}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError'){comparisonInvalidated=true;error=`${(e as Error).message.replace(/[.]+$/,'')}. Compare with the ECU again before loading.`;}}
  finally{if(id===request)busy=false;}
 }
 let input:HTMLInputElement;let request=0;let abort:AbortController|undefined;
 $effect(()=>{if(configuration?.session&&configuration.session!==session.session){request++;abort?.abort();configuration=null;error='';busy=false;invalidated=false;cancelEdit();}});
 $effect(()=>{if(editing&&!editable)cancelEdit();});
 onDestroy(()=>abort?.abort());
 async function response(r:Response){if(!r.ok){const b=await r.json().catch(()=>({error:'The configuration could not be loaded.'}));throw new Error(b.error);}return r.json();}
 async function read(){
  if(busy)return;const candidate=fileLoaded?configuration:null,id=++request,sessionId=session.session;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparisonInvalidated=!!candidate;workingLabel=candidate?'Comparing…':'Reading…';
  try{
   const data=await response(await fetch(candidate?'api/configuration/compare':'api/configuration/inspect',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(candidate?{session:sessionId,target:candidate.data}:{session:sessionId}),signal:abort.signal}));
   if(id===request&&sessionId===session.session){if(candidate){comparison=data;comparisonInvalidated=false;leftFileName=session.source==='demo'?'Demo ECU':'ECU';}else{configuration=data;comparison=null;}invalidated=false;cancelEdit();}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;}
 }

 async function open(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file)return;
  const id=++request;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparison=null;
  try{if(file.size>1024*1024)throw new Error('Choose a configuration smaller than 1 MB.');const data=await response(await fetch('api/configuration/open',{method:'POST',headers:{'X-Configuration-Name':encodeURIComponent(file.name)},body:file,signal:abort.signal}));if(id===request){configuration=data;openedFileName=file.name;comparison=null;invalidated=false;cancelEdit();}}
  catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;input.value='';}
 }
 async function save(){
  if(!configuration||saving)return;saving=true;error='';notice='';
  try{const r=await response(await fetch('api/configuration/copy',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({data:configuration.data,demo:configuration.source==='demo'})}));notice=`Saved to ${r.folder.split(/[\\/]/).filter(Boolean).pop()}.`;}
  catch(e){error=(e as Error).message;}finally{saving=false;}
 }
</script>
<section class="configuration-workspace" aria-label="Vehicle configuration">
 <header class="configuration-heading"><div><h1>Vehicle configuration</h1>{#if !editable&&!comparison}<span class="readonly">Read-only</span>{/if}</div><div class="configuration-actions">
  <button class="button secondary" onclick={read} disabled={!canRead||busy||saving||editing||!!progress}><Icon name="refresh" size={16}/>{busy?(editing?'Applying…':workingLabel):fileLoaded?'Compare with ECU':session.source==='demo'?'Load demo':'Read ECU'}</button>
  {#if fileLoaded}<button class="button secondary" onclick={()=>compareInput.click()} disabled={busy||saving||editing||!!progress}><Icon name="folder" size={17}/>Compare file</button>{/if}
  <button class="button secondary" onclick={()=>input.click()} disabled={busy||saving||editing||!!progress}><Icon name="folder" size={17}/>Open file</button>
  <button class="button secondary" onclick={save} disabled={!configuration||busy||saving||editing||!!progress}><Icon name="save" size={17}/>{saving?'Saving…':'Save copy'}</button>
 </div></header>
 {#if progress}<div class="read-progress" role="status"><div><span>{progress.stage}</span>{#if percent!==null}<span>{percent}%</span>{/if}</div><progress aria-label={progress.stage} max="100" value={percent??undefined}></progress></div>{/if}
 {#if error}<div class="message error" role="alert"><Icon name="alert" size={17}/><span>{error}</span></div>{/if}
 {#if notice}<div class="message success" role="status"><Icon name="check" size={17}/><span>{notice}</span></div>{/if}
 {#if configuration}
  <div class="configuration-source"><strong>{configuration.name}</strong><span class:demo={configuration.source==='demo'}>{configuration.source==='file'?'Configuration file':configuration.source==='demo'?'Demo settings':'ECU snapshot'}</span><time>{new Date(configuration.time).toLocaleTimeString()}</time></div>
  {#if comparison}<section class="configuration-comparison" aria-label="Configuration comparison">
   <div class="comparison-heading"><h2>{comparison.comparison.differences.length?`${comparison.comparison.differences.length} ${comparison.comparison.differences.length===1?'setting differs':'settings differ'}`:'Configurations match'}</h2><button class="edit-button" onclick={()=>comparison=null} disabled={busy}>Close comparison</button></div>
   {#if comparison.comparison.reason}<div class="comparison-warning" role="status">{comparison.comparison.reason}</div>{/if}
   {#if comparison.comparison.differences.length}<table><thead><tr><th>Setting</th><th>{leftFileName||'Current'}</th><th>{openedFileName||'Saved file'}</th></tr></thead><tbody>{#each supportedDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load yet</small>{/if}{#if d.detail}<small>{d.detail}</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table>{/if}
   {#if otherDifferences.length}<details class="other-differences"><summary>Other settings ({otherDifferences.length})</summary><table><tbody>{#each otherDifferences as d}<tr><th><small>{d.section}</small>{d.label}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if comparison.source==='ecu'&&comparison.comparison.differences.length}<div class="edit-actions"><button class="button primary" onclick={loadConfiguration} disabled={busy||saving||!!progress||!canRead||!comparison.comparison.can_restore||comparisonInvalidated||comparison.session!==session.session}>{busy?'Loading…':session.source==='demo'?'Load into demo ECU':'Load into ECU'}</button></div>{/if}
  </section>{/if}
  <div class="configuration-groups" aria-busy={busy} hidden={!!comparison}>{#each configuration.groups as group}<section class="configuration-card"><div class="card-heading"><h2>{group.title}</h2>{#if group.title==='Gas changeover'&&editable&&!editing}<button class="edit-button" onclick={edit} disabled={busy||saving||!!progress}>Edit</button>{/if}</div>
   {#if group.title==='Gas changeover'&&editing&&reviewing}
    <h3>Review changes</h3><dl class="change-review">{#each changes as change}<div><dt>{change.label}</dt><dd><del>{change.before}</del><span aria-hidden="true"> → </span>{change.after}</dd></div>{/each}</dl>
    {#if configuration.source!=='demo'}<p class="apply-note">A backup is saved before applying.</p>{/if}
    <div class="edit-actions"><button class="button secondary" onclick={()=>reviewing=false} disabled={busy}>Back</button><button class="button primary" onclick={apply} disabled={busy}>{busy?'Applying…':configuration.source==='demo'?'Apply demo changes':'Apply to ECU'}</button></div>
   {:else}
    <dl>{#each group.fields as field}<div><dt>{#if editing&&group.title==='Gas changeover'&&(['Changeover mode','Engine speed','Petrol-to-gas delay'].includes(field.label)||(field.label==='Reducer temperature'&&canEditTemperature))}<label for={'changeover-'+field.label.replace(/ /g,'-')}>{field.label}</label>{:else}{field.label}{/if}</dt><dd class:unavailable={field.value===null}>
    {#if editing&&group.title==='Gas changeover'&&field.label==='Changeover mode'}<select id={'changeover-'+field.label.replace(/ /g,'-')} bind:value={mode}><option value="acceleration">Acceleration</option><option value="deceleration">Deceleration</option></select>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Engine speed'}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="400" max="3000" step="50" bind:value={rpm}/><small>rpm</small>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Petrol-to-gas delay'}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="0" max="250" step="1" bind:value={delay}/><small>s</small>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Reducer temperature'&&canEditTemperature}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="-40" max="120" step="1" bind:value={threshold}/><small>°C</small>{#if temperatureOption&&temperatureOption.actual!==threshold}<span class="temperature-rounding">ECU stores {temperatureOption.actual}°C</span>{/if}
    {:else}{field.value??'Unavailable'}{#if field.value!==null&&field.unit}<small>{field.unit}</small>{/if}{/if}</dd></div>{/each}</dl>
    {#if group.title==='Gas changeover'&&editing}<div class="edit-actions"><button class="button secondary" onclick={cancelEdit}>Cancel</button><button class="button primary" onclick={()=>reviewing=true} disabled={!valid||!changes.length}>Review changes</button></div>{/if}
   {/if}
  </section>{/each}</div>
  {#if configuration.notes&&!comparison}<section class="configuration-notes"><h2>Notes</h2><p>{configuration.notes}</p></section>{/if}
 {:else}
  <div class="configuration-empty"><Icon name="settings" size={36}/><h2>{busy?'Reading configuration…':'Load a configuration'}</h2><p>{busy?'':'Read the ECU or open an AEB configuration file.'}</p></div>
 {/if}
 <input class="sr-only" type="file" bind:this={compareInput} onchange={compareFile} accept=".ml8,.ini" aria-label="Choose another configuration to compare" tabindex="-1"/>
 <input class="sr-only" type="file" bind:this={input} onchange={open} accept=".ml8,.ini" aria-label="Open an AEB configuration" tabindex="-1"/>
</section>
<style>
 .configuration-comparison{background:white;border:1px solid #dbe6e0;border-radius:9px;padding:20px;margin-bottom:20px}.comparison-heading{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:12px}.comparison-heading h2{margin:0}.comparison-warning{background:#fff7e8;color:#8c6529;border-radius:5px;font-size:12px;line-height:1.6;padding:10px 12px;margin:12px 0}.configuration-comparison table{width:100%;table-layout:fixed;border-collapse:collapse;font-size:12px}.configuration-comparison th,.configuration-comparison td{padding:12px 8px;border-bottom:1px solid #edf0f3;text-align:left;overflow-wrap:anywhere;vertical-align:top}.configuration-comparison thead th{font-size:11px;font-weight:400;color:#7c8993}.configuration-comparison th:first-child{width:42%;padding-left:0}.configuration-comparison tbody th{font-weight:500}.configuration-comparison td{font-variant-numeric:tabular-nums}.configuration-comparison td:last-child{font-weight:600}.other-differences{font-size:12px;color:#61717e;margin-top:16px}.other-differences summary{cursor:pointer}.configuration-comparison small{display:block;font-size:10px;color:#8b969f;font-weight:400;margin-bottom:4px}
 .read-progress{background:#fff;border:1px solid #e0e6eb;border-radius:8px;padding:14px 16px;margin-bottom:18px}.read-progress>div{display:flex;justify-content:space-between;gap:12px;font-size:12px;color:#61717e;margin-bottom:9px;font-variant-numeric:tabular-nums}.read-progress progress{appearance:none;display:block;width:100%;height:6px;border:0;border-radius:4px;overflow:hidden;background:#e9efed;accent-color:#287b65}.read-progress progress::-webkit-progress-bar{background:#e9efed;border-radius:4px}.read-progress progress::-webkit-progress-value{background:#287b65;border-radius:4px;transition:width .12s linear}.read-progress progress::-moz-progress-bar{background:#287b65;border-radius:4px}
 .temperature-rounding{display:block;color:#71808d;font-weight:400;font-size:11px;margin-top:5px}
 .message span{overflow-wrap:anywhere}
 .card-heading{display:flex;align-items:center;justify-content:space-between;margin-bottom:14px}.card-heading h2{margin:0}.edit-button{font:inherit;font-size:12px;color:#28755e;cursor:pointer;padding:4px 9px;border:1px solid #dce8e2;border-radius:5px;background:#f7fbf9}.configuration-card select,.configuration-card input{font:inherit;color:inherit;border:1px solid #cdd8de;border-radius:5px;background-color:white;padding:6px 8px;height:34px}.configuration-card input{width:90px;text-align:right}.configuration-card select{width:160px;padding-right:28px;background-position:right 8px center}.edit-actions{display:flex;gap:8px;justify-content:flex-end;margin-top:22px}.edit-actions .button{height:34px;font-size:12px}.apply-note{font-size:12px;line-height:1.6;color:#71808d;margin:18px 0 0}h3{font-size:12px;color:#71808d;font-weight:500;margin:20px 0 4px}.change-review del{color:#8995a0;font-weight:400;font-size:12px}.change-review dd{font-size:13px;line-height:1.5}.change-review dd>span{margin:0 6px;color:#8995a0;font-weight:400}
 .configuration-workspace{margin-top:24px}.configuration-heading{display:flex;align-items:center;justify-content:space-between;gap:18px;margin-bottom:22px}.configuration-heading>div{display:flex;align-items:center;gap:12px}.configuration-heading h1{font-size:21px}.readonly{font-size:10px;color:#7b8894;border:1px solid #dce3e8;border-radius:4px;padding:3px 6px;white-space:nowrap}.configuration-actions{flex-wrap:wrap;justify-content:flex-end;gap:8px!important}.configuration-actions .button{height:36px;font-size:12px;padding:0 11px}
 .configuration-source{display:flex;align-items:center;gap:12px;margin:0 0 16px;flex-wrap:wrap}.configuration-source strong{font-size:14px;font-weight:600;overflow-wrap:anywhere}.configuration-source span{font-size:10px;padding:4px 7px;border-radius:4px;background:#eaf5f1;color:#28755e}.configuration-source .demo{background:#fff4dd;color:#956615}time{font-size:11px;color:#8995a0;margin-left:auto}.configuration-groups{display:grid;grid-template-columns:1fr 1fr;gap:20px}.configuration-card,.configuration-notes{background:#fff;border:1px solid #e0e6eb;border-radius:9px;padding:20px}h2{font-size:14px;font-weight:650;margin:0 0 14px}dl{margin:0}dl>div{display:flex;align-items:baseline;justify-content:space-between;gap:20px;padding:13px 0;border-bottom:1px solid #edf0f3;font-size:13px}dl>div:last-child{border-bottom:0;padding-bottom:0}dt{color:#71808d}dd{margin:0;color:#263846;font-weight:550;text-align:right;font-variant-numeric:tabular-nums}dd small{font-size:11px;color:#81909b;margin-left:5px;font-weight:400}dd.unavailable{font-size:12px;font-weight:400;color:#a2abb3}.configuration-notes{margin-top:20px}.configuration-notes p{font-size:13px;color:#61717e;white-space:pre-wrap;margin:0;overflow-wrap:anywhere}.configuration-empty{display:flex;align-items:center;flex-direction:column;text-align:center;padding:90px 20px;color:#96a3ad;gap:14px}.configuration-empty h2{font-size:19px;color:#516370;margin:0}.configuration-empty p{font-size:13px;margin:0}
 @media(max-width:900px){.configuration-heading{align-items:flex-start;flex-wrap:wrap}.configuration-groups{gap:14px}.configuration-card{padding:16px}}
 @media(max-width:600px){.configuration-groups{grid-template-columns:1fr}.configuration-actions{width:100%;justify-content:flex-start}.configuration-heading{gap:14px}.configuration-heading h1{font-size:19px}dl>div{gap:12px}}
</style>
