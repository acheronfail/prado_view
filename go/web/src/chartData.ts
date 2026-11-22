import {modeName,channelName,type Sample,type InjectorAction} from './types.ts';

export const fuelStates={
 gas:{label:'On gas',ink:'#0b684f',fill:'#b5e4d3'},
 petrol:{label:'On petrol',ink:'#50418d',fill:'#dcd2f7'},
 waiting:{label:'Switching to gas',ink:'#8a4b06',fill:'#f9dfac'},
};
export type FuelMode=keyof typeof fuelStates;
export type FuelSegment={mode:FuelMode;from:number;to:number};
export type PressureLimitSegment={bar:number;from:number;to:number};
export type ChartAction=Pick<InjectorAction,'kind'|'time'|'completed_at'|'operation'|'channel'|'result'>;
export type ChartEvent={time:number;label:string;fuelMode?:FuelMode};
const maxSampleGapSeconds=1;

export function isFuelMode(mode:string):mode is FuelMode {
 return Object.prototype.hasOwnProperty.call(fuelStates,mode);
}

export function fuelSegments(samples:Sample[],[start,end]:[number,number]):FuelSegment[] {
 const segments:FuelSegment[]=[];
 for(let i=0;i+1<samples.length;i++){
  const from=Date.parse(samples[i].time)/1000;
  const to=Date.parse(samples[i+1].time)/1000;
  if(from>=end)break;
  const mode=samples[i].mode;
  // Leave sampling gaps and periods with no reported fuel state blank.
  if(to<=start||!(to>from&&to-from<=maxSampleGapSeconds)||!isFuelMode(mode))continue;
  const previous=segments[segments.length-1];
  if(previous?.mode===mode&&previous.to===from){
   previous.to=Math.min(to,end);
  }else{
   segments.push({mode,from:Math.max(from,start),to:Math.min(to,end)});
  }
 }
 return segments;
}

export function fuelModeAtTime(periods:FuelSegment[],time:number):FuelMode|undefined {
 return periods.find(period=>period.from<=time&&time<period.to)?.mode;
}

export function pressureLimitSegments(samples:Sample[],[start,end]:[number,number]):PressureLimitSegment[] {
 const segments:PressureLimitSegment[]=[];
 for(let i=0;i+1<samples.length;i++){
  const sample=samples[i],bar=sample.low_gas_pressure;
  const from=Date.parse(sample.time)/1000,to=Date.parse(samples[i+1].time)/1000;
  if(from>=end)break;
  if(to<=start||!(to>from&&to-from<=maxSampleGapSeconds)||bar===undefined||!Number.isFinite(bar)||bar<=0)continue;
  const previous=segments[segments.length-1];
  if(previous?.bar===bar&&previous.to===from)previous.to=Math.min(to,end);
  else segments.push({bar,from:Math.max(from,start),to:Math.min(to,end)});
 }
 return segments;
}

// A mode change after a sampling gap has no observed transition time. Leave
// that interval unmarked instead of implying the switch happened at reconnect.
export function chartEvents(samples:Sample[],actions:ChartAction[],bounds:[number,number]):ChartEvent[]{
 const events:ChartEvent[]=[];
 for(let i=1;i<samples.length;i++){
  const time=Date.parse(samples[i].time)/1000,previous=Date.parse(samples[i-1].time)/1000;
  const mode=samples[i].mode;
  if(time>previous&&time-previous<=maxSampleGapSeconds&&mode!==samples[i-1].mode){
   events.push(isFuelMode(mode)?{time,label:fuelStates[mode].label,fuelMode:mode}:{time,label:modeName(mode)});
  }
 }
 for(const a of actions){
  if(a.result!=='verified')continue;
  const time=Date.parse(a.kind==='calibration_action'&&a.completed_at?a.completed_at:a.time)/1000;
  if(a.kind==='diagnosis_action'&&a.operation==='reset_emergency_starts'){events.push({time,label:'Used starts reset'});continue;}
  if(a.kind==='diagnosis_action'&&a.operation==='clear_faults'){events.push({time,label:'Fault clear'});continue;}
  if(a.kind==='calibration_action'){if(!a.completed_at)continue;events.push({time,label:'Calibration completed'});continue;}
  if(a.kind==='configuration_action'){events.push({time,label:({restore_configuration:'Configuration loaded',change_strategy:'Engine strategy changed',reset_map:'Calibration map reset',capture_level_empty:'Empty level captured',capture_level_full:'Full level captured',calibrate_level:'Gas level calibrated'} as Record<string,string>)[a.operation]??'Changeover settings'});continue;}
  const slot=['A','B','C','D','E','F','G','H','I','L'].indexOf(a.channel??'');
  if(slot<0||a.kind!=='injector_action')continue;
  const channel=channelName({group:[1,1,1,1,2,2,2,2,1,2][slot],name:['A','B','C','D','A','B','C','D','E','E'][slot]});
  events.push({time,label:a.operation==='start'?`${channel} → petrol`:`${channel} → gas`});
 }
 return events.filter(e=>Number.isFinite(e.time)&&e.time>=bounds[0]&&e.time<=bounds[1]).sort((a,b)=>a.time-b.time);
}

export type MetricKey='pressure'|'map'|'reducer'|'gas_temp'|'battery'|'rpm'|'stft_bank1_pct'|'stft_bank2_pct'|'ltft_bank1_pct'|'ltft_bank2_pct'|'coolant_c'|'ac_compressor'|'vehicle_speed_kmh';
export type Metric={key:MetricKey;label:string;color:string};
export type ChartSource='gas'|'obd'|'mixed';
export const engineCoolantMetric:Metric={key:'coolant_c',label:'Engine coolant',color:'#b34372'};
export const metricGroups={
 fuelTrim:{source:'obd',title:'Short-term fuel trim',unit:'%',series:[{key:'stft_bank1_pct',label:'Bank 1',color:'#3976d2'},{key:'stft_bank2_pct',label:'Bank 2',color:'#c26b19'}]},
 longTermTrim:{source:'obd',title:'Long-term fuel trim',unit:'%',series:[{key:'ltft_bank1_pct',label:'Bank 1',color:'#3976d2'},{key:'ltft_bank2_pct',label:'Bank 2',color:'#c26b19'}]},
 vehicleSpeed:{source:'obd',title:'Vehicle speed',unit:'km/h',series:[{key:'vehicle_speed_kmh',label:'Vehicle speed',color:'#19748a'}]},
 compressor:{source:'obd',title:'A/C compressor',unit:'on/off',series:[{key:'ac_compressor',label:'Clutch',color:'#0d8c84'}]},
 pressure:{source:'gas',title:'Pressure',unit:'bar',series:[{key:'pressure',label:'Gas above manifold',color:'#12856b'},{key:'map',label:'Manifold',color:'#3976d2'}]},
 rpm:{source:'gas',title:'Engine speed',unit:'rpm',series:[{key:'rpm',label:'Engine speed',color:'#6454a4'}]},
 temperature:{source:'mixed',title:'Temperature',unit:'°C',series:[{key:'reducer',label:'Reducer',color:'#d38819'},{key:'gas_temp',label:'Gas',color:'#3976d2'},engineCoolantMetric]},
 battery:{source:'gas',title:'Battery voltage',unit:'V',series:[{key:'battery',label:'Battery',color:'#12856b'}]},
} satisfies Record<string,{source:ChartSource;title:string;unit:string;series:Metric[]}>;
const slowOBDFields={
 ltft_bank1_pct:'ltft_bank1',
 ltft_bank2_pct:'ltft_bank2',
 coolant_c:'coolant',
 vehicle_speed_kmh:'vehicle_speed',
} as const;
function isSlowOBDMetric(key:MetricKey):key is keyof typeof slowOBDFields {
 return key in slowOBDFields;
}
export function metricTimestamp(sample:Sample,key:MetricKey):string|undefined {
 if(key==='ac_compressor')return sample.engine?.ac_compressor?.time;
 if(isSlowOBDMetric(key))return sample.engine?.[slowOBDFields[key]]?.time;
 if(key==='stft_bank1_pct'||key==='stft_bank2_pct')return sample.engine?.time;
 return sample.time;
}
export function metricValue(sample:Sample,key:MetricKey):number|null {
 if(key==='ac_compressor'){
  const reading=sample.engine?.ac_compressor;
  const age=reading?Date.parse(sample.time)-Date.parse(reading.time):NaN;
  return reading&&typeof reading.on==='boolean'&&age>=0&&age<=5000?(reading.on?1:0):null;
 }
 if(isSlowOBDMetric(key)){
  const field=slowOBDFields[key];
  const reading=sample.engine?.[field];
  const age=reading?Date.parse(sample.time)-Date.parse(reading.time):NaN;
  return reading&&age>=0&&age<=(field==='coolant'?30000:15000)&&Number.isFinite(reading.value)?reading.value:null;
 }
 if(key==='stft_bank1_pct' ||key==='stft_bank2_pct'){
  const engine=sample.engine;
  const age=engine?Date.parse(sample.time)-Date.parse(engine.time):NaN;
  const value=engine?.[key];
  return age>=0&&age<=5000&&typeof value==='number'&&Number.isFinite(value)?value:null;
 }
 const value=sample[key];
 return !sample.engine_only&&sample.mode!=='inactive'&&typeof value==='number'&&Number.isFinite(value)?value:null;
}
// A long configuration read pauses sampling. Break the line at its first
// resumed sample instead of drawing an invented trajectory through the pause.
function followsGap(samples:Sample[],i:number):boolean {
 return i>0&&Date.parse(samples[i].time)-Date.parse(samples[i-1].time)>1000;
}
export function metricSeries(samples:Sample[],metrics:Metric[],visible:Set<string>):(number|null)[][] {
 return [samples.map(s=>Date.parse(s.time)/1000),...metrics.map(m=>samples.map((s,i)=>!followsGap(samples,i)&&visible.has(m.key)?metricValue(s,m.key):null))];
}
export function metricRange(samples:Sample[],metrics:Metric[],visible:Set<string>,unit:string,references:PressureLimitSegment[]=[]):[number,number] {
 if(unit==='on/off')return [-.1,1.1];
 let lo=Infinity,hi=-Infinity;
 for(const s of samples)for(const m of metrics){const value=visible.has(m.key)?metricValue(s,m.key):null;if(value!==null){lo=Math.min(lo,value);hi=Math.max(hi,value);}}
 for(const {bar} of references){lo=Math.min(lo,bar);hi=Math.max(hi,bar);}
 if(lo===Infinity)return unit==='rpm'?[0,1000]:unit==='km/h'?[0,10]:unit==='°C'?[0,100]:unit==='V'?[0,16]:unit==='%'?[-10,10]:[0,2];
 const step=unit==='rpm'?100:unit==='°C'||unit==='km/h'?1:unit==='V'?.5:unit==='%'?1:.1;
 const pad=Math.max(step,(hi-lo)*.15);
 return [unit==='°C'||unit==='%'?Math.floor((lo-pad)/step)*step:Math.max(0,Math.floor((lo-pad)/step)*step),Math.ceil((hi+pad)/step)*step];
}

export function elapsedLabel(seconds:number,precision=0):string {
 const unit=10**precision;
 const rounded=Math.round(Math.max(0,seconds)*unit);
 const hours=Math.floor(rounded/(3600*unit));
 const minutes=Math.floor(rounded/(60*unit))%60;
 const remainder=(rounded%(60*unit))/unit;
 return `${hours?`${hours}h `:''}${hours||minutes?`${minutes}m `:''}${remainder.toFixed(precision)}s`;
}

export function chartSeries(samples:Sample[],ids:string[],visible:Set<string>,fuel:'petrol'|'gas'):(number|null)[][] {
 return [samples.map(s=>Date.parse(s.time)/1000),...ids.map(id=>samples.map((s,i)=>{
  if(followsGap(samples,i)||!visible.has(id)||(fuel==='gas'&&s.mode!=='gas'))return null;
  return s.channels.find(c=>c.id===id)?.[fuel]??null;
 }))];
}
