<script lang="ts">
 import type {ChartSource} from './chartData';
 let {source}:{source:ChartSource}=$props();
 const label=$derived(source==='mixed'?'Gas ECU + OBD':source==='obd'?'OBD adapter':'Gas ECU');
</script>

<span class="chart-source" class:obd={source==='obd'} aria-label={`Data source: ${label}`}>{label}</span>

<style>
 .chart-source{flex-shrink:0;white-space:nowrap;border:1px solid var(--accent-line);border-radius:999px;padding:2px 7px;background:var(--accent-bg);color:var(--accent);font-size:10px;font-weight:600;line-height:16px}
 .chart-source.obd{border-color:var(--info-line);background:var(--info-bg);color:var(--info)}
</style>
