<script lang="ts">
 import {dark,signalColor} from './appearance';
 import {onMount} from 'svelte';
 import {chartSeries,elapsedLabel,metricSeries,metricValue,metricTimestamp,fuelStates,fuelModeAtTime,isFuelMode,type Metric,type ChartEvent,type FuelMode,type FuelSegment,type PressureLimitSegment} from './chartData';
 import {tooltipPosition} from './tooltip';
 import uPlot from 'uplot';
 import 'uplot/dist/uPlot.min.css';
 import {colors,channelName,type Sample,type Marker} from './types';
 const dateTimeFormat=new Intl.DateTimeFormat(undefined,{
  year:'numeric',month:'short',day:'numeric',hour:'2-digit',minute:'2-digit',second:'2-digit',
  hourCycle:'h23',timeZoneName:'short',
 });
 let {samples,ids,visible,fuel='petrol',metrics,unit='ms',compact=false,label,events=[],userMarkers=[],fuelPeriods,pressureLimits=[],showFuelState=true,started,bounds,yRange,onZoom,onPan,onMarker,onTouchMarker}: {
  samples:Sample[];ids:string[];visible:Set<string>;fuel?:'petrol'|'gas';metrics?:Metric[];unit?:string;compact?:boolean;label?:string;
  events?:ChartEvent[];userMarkers?:Marker[];fuelPeriods:FuelSegment[];pressureLimits?:PressureLimitSegment[];showFuelState?:boolean;started:number;bounds:[number,number];yRange:[number,number];
  onZoom:(b:[number,number])=>void;onPan:(fraction:number)=>boolean;onMarker?:(time:number)=>void;onTouchMarker?:(time:number)=>void
 }=$props();
 let host:HTMLDivElement;
 let graph:uPlot|undefined;
 let mounted=$state(false),inside=$state(false),anchor=$state({x:0,y:0}),hostBounds=$state({left:0,top:0,width:0,height:0}),viewport=$state({width:0,height:0});
 let hover=$state.raw<{sample:Sample;time:number;mode?:FuelMode|'inactive'}|null>(null);
 let tooltip=$state<HTMLDivElement>(),tooltipHeight=$state(180);
 let signature='';let height=$state(160),holding=$state(false);
 let inspectionPointer=$state<number|null>(null);
 let markers:ChartEvent[]=[];
 let savedMarkers:Marker[]=[];
 let periods:FuelSegment[]=[];
 let limits:PressureLimitSegment[]=[];
 let plottedSamples:Sample[]=[];
 function updateTooltip(u:uPlot){
  const {idx,left,top}=u.cursor;
  const sample=idx==null?undefined:plottedSamples[idx];
  if(!sample||left==null||top==null||left<0){
   hover=null;
   return;
  }
  const time=u.posToVal(left,'x');
  // The nearest reading supplies the values, but the strip changes at the
  // transition timestamp. Use the cursor time to select the same interval.
  const exactSample=Math.round(time*1000)===Date.parse(sample.time);
  const sampledMode=isFuelMode(sample.mode)||sample.mode==='inactive'?sample.mode:undefined;
  hover={sample,time,mode:fuelModeAtTime(periods,time)??(exactSample?sampledMode:undefined)};
  const box=host.getBoundingClientRect(),plot=u.over.getBoundingClientRect();
  hostBounds={left:box.left,top:box.top,width:box.width,height:box.height};
  viewport={width:window.innerWidth,height:window.innerHeight};
  anchor={x:plot.left-box.left+left,y:plot.top-box.top+top};
 }
 function drawFuelState(u:uPlot){
  if(!showFuelState)return;
  const ctx=u.ctx,box=u.bbox,ratio=uPlot.pxRatio;
  const top=box.top-21*ratio,height=16*ratio;
  ctx.save();
  ctx.fillStyle=$dark?'#25313c':'#f2f4f6';
  ctx.fillRect(box.left,top,box.width,height);
  ctx.font=`700 ${10*ratio}px system-ui`;
  ctx.textBaseline='middle';
  ctx.textAlign='center';
  for(const period of periods){
   const state=fuelStates[period.mode];
   const left=Math.round(u.valToPos(period.from,'x',true));
   const right=Math.round(u.valToPos(period.to,'x',true));
   const width=right-left;
   if(width<=0)continue;
   ctx.fillStyle=$signalColor(state.fill);
   ctx.fillRect(left,top,width,height);
   if(period.mode==='waiting'){
    ctx.save();
    ctx.beginPath();
    ctx.rect(left,top,width,height);
    ctx.clip();
    ctx.strokeStyle=$signalColor('#8a4b06')+'50';
    ctx.lineWidth=ratio;
    ctx.beginPath();
    for(let x=left-height;x<right;x+=5*ratio){
     ctx.moveTo(x,top+height);
     ctx.lineTo(x+height,top);
    }
    ctx.stroke();
    ctx.restore();
   }
   if(ctx.measureText(state.label).width+12*ratio<width){
    ctx.fillStyle=$signalColor(state.ink);
    ctx.fillText(state.label,(left+right)/2,top+height/2);
   }
  }
  ctx.restore();
 }
 function drawEvents(u:uPlot){
  const ctx=u.ctx,box=u.bbox,ratio=uPlot.pxRatio;
  ctx.save();ctx.beginPath();ctx.rect(box.left,box.top,box.width,box.height);ctx.clip();
  ctx.font=`${10*ratio}px system-ui`;ctx.textBaseline='top';ctx.textAlign='left';let right=-Infinity;
  for(const e of markers){
   const x=Math.round(u.valToPos(e.time,'x',true));if(!Number.isFinite(x))continue;
   ctx.strokeStyle=e.fuelMode?$signalColor(fuelStates[e.fuelMode].ink)+'88':'#a8b3bd';
   ctx.lineWidth=ratio;ctx.setLineDash([3*ratio,4*ratio]);ctx.beginPath();ctx.moveTo(x,box.top);ctx.lineTo(x,box.top+box.height);ctx.stroke();
   if(e.fuelMode)continue;
   const width=ctx.measureText(e.label).width+8*ratio,left=Math.min(x+4*ratio,box.left+box.width-width);
   if(left<right+12*ratio)continue;
   ctx.setLineDash([]);ctx.fillStyle=$dark?'#19212aed':'rgba(255,255,255,.92)';ctx.fillRect(left-2*ratio,box.top,width,13*ratio);ctx.fillStyle=$dark?'#c4d1dd':'#526271';ctx.fillText(e.label,left+2*ratio,box.top+ratio);right=left+width;
  }
  ctx.setLineDash([]);ctx.strokeStyle=$dark?'#ffab74':'#c05a33';ctx.lineWidth=2*ratio;
  const noteEnds=[-Infinity,-Infinity,-Infinity];
  for(const marker of savedMarkers){
   const time=Date.parse(marker.time)/1000;
   if(time<u.scales.x.min!||time>u.scales.x.max!)continue;
   const x=Math.round(u.valToPos(time,'x',true));
   ctx.beginPath();ctx.moveTo(x,box.top);ctx.lineTo(x,box.top+box.height);ctx.stroke();
   if(marker.description){
    // Keep long notes inside the plot; full text is also in the marker list.
    const maxWidth=Math.min(200*ratio,box.width-8*ratio);
    const characters=Array.from(marker.description);
    let text=characters.join('');
    while(characters.length&&ctx.measureText(text).width>maxWidth){characters.pop();text=characters.join('')+'…';}
    const width=ctx.measureText(text).width+8*ratio;
    const left=Math.max(box.left,Math.min(x+4*ratio,box.left+box.width-width));
    const lane=noteEnds.findIndex(end=>left>end+4*ratio);
    if(lane<0)continue;
    noteEnds[lane]=left+width;
    const top=box.top+(16+lane*17)*ratio;
    ctx.fillStyle=$dark?'#49311df5':'rgba(255,246,241,.96)';ctx.fillRect(left,top,width,15*ratio);
    ctx.fillStyle=$dark?'#ffc37f':'#934628';ctx.fillText(text,left+4*ratio,top+2*ratio);
   }
  }
  ctx.restore();
 }
 function drawPressureLimits(u:uPlot){
  if(!limits.length)return;
  const {ctx,bbox:box}=u,ratio=uPlot.pxRatio;
  ctx.save();
  ctx.beginPath();ctx.rect(box.left,box.top,box.width,box.height);ctx.clip();
  ctx.strokeStyle=$dark?'#b6c6d7':'#748291';ctx.lineWidth=ratio;
  ctx.lineCap='round';ctx.setLineDash([ratio,4*ratio]);
  ctx.beginPath();
  for(const {bar,from,to} of limits){
   const y=u.valToPos(bar,'y',true);
   ctx.moveTo(u.valToPos(from,'x',true),y);
   ctx.lineTo(u.valToPos(to,'x',true),y);
  }
  ctx.stroke();
  ctx.restore();
 }
 const integerUnits=$derived(unit==='°C'||unit==='rpm'||unit==='km/h');
 const tooltipHeaderWidth=220;
 const tooltipWidth=$derived(metrics?270:tooltipHeaderWidth);
 const placement=$derived(tooltipPosition(anchor,hostBounds,viewport,{width:tooltipWidth,height:tooltipHeight}));
 $effect(()=>{if(!tooltip)return;const measure=()=>tooltipHeight=tooltip!.offsetHeight;const observer=new ResizeObserver(measure);observer.observe(tooltip);measure();return()=>observer.disconnect();});
 onMount(()=>{
  mounted=true;
  let downAt:{x:number;y:number}|null=null;
  let markerTap:{x:number;y:number;startedAt:number;plot:HTMLElement}|null=null;
  const tapSlop=8,tapDuration=500;
  function down(event:MouseEvent){
   if(event.button!==0)return;
   event.preventDefault();
   downAt=graph?.over.contains(event.target as Node)?{x:event.clientX,y:event.clientY}:null;
   holding=true;
  }
  const up=(event:MouseEvent)=>{
   holding=false;
   const point=downAt;downAt=null;
   const u=graph;
   if(!point||!u||!onMarker||!u.over.contains(event.target as Node)||Math.hypot(event.clientX-point.x,event.clientY-point.y)>5)return;
   const plot=u.over.getBoundingClientRect(),left=event.clientX-plot.left;
   if(left>=0&&left<=plot.width)onMarker(u.posToVal(left,'x'));
  };
  function inspectPointer(event:PointerEvent){
   if(event.pointerId!==inspectionPointer||!graph)return;
   if(markerTap&&Math.hypot(event.clientX-markerTap.x,event.clientY-markerTap.y)>tapSlop)markerTap=null;
   const plot=graph.over.getBoundingClientRect();
   if(!plot.width||!plot.height)return;
   const left=Math.max(0,Math.min(plot.width,event.clientX-plot.left));
   const top=Math.max(0,Math.min(plot.height,event.clientY-plot.top));
   graph.setCursor({left,top});
  }
  function startInspection(event:PointerEvent){
   const plot=graph?.over;
   if(event.pointerType==='mouse'||!plot?.contains(event.target as Node))return;
   // Suppress the compatibility mouse events that uPlot and markers use.
   event.preventDefault();
   if(inspectionPointer!==null){markerTap=null;return;}
   if(!event.isPrimary||event.button!==0||holding)return;
   plot.setPointerCapture(event.pointerId);
   inspectionPointer=event.pointerId;
   markerTap=onTouchMarker?{x:event.clientX,y:event.clientY,startedAt:event.timeStamp,plot}:null;
   inspectPointer(event);
  }
  function endInspection(event:PointerEvent){
   if(event.pointerId!==inspectionPointer)return;
   inspectionPointer=null;
   const tap=markerTap,u=graph;
   markerTap=null;
   u?.setCursor({left:-10,top:-10});
   if(event.type!=='pointerup'||!tap||!u||tap.plot!==u.over||!onTouchMarker)return;
   if(event.timeStamp-tap.startedAt>=tapDuration||Math.hypot(event.clientX-tap.x,event.clientY-tap.y)>tapSlop)return;
   const plot=u.over.getBoundingClientRect(),left=event.clientX-plot.left,top=event.clientY-plot.top;
   if(left>=0&&left<plot.width&&top>=0&&top<plot.height)onTouchMarker(u.posToVal(left,'x'));
  }
  function contextMenu(event:MouseEvent){
   if(inspectionPointer!==null||(event instanceof PointerEvent&&['touch','pen'].includes(event.pointerType))){
    markerTap=null;
    event.preventDefault();
   }
  }
  function wheel(event:WheelEvent){
   if(holding||event.ctrlKey||event.metaKey||event.altKey)return;
   const {deltaMode,deltaX,deltaY,shiftKey}=event;
   if(!shiftKey&&Math.abs(deltaX)<=Math.abs(deltaY))return;
   const delta=shiftKey&&!deltaX?deltaY:deltaX;
   const u=graph;
   if(!u)return;
   const width=u.over.clientWidth;
   if(!delta||!width)return;
   const pixelsPerUnit=deltaMode===WheelEvent.DOM_DELTA_PAGE?width:deltaMode===WheelEvent.DOM_DELTA_LINE?16:1;
   if(!onPan(delta*pixelsPerUnit/width))return;
   event.preventDefault();
   // A wheel gesture can arrive without a preceding mousemove.
   const plot=u.over.getBoundingClientRect();
   const left=event.clientX-plot.left,top=event.clientY-plot.top;
   if(left>=0&&left<width&&top>=0&&top<plot.height&&(left!==u.cursor.left||top!==u.cursor.top)){
    u.setCursor({left,top});
   }
  }
  host.addEventListener('mousedown',down);
  host.addEventListener('pointerdown',startInspection);
  host.addEventListener('pointermove',inspectPointer);
  host.addEventListener('lostpointercapture',endInspection);
  host.addEventListener('contextmenu',contextMenu);
  host.addEventListener('wheel',wheel,{passive:false});
  window.addEventListener('mouseup',up);
  window.addEventListener('pointerup',endInspection);
  window.addEventListener('pointercancel',endInspection);
  return()=>{
   host.removeEventListener('mousedown',down);
   host.removeEventListener('pointerdown',startInspection);
   host.removeEventListener('pointermove',inspectPointer);
   host.removeEventListener('lostpointercapture',endInspection);
   host.removeEventListener('contextmenu',contextMenu);
   host.removeEventListener('wheel',wheel);
   window.removeEventListener('mouseup',up);
   window.removeEventListener('pointerup',endInspection);
   window.removeEventListener('pointercancel',endInspection);
   graph?.destroy();graph=undefined;
  };
 });
 $effect(()=>{
  if(holding||!mounted||!host)return;
  markers=events;
  savedMarkers=userMarkers;
  periods=fuelPeriods;
  limits=pressureLimits;
  const order=($dark?'dark:':'light:')+(metrics?metrics.map(m=>m.key+m.color).join(','):ids.join(','));
  if(!graph||order!==signature){
   graph?.destroy();signature=order;
   graph=new uPlot({width:Math.max(200,host.clientWidth),height,padding:[27,20,0,0],legend:{show:false},
    scales:{x:{time:false,auto:false},y:{auto:false}},
    axes:[{stroke:$dark?'#aebfce':'#6f7b88',grid:{show:false},ticks:{show:false},gap:10,size:28,space:82,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>elapsedLabel(v-started,bounds[1]-bounds[0]<2?3:bounds[1]-bounds[0]<10?1:0))},{stroke:$dark?'#aebfce':'#6f7b88',grid:{stroke:$dark?'#31404e':'#edf0f3',width:1},ticks:{show:false},gap:10,size:44,font:'11px system-ui',values:(_u,vals)=>vals.map(v=>unit==='on/off'?(v===0?'Off':v===1?'On':''):v.toFixed(integerUnits?0:1))}],
    series:[{},...ids.map((id,i)=>({label:metrics?.[i]?.label??id,stroke:$signalColor(metrics?.[i]?.color??colors[id]??'#667788'),width:1.8,paths:unit==='on/off'?uPlot.paths.stepped!({align:1}):undefined,spanGaps:false,points:{show:false}}))],
    cursor:{
     y:false,
     sync:{key:'telemetry',scales:['x',null],filters:{pub:type=>type==='mousemove'}},
     bind:{dblclick:()=>null},
     drag:{x:true,y:false,setScale:false},
     points:{size:6},focus:{prox:24},
    },
    hooks:{draw:[drawPressureLimits,drawEvents,drawFuelState],setCursor:[updateTooltip],setSelect:[u=>{if(u.select.width>6){onZoom([u.posToVal(u.select.left,'x'),u.posToVal(u.select.left+u.select.width,'x')]);u.setSelect({left:0,top:0,width:0,height:0},false);}}]},
   },[[],...ids.map(()=>[])],host);
  }
  const data=(metrics?metricSeries(samples,metrics,visible):chartSeries(samples,ids,visible,fuel)) as uPlot.AlignedData;
  plottedSamples=samples;
  graph.batch((u:uPlot)=>{
   // Refresh the cursor after replacing data, even if both scales are unchanged.
   u.setData(data);
   ids.forEach((id,i)=>{if(u.series[i+1].show!==visible.has(id))u.setSeries(i+1,{show:visible.has(id)},false);});
   u.setScale('x',{min:bounds[0],max:bounds[1]});
   u.setScale('y',{min:yRange[0],max:yRange[1]});
  });
 });
 $effect(()=>{
  if(!mounted||!host)return;
  const resize=()=>{height=compact&&window.innerWidth<=980?130:Math.max(145,Math.min(200,Math.floor(window.innerHeight/5)));if(graph&&host.clientWidth>0)graph.setSize({width:host.clientWidth,height});};const ro=new ResizeObserver(resize);ro.observe(host);window.addEventListener('resize',resize);resize();return()=>{ro.disconnect();window.removeEventListener('resize',resize);};
 });
</script>
<div class="chart-host" style:height={`${height}px`} bind:this={host} onpointerenter={event=>{if(event.pointerType==='mouse')inside=true;}} onpointerleave={event=>{if(event.pointerType==='mouse')inside=false;}} role="img" aria-label={label??`${fuel==='gas'?'Gas':'Petrol'} injection timing chart, milliseconds over time`}>
 {#if (inside||inspectionPointer!==null)&&hover&&!holding}
  {@const hovered=hover.sample}
  {@const hoveredTime=hover.time}
  {@const timeLabel=elapsedLabel(hoveredTime-started,3)}
  {@const cursorDate=new Date(Math.round(hoveredTime*1000))}
  {@const state=hover.mode&&hover.mode!=='inactive'?fuelStates[hover.mode]:undefined}
  <div class="chart-tooltip" bind:this={tooltip} style:left={`${placement.left}px`} style:top={`${placement.top}px`} style:width={`${placement.width}px`}>
   {#key cursorDate.getTime()}
    <time class="chart-tooltip-date" datetime={cursorDate.toISOString()}>{dateTimeFormat.format(cursorDate)}</time>
   {/key}
   <strong class="chart-tooltip-heading" class:stacked={placement.width<tooltipHeaderWidth}>
    {#key timeLabel}
     <span class="chart-tooltip-time">{timeLabel}</span>
    {/key}
    {#if showFuelState}<span class="chart-tooltip-fuel">
     <span class="fuel-state-swatch" class:waiting={hover.mode==='waiting'} style:background-color={state?$signalColor(state.fill):undefined} aria-hidden="true"></span>
     {state?.label??(hover.mode==='inactive'?'ECU inactive':'Fuel state unavailable')}
    </span>{/if}
   </strong>
   {#each userMarkers.filter(m=>m.description&&Math.abs(Date.parse(m.time)/1000-hoveredTime)<=8*(bounds[1]-bounds[0])/Math.max(1,hostBounds.width-64)) as marker (marker.id)}
    <p class="chart-marker-note">{marker.description}</p>
   {/each}
   {#if metrics?.some(m=>m.key==='stft_bank1_pct'||m.key==='stft_bank2_pct')&&hovered.engine}
    <p class="chart-tooltip-date">OBD cycle started {dateTimeFormat.format(new Date(hovered.engine.time))}. Banks polled sequentially.</p>
   {/if}
   {#if metrics}{#each metrics.filter(m=>visible.has(m.key)) as m}{@const measured=metricTimestamp(hovered,m.key)}<div><span><i style:background={$signalColor(m.color)}></i>{m.label}</span><b>{unit==='on/off'?(metricValue(hovered,m.key)===null?'—':metricValue(hovered,m.key)===1?'On':'Off'):metricValue(hovered,m.key)?.toFixed(integerUnits?0:2)??'—'}<small> {unit==='on/off'?'':unit}</small></b></div>{#if measured&&['ltft_bank1_pct','ltft_bank2_pct','coolant_c','ac_compressor','vehicle_speed_kmh'].includes(m.key)}<small class="chart-tooltip-date">Sampled {new Date(measured).toLocaleTimeString()}</small>{/if}{/each}
    {@const limit=pressureLimits.find(({from,to})=>from<=hoveredTime&&hoveredTime<to)}
    {#if limit}<div><span>Low gas pressure</span><b>{limit.bar.toFixed(3)}<small> bar</small></b></div>{/if}
   {:else}{#each ids.filter(id=>visible.has(id)) as id}
    {@const c=hovered.channels.find(c=>c.id===id)}
    {@const color=$signalColor(colors[id]??'#667788')}
    <div class="injector-timing-row">
     <span><i style:background={color}></i>{c?`Bank ${c.group} • ${channelName(c)}`:id}</span>
     <span class="injector-timing-leader" style:color={color} aria-hidden="true"></span>
     <b>{fuel==='gas'&&hover.mode!=='gas'?(hover.mode?'Off':'—'):c?.[fuel]?.toFixed(2)??'—'}<small> ms</small></b>
    </div>
   {/each}{/if}
  </div>
 {/if}
</div>
<style>
 .chart-host :global(.u-over){touch-action:pan-y pinch-zoom}
</style>
