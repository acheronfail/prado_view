<script lang="ts">
 import {startingFields,type MonofuelSettings,type MonofuelValues} from './monofuel';
 let {settings,editing,values=$bindable()}:{settings:MonofuelSettings;editing:boolean;values:MonofuelValues}=$props();
</script>
{#snippet fields(group:string)}
 <dl>{#each startingFields.filter(f=>f.group===group) as f}{#if settings.values[f.name]!==undefined}<div><dt><label for={'starting-'+f.name}>{f.label}</label></dt><dd>
 {#if editing&&settings.can_edit}<span><input id={'starting-'+f.name} type="number" min={f.min} max={f.max} step={f.step} bind:value={values[f.name]}/>{#if f.unit}<small>{f.unit}</small>{/if}
 {#if f.unit==='°C'&&values[f.name]!==settings.values[f.name]}{@const option=settings.temperature_options?.find(o=>o.celsius===values[f.name])}{#if option&&option.actual!==values[f.name]}<small class="preview">Stored as {option.actual} °C</small>{/if}{/if}</span>
 {:else}{settings.values[f.name]}{#if f.unit}<small>{f.unit}</small>{/if}{/if}
 </dd></div>{/if}{/each}</dl>
{/snippet}
{@render fields('priming')}
<details><summary>Stand-alone starting</summary>{@render fields('limits')}</details>
<details><summary>Starting filter</summary>{@render fields('filter')}</details>
<style>
 dl{margin:0}dl>div{display:flex;justify-content:space-between;align-items:center;gap:12px;min-height:50px;border-bottom:1px solid var(--divider)}dt{font-size:12px;color:var(--subtle)}dd{display:flex;align-items:center;gap:6px;margin:0;font-size:13px;color:var(--text);font-variant-numeric:tabular-nums}small{font-size:11px;color:var(--subtle)}span{text-align:right}span small{margin-left:6px}.preview{display:block;margin:5px 0!important}input{font:inherit;color:inherit;background:var(--surface);border:1px solid var(--line);border-radius:5px;padding:7px 9px;width:100px;text-align:right}details{margin-top:16px}summary{font-size:12px;color:var(--subtle);cursor:pointer}
</style>
