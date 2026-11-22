<script lang="ts">
 import {onMount} from 'svelte';
 import type {OBDState} from './types';
 import Icon from './Icon.svelte';
 let {onState}:{onState?:(state:OBDState)=>void}=$props();
 type Device={id:string;name:string;rssi:number};
 let diagnostics=$state(true),compressor=$state(true);
 let devices=$state<Device[]>([]),scanning=$state(false);
 let obdState=$state<OBDState>({status:'disconnected'}),device=$state(''),error=$state(''),busy=$state(false),now=$state(Date.now());
 const active=$derived(['connecting','connected','stopping'].includes(obdState.status));
 const fresh=$derived(obdState.status==='connected'&&!!obdState.sample&&now-Date.parse(obdState.sample.time)<5000);
 const status=$derived(obdState.status==='connected'?(fresh?'Connected':'Waiting for data'):obdState.status==='connecting'?'Connecting…':obdState.status==='stopping'?'Disconnecting…':obdState.status==='error'?'Connection stopped':'Disconnected');
 async function request(path:string,body?:unknown){
  const response=await fetch(`api/obd${path}`,body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  if(!response.ok){const result=await response.json();throw new Error(result.error);}
  return response.status===202?null:response.json();
 }
 async function toggle(){
  busy=true;error='';
  try{await request(active?'/disconnect':'/connect',{device,diagnostics,compressor});await refresh();}catch(e){error=(e as Error).message;}finally{busy=false;}
 }
 async function refresh(){
  obdState=await request('');if(active&&obdState.compressor_enabled!==undefined)compressor=obdState.compressor_enabled;if(active&&obdState.diagnostics!==undefined)diagnostics=obdState.diagnostics;now=Date.now();onState?.(obdState);
  if(active&&obdState.device&&!devices.some(d=>d.id===obdState.device)){
   devices=[...devices,{id:obdState.device,name:'Connected OBD adapter',rssi:0}];device=obdState.device;
  }
 }
 async function scan(){
  if(scanning||active)return;
  scanning=true;error='';
  try{
   devices=await request('/scan',{});
   if(!devices.some(d=>d.id===device))device=devices.find(d=>d.name==='OBD-AUS')?.id??devices[0]?.id??'';
  }catch(e){error=(e as Error).message;}finally{scanning=false;}
 }
 onMount(()=>{
  let stopped=false,first=true,timer:ReturnType<typeof setTimeout>;
  async function poll(){try{await refresh();if(first){first=false;if(!active)void scan();}}catch(e){error=(e as Error).message;}if(!stopped)timer=setTimeout(poll,250);}
  void poll();
  return ()=>{stopped=true;clearTimeout(timer);};
 });
 const trim=(value:number|undefined)=>fresh&&value!==undefined?`${value>0?'+':''}${value.toFixed(1)}%`:'—';
 const loop=(bank:number)=>fresh?(obdState.sample?.fuel_system_status[bank]===2?'Closed loop':obdState.sample?.fuel_system_status[bank]===1?'Open loop':`Status ${obdState.sample?.fuel_system_status[bank]??0}`):'';
</script>
<section class="obd-panel" aria-label="Engine OBD readings">
 <div class="obd-controls"><strong>Engine OBD</strong><label><span class="sr-only">OBD Bluetooth adapter</span><select aria-label="OBD Bluetooth adapter" bind:value={device} disabled={active||busy||scanning||!devices.length}>{#if !devices.length}<option value="">{scanning?'Scanning…':'No OBD adapter found'}</option>{/if}{#each devices as adapter}<option value={adapter.id}>{adapter.name}{devices.filter(d=>d.name===adapter.name).length>1?` · ${adapter.id.slice(0,8)}`:''}</option>{/each}</select></label><button class="icon-button" aria-label="Scan for OBD adapters" title="Scan for OBD adapters" onclick={scan} disabled={active||busy||scanning}><Icon name="refresh" size={17}/></button><button class="button secondary" onclick={toggle} disabled={busy||scanning||obdState.status==='stopping'||(!active&&!device)}>{active?'Disconnect OBD':'Connect OBD'}</button><span role="status">{status}{#if fresh&&obdState.rate_hz} · {obdState.rate_hz.toFixed(1)} samples/s{/if}</span></div>
 <label class="diagnostic-option"><input type="checkbox" bind:checked={diagnostics} disabled={active||busy}/>Long-term trims, coolant and vehicle speed</label>
 <label class="diagnostic-option"><input type="checkbox" bind:checked={compressor} disabled={active||busy}/>A/C compressor status</label>
 {#if error||obdState.error}<p class="obd-error" role="alert">{error||obdState.error}</p>{/if}
 {#if obdState.sample}
  <div class="obd-readings"><span>Bank 1 STFT <b>{trim(obdState.sample.stft_bank1_pct)}</b><small>{loop(0)}</small></span><span>Bank 2 STFT <b>{trim(obdState.sample.stft_bank2_pct)}</b><small>{loop(1)}</small></span>{#if obdState.sample.rpm!==undefined}<span>Engine speed <b>{fresh?Math.round(obdState.sample.rpm):'—'}</b><small>rpm</small></span>{/if}
   {#if obdState.sample.vehicle_speed}
    {@const age=now-Date.parse(obdState.sample.vehicle_speed.time)}
    <span>Vehicle speed <b>{fresh&&age>=0&&age<=15000?obdState.sample.vehicle_speed.value:'—'}</b><small>km/h</small></span>
   {/if}
  </div>
 {/if}
 {#if active&&compressor}<p>A/C compressor: <strong>{fresh&&obdState.sample?.ac_compressor&&now-Date.parse(obdState.sample.ac_compressor.time)<=5000?(obdState.sample.ac_compressor.on?'On':'Off'):'Unknown'}</strong></p>{/if}
 {#if active}<p>Both trims each cycle · loop status roughly every 2 seconds · RPM from the gas ECU{#if diagnostics} · LTFT and vehicle speed about every 5 seconds, coolant every 10 seconds{/if}</p>{/if}
</section>
<style>
 .diagnostic-option{display:flex;align-items:center;gap:7px;margin-top:12px;font-size:12px;color:#617082}.diagnostic-option input{accent-color:#137e65}
 .obd-panel{border:1px solid #dce3ea;border-radius:12px;background:white;padding:14px 18px;margin:16px 0}.obd-controls{display:flex;gap:12px;align-items:center;flex-wrap:wrap}.obd-controls select{border:1px solid #dce3ea;border-radius:6px;padding:7px 10px;max-width:260px;min-width:170px;padding-right:28px}.obd-controls>span{font-size:13px;color:#617082}.obd-panel p{font-size:13px;color:#617082;margin:10px 0 0}.obd-panel .obd-error{color:#a12b32}.obd-readings{display:flex;gap:32px;flex-wrap:wrap;margin-top:12px}.obd-readings>span{font-size:13px;color:#617082}.obd-readings b{font-size:18px;color:#243343;margin-left:10px}.obd-readings small{margin-left:8px}
</style>
