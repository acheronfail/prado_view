<script lang="ts">
 import {onMount} from 'svelte';
 import {chartSeries,elapsedLabel} from './chartData';
 import uPlot from 'uplot';
 import 'uplot/dist/uPlot.min.css';
 import {colors,channelName,type Sample} from './types';
 let {samples,ids,visible,fuel,started,bounds,yRange,onZoom}: {samples:Sample[];ids:string[];visible:Set<string>;fuel:'petrol'|'gas';started:number;bounds:[number,number];yRange:[number,number];onZoom:(b:[number,number])=>void}=$props();
 let host:HTMLDivElement;
 let graph:uPlot|undefined;
 let mounted=$state(false),hover=$state<number|null>(null),inside=$state(false),hoverLeft=$state(0);
 let signature='';let height=$state(160),holding=$state(false);
 onMount(()=>{mounted=true;const down=()=>holding=true,up=()=>holding=false;host.addEventListener('mousedown',down);window.addEventListener('mouseup',up);return()=>{host.removeEventListener('mousedown',down);window.removeEventListener('mouseup',up);graph?.destroy();graph=undefined;};});
 $effect(()=>{
  if(holding||!mounted||!host)return;
  const order=ids.join(',');
  if(!graph||order!==signature){
   graph?.destroy();signature=order;
   graph=new uPlot({width:Math.max(200,host.clientWidth),height,padding:[12,20,0,0],legend:{show:false},
    scales:{x:{time:false,auto:false},y:{auto:false}},
    axes:[{stroke:'#6f7b88',grid:{show:false},ticks:{show:false},gap:10,size:28,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>elapsedLabel(v-started,bounds[1]-bounds[0]<2?2:bounds[1]-bounds[0]<10?1:0))},{stroke:'#6f7b88',grid:{stroke:'#edf0f3',width:1},ticks:{show:false},gap:10,size:44,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>v.toFixed(1))}],
    series:[{},...ids.map(id=>({label:id,stroke:colors[id]??'#667788',width:1.8,spanGaps:false,points:{show:false}}))],
    cursor:{sync:{key:'injectors'},drag:{x:true,y:false,setScale:false},points:{size:6},focus:{prox:24}},
    hooks:{setCursor:[u=>{hover=u.cursor.idx??null;hoverLeft=Math.min(Math.max((u.cursor.left??0)+50,50),host.clientWidth-160);}],setSelect:[u=>{if(u.select.width>6){onZoom([u.posToVal(u.select.left,'x'),u.posToVal(u.select.left+u.select.width,'x')]);u.setSelect({left:0,top:0,width:0,height:0},false);}}]},
   },[[],...ids.map(()=>[])],host);
  }
  const data=chartSeries(samples,ids,visible,fuel) as uPlot.AlignedData;
  graph.batch(()=>{graph!.setData(data,false);ids.forEach((id,i)=>{if(graph!.series[i+1].show!==visible.has(id))graph!.setSeries(i+1,{show:visible.has(id)},false);});graph!.setScale('x',{min:bounds[0],max:bounds[1]});graph!.setScale('y',{min:yRange[0],max:yRange[1]});});
 });
 $effect(()=>{
  if(!mounted||!host)return;
  const resize=()=>{height=window.innerWidth>760?Math.max(130,Math.min(280,Math.floor((window.innerHeight-540)/2))):190;if(graph&&host.clientWidth>0)graph.setSize({width:host.clientWidth,height});};const ro=new ResizeObserver(resize);ro.observe(host);window.addEventListener('resize',resize);resize();return()=>{ro.disconnect();window.removeEventListener('resize',resize);};
 });
 const hovered=$derived(hover===null?null:samples[hover]);
</script>
<div class="chart-host" style:height={`${height}px`} bind:this={host} onmouseenter={()=>inside=true} onmouseleave={()=>inside=false} role="img" aria-label={`${fuel==='gas'?'Gas':'Petrol'} injection timing chart, milliseconds over time`}>
 {#if inside&&hovered&&!holding}
  <div class="chart-tooltip" style:left={`${hoverLeft}px`}>
   <strong>{elapsedLabel(Date.parse(hovered.time)/1000-started,3)}</strong>
   {#each ids.filter(id=>visible.has(id)) as id}
    {@const c=hovered.channels.find(c=>c.id===id)}
    <div><span><i style:background={colors[id]}></i>{c?channelName(c):id}</span><b>{fuel==='gas'&&hovered.mode!=='gas'?'Off':c?.[fuel]?.toFixed(2)??'—'}<small> ms</small></b></div>
   {/each}
  </div>
 {/if}
</div>
