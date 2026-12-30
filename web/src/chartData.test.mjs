import test from 'node:test';
import assert from 'node:assert/strict';
import {chartSeries,elapsedLabel,metricGroups,metricSeries,metricRange,metricTimestamp,chartEvents,fuelSegments,fuelModeAtTime,pressureLimitSegments} from './chartData.ts';

test('pressure limits follow recorded settings and leave unknown intervals blank',()=>{
 const point=(seconds,bar)=>({time:new Date(seconds*1000).toISOString(),low_gas_pressure:bar,mode:'gas',pressure:1.3});
 const samples=[point(0,.739),point(.25,.739),point(.5,.8),point(.75),point(1,.8),point(4,.8),point(4.25,.8)];
 const limits=pressureLimitSegments(samples,[.125,4.125]);
 assert.deepEqual(limits,[{bar:.739,from:.125,to:.5},{bar:.8,from:.5,to:.75},{bar:.8,from:4,to:4.125}]);
 assert.deepEqual(pressureLimitSegments([point(0),point(.25)],[0,1]),[]);
 assert.ok(metricRange(samples,metricGroups.pressure.series,new Set(['pressure']),'bar',limits)[0]<.739);
});

test('a gas-off interval stays a gap while petrol remains available',()=>{
 const point=mode=>({time:'2026-11-09T00:00:00Z',mode,channels:[{id:'A',group:1,name:'A',petrol:0,gas:4},{id:'E',group:2,name:'A',petrol:null,gas:null}]});
 const samples=['gas','petrol','waiting','inactive','gas'].map(point);
 const visible=new Set(['A','E']);
 assert.deepEqual(chartSeries(samples,['A','E'],visible,'gas').slice(1),[[4,null,null,null,4],[null,null,null,null,null]]);
 assert.deepEqual(chartSeries(samples,['A'],visible,'petrol')[1],[0,0,0,0,0]);
 assert.deepEqual(chartSeries(samples,['A'],new Set(),'gas')[1],[null,null,null,null,null]);
});

test('zoomed time ticks distinguish subsecond samples and carry over minutes',()=>{
 assert.deepEqual([1.2,1.4,1.6].map(v=>elapsedLabel(v,1)),['1.2s','1.4s','1.6s']);
 assert.equal(elapsedLabel(59.999,1),'1m 0.0s');
 assert.equal(elapsedLabel(-.001,2),'0.00s');
 assert.equal(elapsedLabel(154.25,2),'2m 34.25s');
 assert.equal(elapsedLabel(3599.9999,3),'1h 0m 0.000s');
});

test('sensor plots preserve unavailable values and inactive gaps without dropping zero',()=>{
 const point={time:'2026-11-09T00:00:00Z',mode:'petrol',channels:[],pressure:0,map:.4,reducer:-15,battery:12.4};
 const samples=[point,{...point,mode:'inactive'},{...point,gas_temp:25}];
 const visible=new Set(['pressure','map','reducer','gas_temp','battery']);
 assert.deepEqual(metricSeries(samples,metricGroups.pressure.series,visible).slice(1),[[0,null,0],[.4,null,.4]]);
 assert.deepEqual(metricSeries(samples,metricGroups.temperature.series,visible).slice(1),[[-15,null,-15],[null,null,25],[null,null,null]]);
 assert.deepEqual(metricSeries(samples,metricGroups.battery.series,new Set())[1],[null,null,null]);
 assert.ok(metricRange(samples,metricGroups.temperature.series,visible,'°C')[0]<-15);
 assert.deepEqual(metricRange([],metricGroups.temperature.series,visible,'°C'),[0,100]);
 assert.deepEqual(metricSeries([{...point,battery:NaN}],metricGroups.battery.series,visible)[1],[null]);
});

test('engine speed preserves active zero RPM and uses a nonnegative scale',()=>{
 const point={time:'2026-11-09T00:00:00Z',mode:'petrol',rpm:0};
 const samples=[point,{...point,mode:'inactive'},{...point,mode:'gas',rpm:2559}];
 const {series,unit}=metricGroups.rpm;
 const visible=new Set(['rpm']);
 assert.deepEqual(metricSeries(samples,series,visible)[1],[0,null,2559]);
 assert.deepEqual(metricRange(samples,series,visible,unit),[0,3000]);
});


test('event markers retain observed transitions and exclude unknown gap transitions',()=>{
 const point=(second,mode)=>({time:new Date(1762646400000+second*1000).toISOString(),mode,channels:[]});
 const samples=[point(0,'petrol'),point(.2,'gas'),point(.4,'gas'),point(.6,'waiting'),point(5,'petrol')];
 const start=Date.parse(samples[0].time)/1000;
 assert.deepEqual(chartEvents(samples,[],[start,start+10]).map(e=>e.label),['On gas','Switching to gas']);
 assert.deepEqual(chartEvents(samples,[],[start,start+10]).map(e=>e.fuelMode),['gas','waiting']);
 assert.deepEqual(chartEvents(samples,[],[start+.3,start+10]).map(e=>e.label),['Switching to gas']);
});

test('fuel segments merge adjacent readings and clip to the selected time window',()=>{
 const point=(seconds,mode)=>({time:new Date(seconds*1000).toISOString(),mode});
 const samples=[point(0,'petrol'),point(.25,'petrol'),point(.5,'waiting'),point(.75,'gas'),point(1,'gas')];
 assert.deepEqual(fuelSegments(samples,[.125,.875]),[
  {mode:'petrol',from:.125,to:.5},
  {mode:'waiting',from:.5,to:.75},
  {mode:'gas',from:.75,to:.875},
 ]);
});

test('fuel segments leave sampling gaps and inactive readings blank',()=>{
 const point=(seconds,mode)=>({time:new Date(seconds*1000).toISOString(),mode});
 const samples=[point(0,'gas'),point(.25,'gas'),point(2,'gas'),point(2.25,'inactive'),point(2.5,'petrol'),point(2.75,'petrol')];
 assert.deepEqual(fuelSegments(samples,[0,4]),[
  {mode:'gas',from:0,to:.25},
  {mode:'gas',from:2,to:2.25},
  {mode:'petrol',from:2.5,to:2.75},
 ]);
});

test('cursor fuel state changes at the same time as the strip and is unavailable in gaps',()=>{
 const periods=[
  {mode:'petrol',from:0,to:.5},
  {mode:'waiting',from:.5,to:.75},
  {mode:'gas',from:.75,to:1},
  {mode:'petrol',from:2,to:2.5},
 ];
 assert.deepEqual([.49,.5,.74,.75,1,1.5,2].map(time=>fuelModeAtTime(periods,time)),[
  'petrol','waiting','waiting','gas',undefined,undefined,'petrol',
 ]);
});

test('action markers preserve display mapping and exclude rejected/prepared or future events',()=>{
 const start=1762646400;
 const action=(second,kind,operation,channel,result='verified')=>({time:new Date((start+second)*1000).toISOString(),kind,operation,channel,result});
 const actions=[action(1,'injector_action','start','E'),action(2,'injector_action','timeout','E'),action(3,'diagnosis_action','clear_faults'),action(3,'diagnosis_action','clear_faults',undefined,'prepared'),action(4,'injector_action','start','A','rejected'),action(5,'injector_action','start','I'),action(6,'injector_action','start','L'),action(7,'injector_action','start','X')];
 assert.deepEqual(chartEvents([],actions,[start,start+4]).map(e=>e.label),["A' → petrol","A' → gas",'Fault clear']);
 assert.deepEqual(chartEvents([],actions,[start+5,start+8]).map(e=>e.label),['E → petrol',"E' → petrol"]);
});

test('used-start resets have a distinct verified maintenance marker',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 const actions=['prepared','rejected','unverified','verified'].map(result=>({time,kind:'diagnosis_action',operation:'reset_emergency_starts',result}));
 assert.deepEqual(chartEvents([],actions,[start,start+5]).map(e=>e.label),['Used starts reset']);
});


test('technician labels use letters and a prime for the second bank',async()=>{
 const {channelName}=await import('./types.ts');
 assert.equal(channelName({group:1,name:'A'}),'A');
 assert.equal(channelName({group:2,name:'A'}),"A'");
 assert.equal(channelName({group:2,name:'C'}),"C'");
});

 test('configuration sampling pauses break timing and sensor lines',()=>{
 const samples=[0,200,5000,5200].map(ms=>({time:new Date(1762646400000+ms).toISOString(),mode:'gas',pressure:1,channels:[{id:'A',petrol:3,gas:5}]}));
 assert.deepEqual(chartSeries(samples,['A'],new Set(['A']),'gas')[1],[5,5,null,5]);
 assert.deepEqual(metricSeries(samples,metricGroups.pressure.series,new Set(['pressure']))[1],[1,1,null,1]);
 });

test('verified changeover edits appear on the timeline without marking preparations',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 const base={time,kind:'configuration_action',operation:'changeover'};
 assert.deepEqual(chartEvents([],[{...base,result:'prepared'},{...base,result:'verified'},{...base,result:'unverified'}],[start,start+1]).map(e=>e.label),['Changeover settings']);
});

test('verified file loads have a distinct configuration marker',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 assert.deepEqual(chartEvents([],[{time,kind:'configuration_action',operation:'restore_configuration',result:'verified'}],[start,start+1]).map(e=>e.label),['Configuration loaded']);
});

 test('calibration markers use verified completion time and exclude cancelled runs',()=>{
 const time='2026-11-09T00:00:00Z',completed_at='2026-11-09T00:02:00Z',start=Date.parse(time)/1000;
 const base={time,completed_at,kind:'calibration_action',operation:'basic_calibration'};
 const events=chartEvents([],[{...base,result:'prepared'},{...base,result:'verified'},{...base,result:'cancelled'},{...base,result:'unverified'},{...base,result:'verified',completed_at:undefined}],[start,start+180]);
 assert.deepEqual(events,[{time:start+120,label:'Calibration completed'}]);
 });

test('level capture and applied calibration have distinct verified markers',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 const actions=['capture_level_empty','capture_level_full','calibrate_level'].flatMap(operation=>['prepared','verified','unverified'].map(result=>({time,kind:'configuration_action',operation,result})));
 assert.deepEqual(chartEvents([],actions,[start,start+1]).map(e=>e.label),['Empty level captured','Full level captured','Gas level calibrated']);
});

test('verified engine strategy changes have a distinct timeline marker',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 const base={time,kind:'configuration_action',operation:'change_strategy'};
 assert.deepEqual(chartEvents([],['prepared','verified','unverified'].map(result=>({...base,result})),[start,start+1]).map(e=>e.label),['Engine strategy changed']);
});


test('verified map resets have their own recording marker',()=>{
 const time='2026-11-09T00:00:00Z',start=Date.parse(time)/1000;
 const base={time,kind:'configuration_action',operation:'reset_map'};
 assert.deepEqual(chartEvents([],['prepared','verified','unverified','rejected'].map(result=>({...base,result})),[start,start+1]).map(e=>e.label),['Calibration map reset']);
});

test('OBD trims retain negative and zero values and leave stale or future readings blank',()=>{
 const engine={time:'2026-11-16T05:24:00Z',stft_bank1_pct:-10.9375,stft_bank2_pct:0};
 const point=seconds=>({time:new Date(Date.parse(engine.time)+seconds*1000).toISOString(),mode:'petrol',engine});
 const {series,unit}=metricGroups.fuelTrim;
 const visible=new Set(series.map(m=>m.key));
 const samples=[point(0),point(.5),point(1)];
 assert.deepEqual(metricSeries(samples,series,visible).slice(1),[[-10.9375,-10.9375,-10.9375],[0,0,0]]);
 assert.deepEqual(metricSeries([point(5.1),point(-1)],series,visible).slice(1),[[null,null],[null,null]]);
 assert.ok(metricRange(samples,series,visible,unit)[0]<-10.9375);
 assert.deepEqual(metricSeries([{...point(0),engine:undefined}],series,visible).slice(1),[[null],[null]]);
});

test('slow OBD metrics retain their own ages and unavailable fields stay gaps',()=>{
 const time='2026-11-16T05:00:10Z';
 const vehicle_speed={time:'2026-11-16T05:00:06Z',value:0};
 const engine={time,ltft_bank1:{time:'2026-11-16T05:00:00Z',value:-12.5},coolant:{time:'2026-11-16T04:59:50Z',value:85},vehicle_speed};
 const point={time,mode:'unknown',engine};
 const visible=new Set(['ltft_bank1_pct','ltft_bank2_pct','coolant_c','vehicle_speed_kmh']);
 assert.deepEqual(metricSeries([point],metricGroups.longTermTrim.series,visible).slice(1),[[-12.5],[null]]);
 const temperature=metricGroups.temperature;
 assert.deepEqual(metricSeries([point],temperature.series,visible).slice(1),[[null],[null],[85]]);
 const later={...point,time:'2026-11-16T05:00:25Z'};
 const speed=metricGroups.vehicleSpeed;
 assert.deepEqual(metricSeries([point],speed.series,visible)[1],[0]);
 assert.equal(metricTimestamp(point,'vehicle_speed_kmh'),vehicle_speed.time);
 assert.deepEqual(metricSeries([later],speed.series,visible)[1],[null]);
 assert.deepEqual(metricSeries([later],metricGroups.longTermTrim.series,visible).slice(1),[[null],[null]]);
 assert.deepEqual(metricSeries([later],temperature.series,visible).slice(1),[[null],[null],[null]]);
});

test('the shared temperature chart scales for visible coolant and preserves its OBD timestamp',()=>{
 const time='2026-11-16T05:00:10Z',coolant={time:'2026-11-16T05:00:08Z',value:85};
 const point={time,mode:'gas',reducer:42,gas_temp:23,engine:{time,coolant}};
 const withoutOBD={...point,time:'2026-11-16T05:00:10.200Z',engine:undefined};
 const {series,unit}=metricGroups.temperature;
 const visible=new Set(series.map(m=>m.key));
 assert.deepEqual(metricSeries([point,withoutOBD],series,visible).slice(1),[[42,42],[23,23],[85,null]]);
 assert.equal(metricTimestamp(point,'coolant_c'),coolant.time);
 assert.ok(metricRange([point],series,visible,unit)[1]>85);
 visible.delete('coolant_c');
 assert.ok(metricRange([point],series,visible,unit)[1]<85);
});

test('compressor off is a real state and missing or stale observations are unknown',()=>{
 const time='2026-11-16T07:09:30Z';
 const point=on=>({time,mode:'unknown',engine:{time,ac_compressor:{time,on}}});
 const {series,unit}=metricGroups.compressor,visible=new Set(['ac_compressor']);
 assert.deepEqual(metricSeries([point(false),point(true)],series,visible)[1],[0,1]);
 assert.deepEqual(metricRange([point(false),point(true)],series,visible,unit),[-.1,1.1]);
 assert.deepEqual(metricSeries([{...point(false),engine:{time}},{...point(false),time:'2026-11-16T07:09:36Z'}],series,visible)[1],[null,null]);
});
