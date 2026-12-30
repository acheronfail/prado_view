<script lang="ts">
 import type {Snippet} from 'svelte';
 import ChartSource from './ChartSource.svelte';
 import Icon from './Icon.svelte';
 import {chartCollapse} from './chart-collapse';
 import type {ChartSource as Source} from './chartData';
 let {title,source,summary,heading,children}:{title:string;source:Source;summary:Snippet;heading:Snippet;children:Snippet}=$props();
 // The mixed Temperature chart inherits the existing Gas ECU chart preference.
 const id=$derived(`${source==='mixed'?'gas':source}:${title}`);
 const collapsed=$derived($chartCollapse.charts[id]??$chartCollapse.allCollapsed);
 const contentId=$props.id();
</script>
<div class="chart-panel" class:collapsed>
 <div class="chart-heading">
  <h2><button class="chart-disclosure" aria-expanded={!collapsed} aria-controls={contentId} title="Expand/collapse chart · Alt/Option-click to toggle all charts" onclick={event=>chartCollapse.toggle(id,event.altKey)}>
   <span class="chart-chevron" class:closed={collapsed}><Icon name="chevron" size={16}/></span>{title}
  </button></h2>
  {#if collapsed}
   <ChartSource {source}/><span class="chart-current">{@render summary()}</span>
  {:else}
   {@render heading()}<ChartSource {source}/>
  {/if}
 </div>
 <div id={contentId} hidden={collapsed}>
  {#if !collapsed}{@render children()}{/if}
 </div>
</div>
<style>
 .chart-disclosure{display:flex;align-items:center;gap:6px;padding:3px 0;border:0;background:transparent;color:inherit;font:inherit;text-align:left}
 .chart-chevron{display:flex;color:var(--subtle)}
 .chart-chevron.closed{transform:rotate(-90deg)}
 .chart-panel.collapsed{padding-bottom:13px}
 .collapsed .chart-heading{flex-wrap:nowrap;margin-bottom:0}
 .collapsed h2{flex-shrink:0}
 .chart-current{margin-left:auto;min-width:0;overflow-x:auto;white-space:nowrap;font-size:11px;font-variant-numeric:tabular-nums;scrollbar-width:thin}
 @media(max-width:760px){.chart-panel.collapsed{padding-bottom:10px}.collapsed .chart-heading{gap:6px}}
</style>
