<script lang="ts">
 import {signalColor} from './appearance';
 import Chart from './Chart.svelte';
 import ChartPanel from './ChartPanel.svelte';
 import ChartValues from './ChartValues.svelte';
 import Icon from './Icon.svelte';
 import type {EngineSample} from './types';
 import {obdChartSamples} from './obd-history';
 import {engineCoolantMetric,metricGroups,metricRange,metricValue} from './chartData';
 let {history,live}:{history:EngineSample[];live:boolean}=$props();
 let windowSeconds=$state(60),paused=$state(false),frozen=$state.raw<EngineSample[]>([]),zoom=$state<[number,number]|null>(null);
 const coolant={title:'Engine coolant',unit:metricGroups.temperature.unit,series:[engineCoolantMetric]};
 const groups=[metricGroups.fuelTrim,metricGroups.longTermTrim,metricGroups.vehicleSpeed,coolant,metricGroups.compressor];
 const ids=groups.flatMap(group=>group.series.map(m=>m.key));
 let visible=$state(new Set<string>(ids));
 const selectedHistory=$derived(paused?frozen:history);
 const samples=$derived(obdChartSamples(selectedHistory));
 const started=$derived(history.length?Date.parse(history[0].time)/1000:Date.now()/1000);
 const end=$derived(samples.length?Date.parse(samples[samples.length-1].time)/1000:started);
 const bounds=$derived<[number,number]>(zoom??[Math.max(started,end-windowSeconds),Math.max(started+5,end)]);
 const display=$derived(samples.filter(s=>{const time=Date.parse(s.time)/1000;return time>=bounds[0]&&time<=bounds[1];}));
 const plots=$derived(groups.filter(group=>group===metricGroups.fuelTrim||samples.some(s=>group.series.some(m=>metricValue(s,m.key)!==null))).map(group=>({...group,ids:group.series.map(m=>m.key),yRange:metricRange(display,group.series,visible,group.unit)})));
 function toggle(key:string){const next=new Set(visible);if(next.has(key))next.delete(key);else next.add(key);visible=next;}
 function reset(){paused=false;zoom=null;frozen=[];}
 function pause(){if(paused)reset();else{frozen=history;paused=true;}}
 function inspect(next:[number,number]){if(!paused)frozen=history;paused=true;zoom=next;}
 function pan(fraction:number){
  if(!zoom)return false;
  const width=zoom[1]-zoom[0],last=history.length?Date.parse(history[history.length-1].time)/1000:started;
  const start=Math.max(started,Math.min(last-width,zoom[0]+width*fraction));
  zoom=[start,start+width];return true;
 }
</script>
<section aria-label="OBD telemetry charts">
 <div class="section-heading"><h1>Engine telemetry</h1><div class="chart-controls">
  <label class="window-control"><span class="sr-only">OBD chart window</span><select aria-label="OBD chart window" bind:value={windowSeconds} onchange={reset}><option value={15}>15 seconds</option><option value={60}>1 minute</option><option value={300}>5 minutes</option><option value={1800}>30 minutes</option></select></label>
  <button class="button secondary view-button" class:paused onclick={()=>live?pause():reset()} disabled={!history.length||(!live&&!paused&&!zoom)}><Icon name={paused?'play':'pause'} size={16}/>{!live?'Reset view':paused?'Resume live':'Pause view'}</button>
 </div></div>
 {#each plots as plot (plot.title)}
 <ChartPanel title={plot.title} source="obd">
 {#snippet summary()}<ChartValues sample={display[display.length-1]} {visible} metrics={plot.series} unit={plot.unit}/>{/snippet}
 {#snippet heading()}
  <div class="channel-toggles">{#each plot.series as metric}<button class="channel-toggle signal-toggle" class:off={!visible.has(metric.key)} aria-label={`OBD signal ${metric.label}`} aria-pressed={visible.has(metric.key)} onclick={()=>toggle(metric.key)}><i style:background={$signalColor(metric.color)}></i>{metric.label}{#if visible.has(metric.key)}<Icon name="check" size={12}/>{/if}</button>{/each}</div><span class="unit">{plot.unit}</span>
 {/snippet}
 <Chart metrics={plot.series} ids={plot.ids} {visible} samples={display} unit={plot.unit} label={`OBD ${plot.title.toLowerCase()} over time, ${plot.unit}`} fuelPeriods={[]} showFuelState={false} {started} {bounds} yRange={plot.yRange} onZoom={inspect} onPan={pan}/>
 {#if !history.length}<div class="chart-empty">Waiting for OBD readings</div>{:else if !plot.ids.some(id=>visible.has(id))}<div class="chart-empty">Select a signal to plot</div>{:else if !display.length}<div class="chart-empty">No readings in this period</div>{/if}
 </ChartPanel>
 {/each}
 <p class="obd-chart-caption">{!history.length?'Waiting for OBD readings':paused?'View paused':live?'Live OBD readings':'Retained OBD readings'} · {history.length.toLocaleString()} samples</p>
</section>
<style>.obd-chart-caption{font-size:11px;color:var(--subtle);margin:8px 0 18px}</style>
