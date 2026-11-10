<script lang="ts">
 import {onMount} from 'svelte';
 import {chartSeries,elapsedLabel,metricSeries,metricValue,type Metric,type ChartEvent} from './chartData';
 import {tooltipPosition} from './tooltip';
 import uPlot from 'uplot';
 import 'uplot/dist/uPlot.min.css';
 import {colors,channelName,modeName,type Sample} from './types';
 let {samples,ids,visible,fuel='petrol',metrics,unit='ms',compact=false,label,events=[],started,bounds,yRange,onZoom}: {samples:Sample[];ids:string[];visible:Set<string>;fuel?:'petrol'|'gas';metrics?:Metric[];unit?:string;compact?:boolean;label?:string;events?:ChartEvent[];started:number;bounds:[number,number];yRange:[number,number];onZoom:(b:[number,number])=>void}=$props();
 let host:HTMLDivElement;
 let graph:uPlot|undefined;
 let mounted=$state(false),hover=$state<number|null>(null),inside=$state(false),anchor=$state({x:0,y:0}),hostBounds=$state({left:0,top:0,width:0,height:0}),viewport=$state({width:0,height:0});
 let tooltip=$state<HTMLDivElement>(),tooltipHeight=$state(180);
 let signature='';let height=$state(160),holding=$state(false);
 let markers:ChartEvent[]=[];
 function drawEvents(u:uPlot){
  const ctx=u.ctx,box=u.bbox,ratio=uPlot.pxRatio;
  ctx.save();ctx.beginPath();ctx.rect(box.left,box.top,box.width,box.height);ctx.clip();
  ctx.font=`${10*ratio}px system-ui`;ctx.textBaseline='top';ctx.textAlign='left';let right=-Infinity;
  for(const e of markers){
   const x=Math.round(u.valToPos(e.time,'x',true));if(!Number.isFinite(x))continue;
   ctx.strokeStyle='#a8b3bd';ctx.lineWidth=ratio;ctx.setLineDash([3*ratio,4*ratio]);ctx.beginPath();ctx.moveTo(x,box.top);ctx.lineTo(x,box.top+box.height);ctx.stroke();
   const width=ctx.measureText(e.label).width+8*ratio,left=Math.min(x+4*ratio,box.left+box.width-width);
   if(left<right+12*ratio)continue;
   ctx.setLineDash([]);ctx.fillStyle='rgba(255,255,255,.92)';ctx.fillRect(left-2*ratio,box.top,width,13*ratio);ctx.fillStyle='#526271';ctx.fillText(e.label,left+2*ratio,box.top+ratio);right=left+width;
  }
  ctx.restore();
 }
 const integerUnits=$derived(unit==='°C'||unit==='rpm');
 const tooltipWidth=$derived(metrics?270:180);
 const placement=$derived(tooltipPosition(anchor,hostBounds,viewport,{width:tooltipWidth,height:tooltipHeight}));
 $effect(()=>{if(!tooltip)return;const measure=()=>tooltipHeight=tooltip!.offsetHeight;const observer=new ResizeObserver(measure);observer.observe(tooltip);measure();return()=>observer.disconnect();});
 onMount(()=>{mounted=true;const down=()=>holding=true,up=()=>holding=false;host.addEventListener('mousedown',down);window.addEventListener('mouseup',up);return()=>{host.removeEventListener('mousedown',down);window.removeEventListener('mouseup',up);graph?.destroy();graph=undefined;};});
 $effect(()=>{
  if(holding||!mounted||!host)return;
  markers=events;
  const order=metrics?metrics.map(m=>m.key+m.color).join(','):ids.join(',');
  if(!graph||order!==signature){
   graph?.destroy();signature=order;
   graph=new uPlot({width:Math.max(200,host.clientWidth),height,padding:[12,20,0,0],legend:{show:false},
    scales:{x:{time:false,auto:false},y:{auto:false}},
    axes:[{stroke:'#6f7b88',grid:{show:false},ticks:{show:false},gap:10,size:28,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>elapsedLabel(v-started,bounds[1]-bounds[0]<2?2:bounds[1]-bounds[0]<10?1:0))},{stroke:'#6f7b88',grid:{stroke:'#edf0f3',width:1},ticks:{show:false},gap:10,size:44,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>v.toFixed(integerUnits?0:1))}],
    series:[{},...ids.map((id,i)=>({label:metrics?.[i]?.label??id,stroke:metrics?.[i]?.color??colors[id]??'#667788',width:1.8,spanGaps:false,points:{show:false}}))],
    cursor:{
     y:false,
     sync:{key:'telemetry',scales:['x',null],filters:{pub:type=>type==='mousemove'}},
     bind:{dblclick:()=>null},
     drag:{x:true,y:false,setScale:false},
     points:{size:6},focus:{prox:24},
    },
    hooks:{draw:[drawEvents],setCursor:[u=>{hover=u.cursor.idx??null;const box=host.getBoundingClientRect(),plot=u.over.getBoundingClientRect();hostBounds={left:box.left,top:box.top,width:box.width,height:box.height};viewport={width:window.innerWidth,height:window.innerHeight};anchor={x:plot.left-box.left+(u.cursor.left??0),y:plot.top-box.top+(u.cursor.top??0)};}],setSelect:[u=>{if(u.select.width>6){onZoom([u.posToVal(u.select.left,'x'),u.posToVal(u.select.left+u.select.width,'x')]);u.setSelect({left:0,top:0,width:0,height:0},false);}}]},
   },[[],...ids.map(()=>[])],host);
  }
  const data=(metrics?metricSeries(samples,metrics,visible):chartSeries(samples,ids,visible,fuel)) as uPlot.AlignedData;
  graph.batch(()=>{graph!.setData(data,false);ids.forEach((id,i)=>{if(graph!.series[i+1].show!==visible.has(id))graph!.setSeries(i+1,{show:visible.has(id)},false);});graph!.setScale('x',{min:bounds[0],max:bounds[1]});graph!.setScale('y',{min:yRange[0],max:yRange[1]});});
 });
 $effect(()=>{
  if(!mounted||!host)return;
  const resize=()=>{height=compact&&window.innerWidth<=980?130:Math.max(145,Math.min(200,Math.floor(window.innerHeight/5)));if(graph&&host.clientWidth>0)graph.setSize({width:host.clientWidth,height});};const ro=new ResizeObserver(resize);ro.observe(host);window.addEventListener('resize',resize);resize();return()=>{ro.disconnect();window.removeEventListener('resize',resize);};
 });
 const hovered=$derived(hover===null?null:samples[hover]);
</script>
<div class="chart-host" style:height={`${height}px`} bind:this={host} onmouseenter={()=>inside=true} onmouseleave={()=>inside=false} role="img" aria-label={label??`${fuel==='gas'?'Gas':'Petrol'} injection timing chart, milliseconds over time`}>
 {#if inside&&hovered&&!holding}
  <div class="chart-tooltip" bind:this={tooltip} style:left={`${placement.left}px`} style:top={`${placement.top}px`} style:width={`${placement.width}px`}>
   <strong>{elapsedLabel(Date.parse(hovered.time)/1000-started,3)} · {modeName(hovered.mode)}</strong>
   {#if metrics}{#each metrics.filter(m=>visible.has(m.key)) as m}<div><span><i style:background={m.color}></i>{m.label}</span><b>{metricValue(hovered,m.key)?.toFixed(integerUnits?0:2)??'—'}<small> {unit}</small></b></div>{/each}
   {:else}{#each ids.filter(id=>visible.has(id)) as id}
    {@const c=hovered.channels.find(c=>c.id===id)}
    <div><span><i style:background={colors[id]}></i>{c?channelName(c):id}</span><b>{fuel==='gas'&&hovered.mode!=='gas'?'Off':c?.[fuel]?.toFixed(2)??'—'}<small> ms</small></b></div>
   {/each}{/if}
  </div>
 {/if}
</div>
