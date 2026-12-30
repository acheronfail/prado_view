<script lang="ts">
 import type {OBDConnection} from './obd-connection.svelte';
 let {obd,disabled}:{obd:OBDConnection;disabled:boolean}=$props();
</script>
<fieldset disabled={disabled||obd.active||obd.busy}>
 <legend class="sr-only">Engine logging</legend>
 <label><input type="checkbox" bind:checked={obd.diagnostics}/>Long-term trims, coolant and speed</label>
 <label><input type="checkbox" bind:checked={obd.compressor}/>A/C compressor</label>
</fieldset>
<style>
 fieldset,label{display:flex;align-items:center}
 fieldset{gap:8px 20px;flex-wrap:wrap;font-size:13px;color:var(--text)}
 label{gap:8px;cursor:pointer}
 input{width:16px;height:16px;accent-color:var(--primary);cursor:inherit}
 fieldset:disabled label{cursor:default;color:var(--muted)}
</style>
