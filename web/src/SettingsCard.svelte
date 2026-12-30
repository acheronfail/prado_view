<script lang="ts">
 import {setContext,onDestroy,type Snippet} from 'svelte';
 import {sectionEditorKey,type SectionEditor,type SectionEditorContext} from './section-editor';
 let {title,disabled=false,editor,children,onediting,onreview}:{title:string;disabled?:boolean;editor?:SectionEditor;children:Snippet;onediting:(active:boolean)=>void;onreview:(run:()=>Promise<void>)=>Promise<boolean>}=$props();
 let members=$state<SectionEditor[]>([]),active=$state(false),selected=$state<SectionEditor[]>([]);
 setContext<SectionEditorContext>(sectionEditorKey,{register(member){members=[...members,member];return()=>{members=members.filter(m=>m!==member);};}});
 const available=$derived([...(editor?[editor]:[]),...members].filter(m=>m.enabled?.()??true).sort((a,b)=>(a.priority??0)-(b.priority??0)));
 const changed=$derived(active&&selected.some(m=>m.changed()));
 const valid=$derived(selected.every(m=>!m.changed()||(m.valid?.()??true)));
 function start(){selected=[...available];onediting(true);active=true;for(const member of selected)member.start();}
 function cancel(){for(const member of selected)member.cancel();selected=[];active=false;onediting(false);}
 async function review(){if(disabled||!changed||!valid)return;const edits=selected.filter(m=>m.changed());if(await onreview(async()=>{for(const member of edits)await member.review();}))cancel();}
 onDestroy(()=>{if(active)onediting(false);});
</script>
<section class="configuration-card settings-card" aria-label={title}>
 <header><h2>{title}</h2>{#if !active&&available.length}<button class="edit-control" aria-label={'Edit '+title.toLowerCase()} onclick={start} {disabled}>Edit</button>{/if}</header>
 <fieldset {disabled}>{@render children()}</fieldset>
 {#if active}<footer><button class="button secondary" onclick={cancel} {disabled}>Cancel</button><button class="button primary" onclick={review} disabled={disabled||!changed||!valid}>Review changes</button></footer>{/if}
</section>
<style>
 .settings-card{background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:18px 20px;min-width:0}header{display:flex;align-items:center;justify-content:space-between;gap:16px;min-height:32px;margin-bottom:8px}h2{font-size:15px;font-weight:650;margin:0}fieldset{margin:0;padding:0;border:0;min-width:0}footer{display:flex;justify-content:flex-end;gap:8px;margin-top:22px}.button{height:34px;font-size:12px;padding:0 12px}button:disabled{opacity:.5;cursor:default}@media(max-width:900px){.settings-card{padding:16px}}
</style>
