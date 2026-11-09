<script lang="ts" module>
 export type InjectionFilter={rpm:number[];time_ms:number[];values:number[][];release:number[];maximum_ms:number};
</script>
<script lang="ts">
 let {settings,reference}:{settings:InjectionFilter;reference?:InjectionFilter}=$props();
 let version=$state<'before'|'after'>('after');
 const current=$derived(version==='before'&&reference?reference:settings);
 const changed=(r:number,c:number)=>!!reference&&settings.values[r]?.[c]!==reference.values[r]?.[c];
 const shade=(value:number)=>`rgba(53,134,111,${.025+.15*Math.min(1,Math.max(0,value)/51)})`;
</script>

<details class="filter">
 <summary>Petrol injection filter</summary>
 <div class="content">
  <div class="tools"><h2>Filter value</h2>{#if reference}<div class="versions" aria-label="Injection filter comparison"><button class:chosen={version==='before'} onclick={()=>version='before'}>Before</button><button class:chosen={version==='after'} onclick={()=>version='after'}>After</button></div>{/if}</div>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll this wide table.) -->
  <div class="scroll" tabindex="0" role="region" aria-label="Petrol injection filter map">
   <table><thead><tr><th scope="col">ms / RPM</th>{#each current.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody>
    {#each current.values as row,r}<tr><th scope="row">{current.time_ms[r].toFixed(3)}</th>{#each row as value,c}<td class:changed={changed(r,c)} style:background={shade(value)} title={`${current.time_ms[r].toFixed(3)} ms · ${current.rpm[c]} RPM · Filter value ${value.toFixed(1)}`}>{value.toFixed(1)}</td>{/each}</tr>{/each}
   </tbody></table>
  </div>
  <details class="advanced"><summary>Release and time limit</summary>
   <div class="limit"><span>Maximum injection time</span><strong>{current.maximum_ms.toFixed(2)} <small>ms</small></strong></div>
   <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll this wide table.) -->
  <div class="scroll" tabindex="0" role="region" aria-label="Petrol injection release curve"><table><thead><tr><th scope="col">RPM</th>{#each current.rpm as rpm}<th scope="col">{rpm}</th>{/each}</tr></thead><tbody><tr><th scope="row">Release value</th>{#each current.release as value,c}<td class:changed={!!reference&&settings.release[c]!==reference.release[c]}>{value}</td>{/each}</tr></tbody></table></div>
  </details>
 </div>
</details>

<style>
 .filter{background:#fff;border:1px solid #e0e6eb;border-radius:9px;margin-bottom:20px}summary{padding:18px 20px;cursor:pointer;font-size:14px;font-weight:600;color:#42545f}.content{padding:0 20px 20px}.tools{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:14px;min-height:32px}h2{font-size:12px;font-weight:500;color:#73838e;margin:0}.versions{display:flex;border:1px solid #dce4e8;border-radius:6px;padding:2px}.versions button{font:inherit;font-size:12px;border:0;border-radius:4px;background:none;color:#73838e;padding:6px 10px;cursor:pointer}.versions button.chosen{background:#eaf5f1;color:#28755e}.scroll{overflow-x:auto;border:1px solid #e5ebee;border-radius:6px}.scroll:focus-visible{outline:2px solid #35866f;outline-offset:3px}table{border-collapse:separate;border-spacing:0;width:100%;min-width:750px;font-size:12px;font-variant-numeric:tabular-nums;text-align:right}th,td{padding:10px 9px;border-bottom:1px solid #edf0f3;border-right:1px solid #edf0f3;white-space:nowrap;font-weight:400}th{background:#f7f9fa;color:#73838e}th:first-child{position:sticky;left:0;z-index:1;text-align:left;min-width:91px}td{color:#405b50}.changed{box-shadow:inset 0 -2px #35866f;font-weight:650}tr:last-child td,tr:last-child th{border-bottom:0}tr>:last-child{border-right:0}.advanced{margin-top:18px}.advanced summary{padding:8px 0;font-size:12px;font-weight:500;color:#73838e}.limit{display:flex;justify-content:space-between;align-items:center;font-size:12px;margin:14px 0 18px;max-width:330px;color:#647781}.limit strong{font-size:14px;font-weight:500;color:#405b50}small{font-size:11px;font-weight:400;color:#81909b}@media(max-width:760px){.content{padding:0 16px 16px}summary{padding:16px}}
</style>
