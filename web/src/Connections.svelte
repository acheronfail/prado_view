<script lang="ts">
 import PradoProfile from './PradoProfile.svelte';
 import AdapterField from './AdapterField.svelte';
 import LoggingOptions from './LoggingOptions.svelte';
 import Icon from './Icon.svelte';
 import OBDPicker from './OBDPicker.svelte';
 import type {OBDConnection} from './obd-connection.svelte';
 import type {State} from './types';
 import {active} from './types';

 let {access,review,obd,session,ports,device=$bindable(),disabled,refresh,toggleGas,inspect,diagnose,demo,openFile}:{
  access:{lpg:boolean;diagnostics:boolean};review:()=>void;obd:OBDConnection;session:State;ports:string[];device:string;disabled:boolean;
  refresh:()=>void;toggleGas:()=>void;inspect:()=>void;diagnose:(scan?:boolean)=>void;demo:()=>void;openFile:()=>void;
 }=$props();
 const gas=$derived(active(session.status));
 const extras=$derived([obd.diagnostics&&'Long-term trims, coolant and speed',obd.compressor&&'A/C compressor'].filter(Boolean).join(' · '));
 const logging=$derived(gas||obd.active);
 const gasStatus=$derived(session.status==='connecting'?'Connecting…':session.status==='stopping'?'Disconnecting…':gas?(session.simulated?'Demo':'Connected'):'Disconnected');
</script>
<section class="connections" aria-labelledby="connections-title">
 <div class="intro">
  <div>
   <div class="model">Land Cruiser Prado <span>120 Series</span></div>
   <h1 id="connections-title">Connections</h1>
   <p>{access.lpg&&access.diagnostics?'Switch views without disconnecting either adapter.':access.diagnostics?'Connect the gas ECU to unlock LPG.':access.lpg?'Connect OBD to unlock Diagnostics.':'Connect either adapter or both for combined logging.'}</p>
  </div>
  <div class="art"><PradoProfile/></div>
 </div>
 <div class="adapters">
  <section class="adapter">
   <div class="heading">
    <div class="symbol"><Icon name="plug" size={23}/></div>
    <div><h2>Gas ECU</h2><p>AEB2001N · USB</p></div>
    <span class:online={access.lpg} class="status">{gasStatus}</span>
   </div>
   <div class="picker">
    <AdapterField label="USB adapter" items={ports.map(id=>({id,name:id.replace(/^\/dev\/(cu\.)?/,'')}))}
     bind:value={device} active={gas} activeLabel={session.device?.replace(/^\/dev\/(cu\.)?/,'')} empty="No USB adapter found"
     {refresh} refreshLabel="Refresh USB adapters" {disabled}/>
    <button class="button" class:primary={!gas} class:quiet={gas} onclick={toggleGas}
     disabled={disabled||session.status==='stopping'||(!gas&&!device)}>{gas?'Disconnect':'Connect'}</button>
   </div>
   <div class="actions">
    <button class="scan" disabled={disabled||!access.lpg} aria-describedby="lpg-hint" onclick={inspect}>
     Open LPG
    </button>
    <span id="lpg-hint">{access.lpg?'Live data and configuration':'Requires gas ECU'}</span>
   </div>
  </section>
  <section class="adapter">
   <div class="heading">
    <div class="symbol"><Icon name="bluetooth" size={23}/></div>
    <div><h2>OBD adapter</h2><p>Bluetooth</p></div>
    <span class:online={access.diagnostics} class="status">{obd.status}</span>
   </div>
   <OBDPicker {obd} {disabled}/>
   <div class="actions">
    <button class="open" disabled={disabled||!access.diagnostics} aria-describedby="diagnostics-hint" onclick={()=>diagnose()}>
     Open Diagnostics
    </button>
    <span id="diagnostics-hint" class="sr-only">{access.diagnostics?'Read sensors and codes':'Connect the OBD adapter first'}</span>
    <button class="scan" disabled={disabled||!access.diagnostics||!!obd.state.inspection||obd.vehicleScan?.state==='running'}
     title={access.diagnostics?'Park with ignition on and diagnostic jumper removed. This scan only reads data.':'Connect the OBD adapter first'}
     onclick={()=>diagnose(true)}><Icon name="scan" size={16}/>Read all systems</button>
   </div>
  </section>
 </div>
 <section class="options">
  <div><h2>OBD logging</h2><p>{obd.active?'Disconnect OBD to edit':'Choose before connecting'}</p></div>
  {#if obd.active}<span>{extras||"Basic engine data only"}</span>{:else}<LoggingOptions {obd} {disabled}/>{/if}
 </section>
 {#if !logging}
 <p class="record-note"><Icon name="record" size={15}/>Recording starts automatically when you connect.</p>
 <div class="offline">
  {#if session.has_recording}
   <button class="button secondary" disabled={disabled} onclick={review}><Icon name="clock" size={16}/>Review last recording</button>
  {/if}
  <button class="button quiet" {disabled} onclick={openFile}><Icon name="folder" size={17}/>Open recording</button>
  <button class="button quiet" {disabled} onclick={demo}><Icon name="play" size={17}/>Try the demo</button>
 </div>
 {/if}
</section>
<style>
 .connections{max-width:988px;margin:clamp(0px,calc((100vh - 680px)*.28),92px) auto 16px;font-size:14px}
 .intro,.heading,.actions,.options,.record-note,.picker,.status,.offline,.actions button{display:flex;align-items:center}
 .intro{position:relative;margin:0 0 20px;min-height:145px}
 .art{position:absolute;right:-1%;width:48%;pointer-events:none}
 .model{text-transform:uppercase;font-weight:700;font-size:11px;letter-spacing:1.45px;color:var(--accent)}
 .model span{margin-left:9px;border-left:1px solid var(--control-line);padding-left:12px;color:var(--muted)}
 h1{font-size:36px;letter-spacing:-1.2px;font-weight:710;line-height:1.15;margin:8px 0}
 p,.options span{color:var(--muted)}
 .adapters{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:18px}
 .adapter,.options{background:var(--surface);border:1px solid var(--line);border-radius:14px;box-shadow:0 2px 4px #14283f04;min-width:0}
 .adapter{--pad:22px;display:flex;flex-direction:column;padding:var(--pad) var(--pad) 0;gap:21px}
 .heading{gap:12px}
 .symbol{display:grid;place-items:center;width:42px;height:42px;flex:none;color:var(--accent);background:var(--accent-bg);border-radius:11px}
 h2{font-size:18px;font-weight:670;letter-spacing:-.4px;line-height:1.4}
 .heading p{font-size:13px}
 .status{margin-left:auto;color:var(--muted);font-size:12px;gap:7px;line-height:1.25;max-width:42%}
 .status::before{content:'';width:7px;height:7px;border-radius:50%;background:var(--inactive);flex:none}
 .online{color:var(--accent);font-weight:600}.online::before{background:currentColor}
 .picker{gap:7px}
 .picker .button{height:38px;min-width:110px;padding:0 10px}
 .actions{margin:auto calc(0px - var(--pad)) 0;padding:10px var(--pad);border-top:1px solid var(--divider);justify-content:space-between;background:var(--soft);border-radius:0 0 14px 14px;gap:6px}
 .actions span{font-size:12px;color:var(--muted)}
 .actions button{gap:8px;min-height:36px;color:var(--accent);font-weight:640;border-radius:7px}
 .actions button:disabled{color:var(--subtle);opacity:1;font-weight:540}
 .actions button:enabled:hover{text-decoration:underline;text-underline-offset:4px}
 .actions .scan{padding:0 12px;background:var(--primary);color:white;font-size:13px}
 .actions .scan:enabled:hover{background:var(--primary-hover);text-decoration:none}
 .actions .scan:disabled{background:var(--track)}
 .options{margin-top:16px;gap:16px 28px;padding:16px 22px;justify-content:space-between}
 .options h2{font-size:14px;letter-spacing:0}
 .options p,.record-note,.options span{font-size:12px}
 .record-note{gap:7px;margin:14px 2px 0}
 .offline{border-top:1px solid var(--line);margin-top:26px;padding-top:14px;gap:6px;flex-wrap:wrap}
 .offline .quiet:first-child{margin-left:-12px}
 .actions .open{padding:0 10px;border:1px solid var(--control-line);font-size:13px;color:var(--ink)}
 .actions .open:enabled:hover{background:var(--inset);text-decoration:none}
 @media(max-width:910px),(max-height:700px){
  .intro{min-height:114px;margin-bottom:14px}.art{width:45%}
  h1{font-size:30px}.intro p{font-size:13px}
  .adapter{--pad:16px;gap:15px}.adapters{gap:12px}
  .options{margin-top:12px;padding:12px 16px;gap:10px}
  .actions{padding-block:8px}.actions .open,.actions .scan{padding:0 8px;font-size:12px}
  .offline{margin-top:14px;padding-top:9px}
 }
 @media(max-height:700px){.art{max-width:350px}}
 @media(max-width:754px){.adapters{grid-template-columns:1fr}.intro p{max-width:52vw}.options{flex-wrap:wrap}.status{max-width:38%}}
 @media(max-width:500px){.art{display:none}.intro p{max-width:none}.actions{flex-wrap:wrap}}
</style>
