<script lang="ts">
 import Appearance from './Appearance.svelte';
 import Icon from './Icon.svelte';
 import OBDPicker from './OBDPicker.svelte';
 import type {OBDConnection} from './obd-connection.svelte';
 import type {State} from './types';
 import {active} from './types';
 import {workspaceAccess} from './connection-status';
 let {obd,session,ports,device=$bindable(),disabled,refresh,toggleGas,inspect,diagnose,demo,openFile}:{
  obd:OBDConnection;session:State;ports:string[];device:string;disabled:boolean;
  refresh:()=>void;toggleGas:()=>void;inspect:()=>void;diagnose:(scan?:boolean)=>void;demo:()=>void;openFile:()=>void;
 }=$props();
 const gas=$derived(active(session.status));
 const access=$derived(workspaceAccess(session,obd.available?obd.state:{status:'disconnected'},true,obd.now));
 const logging=$derived(gas||obd.active);
 const gasStatus=$derived(session.status==='connecting'?'Connecting…':session.status==='stopping'?'Disconnecting…':gas?(session.simulated?'Demo':'Connected'):'Disconnected');
</script>
<section class="connections" aria-labelledby="connections-title">
 <div class="title-row"><h1 id="connections-title">Connections</h1><Appearance/></div>
 <p class="intro">Connect the gas ECU for LPG, the OBD adapter for Diagnostics, or both for combined logging.</p>
 <div class="grid-pair">
  <section class="adapter">
   <div class="heading"><span class="symbol"><Icon name="plug"/></span><h2>Gas ECU</h2><span class:online={access.lpg} class="status">{gasStatus}</span></div>
   <p>AEB2001N · USB</p>
   <div class="picker">
    <select aria-label="USB adapter" bind:value={device} disabled={disabled||gas||!ports.length}>
     {#if !ports.length}<option value="">No USB adapter found</option>{/if}
     {#each ports as port}<option value={port}>{port.replace(/^\/dev\/(cu\.)?/,'')}</option>{/each}
    </select>
    <button class="icon-button" aria-label="Refresh USB adapters" onclick={refresh} disabled={disabled||gas}><Icon name="refresh" size={17}/></button>
    <button class="button secondary" onclick={toggleGas} disabled={disabled||session.status==='stopping'||(!gas&&!device)}>{gas?'Disconnect':'Connect'}</button>
   </div>
  </section>
  <section class="adapter">
   <div class="heading"><span class="symbol"><Icon name="bluetooth"/></span><h2>OBD adapter</h2><span class:online={access.diagnostics} class="status">{obd.status}</span></div>
   <p>OBD-AUS · Bluetooth</p>
   <OBDPicker {obd} {disabled}/>
   <details>
    <summary>Engine logging options</summary>
    <label><input type="checkbox" bind:checked={obd.diagnostics} disabled={disabled||obd.active}/>Long-term trims, coolant and vehicle speed</label>
    <label><input type="checkbox" bind:checked={obd.compressor} disabled={disabled||obd.active}/>A/C compressor status</label>
   </details>
  </section>
 </div>
 <p class="record-note" aria-live="polite"><Icon name="record" size={16}/>{session.recording?'Recording now. Disconnect to finish and review the recording.':'Recording starts automatically when you connect.'}</p>
 <div class="choose">
  <h2>Choose a workspace</h2>
  <button class="button primary" disabled={disabled||!access.diagnostics||!!obd.state.inspection||obd.vehicleScan?.state==='running'}
   title="Park with the ignition on and diagnostic jumper removed. Reads OBD systems without clearing codes."
   onclick={()=>diagnose(true)}><Icon name="diagnostics" size={16}/>Read all systems</button>
 </div>
 <div class="grid-pair">
  <button aria-label="LPG" class="workspace lpg" disabled={disabled||!access.lpg} aria-describedby="lpg-hint" onclick={inspect}>
   <Icon name="chart" size={26}/><span><strong>LPG</strong><small id="lpg-hint">{access.lpg?'Inspect live data and ECU settings.':'Connect the gas ECU to inspect live data.'}</small></span><Icon name="arrow"/>
  </button>
  <button aria-label="Diagnostics" class="workspace" disabled={disabled||!access.diagnostics} aria-describedby="diagnostics-hint" onclick={()=>diagnose()}>
   <Icon name="diagnostics" size={26}/><span><strong>Diagnostics</strong><small id="diagnostics-hint">{access.diagnostics?'Read sensors, fault codes and other ECUs.':'Connect OBD to inspect the vehicle.'}</small></span><Icon name="arrow"/>
  </button>
 </div>
 <div class="offline">
  {#if session.has_recording&&!logging}
   <button class="button quiet" disabled={disabled} onclick={inspect}><Icon name="chart" size={17}/>Review last recording</button>
  {/if}
  <button class="button quiet" disabled={disabled||logging} onclick={demo}><Icon name="play" size={17}/>Try the demo</button>
  <button class="button quiet" disabled={disabled||logging} onclick={openFile}><Icon name="folder" size={18}/>Open recording</button>
 </div>
</section>
<style>
 .title-row{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap}
 .connections{max-width:940px;margin:clamp(12px,6vh,70px) auto 24px}
 h1{font-size:30px;letter-spacing:-1px;font-weight:720;line-height:1.2}
 .intro,.adapter p,.record-note,details{color:var(--muted);font-size:14px}
 .intro{margin:8px 0 24px}
 .grid-pair{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}
 .adapter,.workspace{background:var(--surface);border:1px solid var(--line);border-radius:14px;padding:22px;box-shadow:0 2px 5px #18243104;min-width:0}
 .heading,.picker,.record-note,.offline,label,.workspace,.symbol{display:flex;align-items:center}
 .heading{gap:10px;flex-wrap:wrap}
 .symbol{border-radius:9px;width:34px;height:34px;justify-content:center;background:var(--inset);color:var(--text)}
 h2{font-size:17px;font-weight:660;letter-spacing:-.35px}
 .status{margin-left:auto;color:var(--muted);font-size:12px;display:flex;align-items:center;gap:6px}
 .status::before{content:"";width:7px;height:7px;border-radius:50%;background:var(--inactive)}
 .online{color:var(--accent)}.online::before{background:currentColor}
 .adapter p{font-size:13px;margin:12px 0 8px}
 .picker{gap:7px;flex-wrap:wrap}
 select{flex:1;min-width:115px;border:1px solid var(--line);border-radius:7px;padding:0 28px 0 10px;height:40px;font-size:13px}
 details{margin-top:13px;font-size:13px}summary{cursor:pointer}label{gap:7px;margin-top:10px}input{accent-color:var(--accent)}
 .record-note{gap:7px;font-size:13px;margin:12px 0 32px}
 .choose{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-bottom:12px}
 .choose .button{height:36px;padding:0 14px;font-size:13px}
 .workspace{gap:16px;text-align:left;color:var(--text)}
 .workspace span{flex:1}
 strong{display:block;font-weight:680;font-size:19px;letter-spacing:-.4px}
 small{display:block;margin-top:4px;color:var(--muted);font-size:13px;line-height:1.45}
 .workspace:hover:enabled{border-color:var(--primary);background:var(--accent-bg)}
 .workspace:disabled{opacity:1;background:var(--inset);color:var(--muted);border-color:var(--line);box-shadow:none}
 .workspace:disabled small{color:var(--muted)}
 .workspace:disabled :global(svg:last-child){opacity:.45}
 .lpg{background:var(--primary);color:#fff;border-color:var(--primary)}
 .lpg small{color:#ebfffa}.lpg:hover:enabled{background:var(--primary-hover)}
 .offline{justify-content:center;margin-top:18px;flex-wrap:wrap}
 @media(max-width:900px),(max-height:710px){.connections{margin-top:6px}.adapter,.workspace{padding:15px}.intro{margin-bottom:16px}.record-note{margin-bottom:20px}.offline{margin-top:10px}}
 @media(max-width:775px){.grid-pair{grid-template-columns:1fr}.status{font-size:11px}}
</style>
