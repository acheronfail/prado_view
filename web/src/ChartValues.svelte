<script lang="ts">
 import {signalColor} from './appearance';
 import {metricValue,type Metric} from './chartData';
 import {channelName,colors,type Sample} from './types';
 let {sample,visible,metrics,unit='ms',fuel='petrol'}:{sample?:Sample;visible:Set<string>;metrics?:Metric[];unit?:string;fuel?:'petrol'|'gas'}=$props();
 const values=$derived(metrics?metrics.filter(m=>visible.has(m.key)).map(m=>({label:m.label,color:m.color,value:sample?metricValue(sample,m.key):null})):sample?.channels.filter(c=>visible.has(c.id)).map(c=>({label:`Bank ${c.group} · ${channelName(c)}`,color:colors[c.id],value:fuel==='gas'&&sample.mode!=='gas'?(['gas','petrol','waiting','inactive'].includes(sample.mode)?'Off':null):c[fuel]}))??[]);
 function format(value:number|string|null){return typeof value==='string'?value:value===null||!Number.isFinite(value)?'—':unit==='on/off'?(value===1?'On':'Off'):`${value.toFixed(unit==='rpm'||unit==='°C'||unit==='km/h'?0:2)} ${unit}`;}
</script>
{#each values as value}
 <span class="reading" title={value.label}><i style:background={$signalColor(value.color)}></i><span>{value.label}</span> <b>{format(value.value)}</b></span>
{:else}<span>—</span>{/each}
<style>
 .reading{display:inline-flex;align-items:center;gap:5px;margin-left:12px;color:var(--subtle)}
 .reading:first-child{margin-left:0}.reading i{width:6px;height:6px;border-radius:50%;flex-shrink:0}.reading b{color:var(--ink);font-weight:600}
</style>
