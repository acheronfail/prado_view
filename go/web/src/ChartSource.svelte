<script lang="ts">
 let {source}:{source:'gas'|'obd'}=$props();
 const label=$derived(source==='obd'?'OBD adapter':'Gas ECU');
</script>

<span class="chart-source" class:obd={source==='obd'} aria-label={`Data source: ${label}`}>{label}</span>

<style>
 .chart-source{flex-shrink:0;white-space:nowrap;border:1px solid #c8ded6;border-radius:999px;padding:2px 7px;background:#eef7f3;color:#326653;font-size:10px;font-weight:600;line-height:16px}
 .chart-source.obd{border-color:#cfddec;background:#f0f5fb;color:#496b91}
</style>
