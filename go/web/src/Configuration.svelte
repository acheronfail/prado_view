<script lang="ts">
 import {onDestroy,tick} from 'svelte';
 import Icon from './Icon.svelte';
 import EngineStrategyPanel,{type StrategySettings,type StrategyChanges} from './EngineStrategy.svelte';
 import CalibrationPanel from './Calibration.svelte';
 import PetrolOperationPanel,{type PetrolSettings,type PetrolChanges} from './PetrolOperation.svelte';
 import LevelSensorPanel,{type LevelSettings,type LevelChanges,type LevelRange} from './LevelSensor.svelte';
 import MonofuelFields from './MonofuelFields.svelte';
 import {startingChanges,validStartingChanges,type MonofuelSettings,type MonofuelValues} from './monofuel';
 import ValvePreactivationPanel,{type ValveSettings} from './ValvePreactivation.svelte';
 import InjectorHeatingPanel,{type HeatingSettings,type HeatingChanges} from './InjectorHeating.svelte';
 import ExtraInjectionsPanel,{type ExtraSettings,type ExtraChanges} from './ExtraInjections.svelte';
 import TransientSetupPanel,{type TransientSettings,type TransientChanges} from './TransientSetup.svelte';
 import DiagnosticSetupPanel,{type DiagnosticSettings,type DiagnosticChanges} from './DiagnosticSetup.svelte';
 import type {State,Sample} from './types';
 import InjectorSetupPanel,{type InjectorSettings} from './InjectorSetup.svelte';
 import MapAxesPanel from './MapAxes.svelte';
 import {axisPointOrder} from './map-axes';
 import ManualCorrectionsPanel,{type ManualCorrections} from './ManualCorrections.svelte';
 import CalibrationSettingsPanel,{type CalibrationSettings} from './CalibrationSettings.svelte';
 import InjectionFilterPanel,{type InjectionFilter} from './InjectionFilter.svelte';
 import CorrectionsPanel,{type CorrectionCurve,type CorrectionEdit,type PressureAxisEdit,type TemperatureAxisEdit} from './Corrections.svelte';
 import TemperatureSetupPanel,{type TemperatureSettings,type TemperatureChanges,type SensorSettings,type SensorChanges} from './TemperatureSetup.svelte';
 import PressureSensorPanel,{type PressureSensorChanges,type PressureSensorSettings} from './PressureSensor.svelte';
 import PressureSetupPanel,{type PressureSettings,type PressureChanges} from './PressureSetup.svelte';
 import BankCorrectionPanel,{type BankSettings} from './BankCorrection.svelte';
 import EngineOptionsPanel,{type EngineOptions,type EngineOptionChanges} from './EngineOptions.svelte';
 import EngineSetupPanel,{type EngineSettings} from './EngineSetup.svelte';
 import CalibrationMapPanel from './CalibrationMap.svelte';
 import type {CalibrationMap,MapEdit} from './mapData';
 type Difference={section:string;key:string;label:string;before:string;after:string;supported:boolean;unavailable?:boolean;detail?:string;dependent?:boolean};
 type Comparison={heating_edit?:HeatingChanges;strategy_edit?:StrategyChanges;level_range?:LevelRange;current:Configuration;target:Configuration;source:'ecu'|'file';session?:string;comparison:{differences:Difference[];blocked:number;can_restore:boolean;reason?:string}};
 type Changeover={speed:number;delay:number;temperature?:number};
 type WarmStart={enabled:boolean;temperature:{raw:number;celsius:number;options:TemperatureOption[]};can_edit_temperature:boolean};
 type TemperatureOption={celsius:number;raw:number;actual:number};
 type Configuration={manual_corrections?:ManualCorrections;calibration_settings?:CalibrationSettings;injection_filter?:InjectionFilter;monofuel?:MonofuelSettings;valve_preactivation?:ValveSettings;strategy?:StrategySettings;level_sensor?:LevelSettings;engine_options?:EngineOptions;heating?:HeatingSettings;emergency_starts?:{allowed:number;can_edit:boolean};petrol_operation?:PetrolSettings;extra_injections?:ExtraSettings;bank_correction?:BankSettings;start_stop?:{enabled:boolean};changeover_overlap?:{milliseconds:number};cylinder_transition?:{injections:number};calibration_rpm?:number;transients?:TransientSettings;diagnostics?:DiagnosticSettings;warm_start?:WarmStart;sensors?:SensorSettings;corrections?:CorrectionCurve[];temperature?:TemperatureSettings;temperature_error?:string;pressure?:PressureSettings;pressure_error?:string;injector?:InjectorSettings;injector_error?:string;engine?:EngineSettings;engine_error?:string;map?:CalibrationMap;map_error?:string;temperature_options?:TemperatureOption[];changeover?:Changeover;name:string;source:'ecu'|'file'|'demo';session?:string;time:string;notes?:string;data:string;groups:{title:string;fields:{label:string;value:string|null;unit?:string}[]}[]};
 let {session,sample}:{session:State;sample?:Sample}=$props();
 let pane=$state<'setup'|'map'|'corrections'|'calibration'>('setup'),mapEditing=$state(false),setupEditing=$state<'engine'|'injector'|'pressure'|'temperature'|'corrections'|'diagnostics'|'transients'|'bank'|'extra'|'petrol'|'heating'|'options'|'level'|'strategy'|'pressureSensor'|'valves'|'filter'|'calibrationSettings'|'manual'|'axes'|null>(null);
 let configuration=$state.raw<Configuration|null>(null),busy=$state(false),saving=$state(false),error=$state(''),notice=$state('');
 let startStop=$state(false),emergencyStarts=$state<number|undefined>(undefined);
 let overlapSeconds=$state<number|undefined>(0);
 let transitionInjections=$state<number|undefined>(0);
 let warmEnabled=$state(false),warmTemperature=$state<number|undefined>(60);
 let editing=$state(false),invalidated=$state(false),mode=$state('acceleration'),rpm=$state(1500),delay=$state(20),threshold=$state(30);
 let monofuelValues=$state<MonofuelValues>({});
 const monofuelChanged=$derived((mode==='monofuel')!==!!configuration?.monofuel?.enabled);
 const monofuelParameters=$derived(mode==='monofuel'?startingChanges(configuration?.monofuel,monofuelValues):{});
 const monofuelParameterChanged=$derived(Object.keys(monofuelParameters).length>0);
 const inactiveChangeover=$derived(mode==='gas'||mode==='monofuel');
 const draftEditing=$derived(mapEditing||setupEditing!==null||editing);
 const live=$derived(session.status==='live'||session.status==='recording');
 const canRead=$derived(live&&(session.can_save_configuration||session.source==='demo'));
 const progress=$derived(session.configuration_progress??(session.calibration?.active?{stage:session.calibration.stage,completed:session.calibration.percent,total:100}:undefined));
 const percent=$derived(progress&&progress.total>0?Math.min(100,Math.floor(progress.completed/progress.total*100)):null);
 const editable=$derived(!!configuration?.changeover&&!invalidated);
 const canEditTemperature=$derived(configuration?.changeover?.temperature!==undefined&&!!configuration?.temperature_options?.length);
 const originalTemperature=$derived(Number(configuration?.groups.flatMap(g=>g.fields).find(f=>f.label==='Reducer temperature')?.value));
 const temperatureOption=$derived(configuration?.temperature_options?.find(o=>o.celsius===threshold));
 const targetTemperature=$derived(threshold===originalTemperature?configuration?.changeover?.temperature:temperatureOption?.raw);
 const validTemperature=$derived(!canEditTemperature||(Number.isInteger(threshold)&&threshold>=-40&&threshold<=120&&targetTemperature!==undefined));
 const storedTemperature=$derived(threshold===originalTemperature?originalTemperature:temperatureOption?.actual);
 const warmOption=$derived(configuration?.warm_start?.temperature.options.find(o=>o.celsius===warmTemperature));
 const warmChanged=$derived(!inactiveChangeover&&!!configuration?.warm_start&&(warmEnabled!==configuration.warm_start.enabled||(warmEnabled&&configuration.warm_start.can_edit_temperature&&warmTemperature!==configuration.warm_start.temperature.celsius)));
 const validWarm=$derived(!configuration?.warm_start||!warmEnabled||!configuration.warm_start.can_edit_temperature||(warmEnabled===configuration.warm_start.enabled&&warmTemperature===configuration.warm_start.temperature.celsius)||(Number.isInteger(warmTemperature)&&warmTemperature!==undefined&&warmTemperature>=20&&warmTemperature<=70));
 const transitionChanged=$derived(!!configuration?.cylinder_transition&&transitionInjections!==configuration.cylinder_transition.injections);
 const validTransition=$derived(!transitionChanged||(transitionInjections!==undefined&&Number.isInteger(transitionInjections)&&transitionInjections>=0&&transitionInjections<=15));
 const startStopChanged=$derived(!!configuration?.start_stop&&startStop!==configuration.start_stop.enabled);
 const overlapChanged=$derived(!!configuration?.changeover_overlap&&overlapSeconds!==configuration.changeover_overlap.milliseconds/1000);
 const validOverlap=$derived(!overlapChanged||(overlapSeconds!==undefined&&Number.isFinite(overlapSeconds)&&overlapSeconds>=0&&overlapSeconds<=2&&Math.abs(overlapSeconds*50-Math.round(overlapSeconds*50))<1e-8));
 const emergencyChanged=$derived(!!configuration?.emergency_starts?.can_edit&&emergencyStarts!==configuration.emergency_starts.allowed);
 const validEmergency=$derived(!emergencyChanged||(emergencyStarts!==undefined&&Number.isInteger(emergencyStarts)&&emergencyStarts>=0&&emergencyStarts<=255));
 const valid=$derived(validStartingChanges(monofuelParameters)&&validEmergency&&validOverlap&&validTransition&&(inactiveChangeover||(validWarm&&validTemperature))&&(inactiveChangeover||(configuration?.changeover?.speed===(rpm+(mode==='deceleration'?1:0)))||(Number.isInteger(rpm)&&rpm>=400&&rpm<=3000&&rpm%50===0))&&(inactiveChangeover||delay===configuration?.changeover?.delay||(Number.isInteger(delay)&&delay>=0&&delay<=250)));
 const desired=$derived<Changeover>({speed:mode==='monofuel'?(configuration?.changeover?.speed??0):mode==='gas'?0:rpm+(mode==='deceleration'?1:0),delay:mode==='monofuel'?(configuration?.changeover?.delay??delay):delay,...(canEditTemperature?{temperature:targetTemperature}:{})});
 const modeLabel=(speed:number)=>speed===0?'Start on gas':speed%2?'Deceleration':'Acceleration';
 const changes=$derived(configuration?.changeover?[...(modeLabel(configuration.changeover.speed)!==modeLabel(desired.speed)?[{label:'Changeover mode',before:modeLabel(configuration.changeover.speed),after:modeLabel(desired.speed)}]:[]),...(!inactiveChangeover&&(configuration.changeover.speed&65534)!==rpm?[{label:'Engine speed',before:`${configuration.changeover.speed&65534} rpm`,after:`${rpm} rpm`}]:[]),...(!inactiveChangeover&&configuration.changeover.delay!==delay?[{label:'Petrol-to-gas delay',before:`${configuration.changeover.delay} s`,after:`${delay} s`}]:[]),...(!inactiveChangeover&&canEditTemperature&&configuration.changeover.temperature!==desired.temperature?[{label:'Reducer temperature',before:`${originalTemperature} °C`,after:`${storedTemperature} °C`}]:[])]:[]);
 function edit(){if(!configuration?.changeover)return;monofuelValues={...configuration.monofuel?.values};startStop=configuration.start_stop?.enabled??false;emergencyStarts=configuration.emergency_starts?.allowed;overlapSeconds=(configuration.changeover_overlap?.milliseconds??0)/1000;transitionInjections=configuration.cylinder_transition?.injections??0;mode=configuration.monofuel?.enabled?'monofuel':configuration.changeover.speed===0?'gas':configuration.changeover.speed%2?'deceleration':'acceleration';rpm=(configuration.changeover.speed&65534)||1600;delay=configuration.changeover.delay;threshold=originalTemperature;warmEnabled=configuration.warm_start?.enabled??false;warmTemperature=configuration.warm_start?.temperature.celsius??60;editing=true;error='';notice='';}
 function cancelEdit(){editing=false;}
 async function reviewChangeover(){
  if(!configuration||!valid||(!changes.length&&!monofuelChanged&&!monofuelParameterChanged&&!warmChanged&&!transitionChanged&&!overlapChanged&&!startStopChanged&&!emergencyChanged))return;
  const desiredEdit={...(monofuelChanged?{monofuel:mode==='monofuel'}:{}),...(monofuelParameterChanged?{monofuel_parameters:monofuelParameters}:{}),...(emergencyChanged?{emergency_starts:emergencyStarts}:{}),...(startStopChanged?{start_stop:startStop}:{}),...(overlapChanged?{overlap_milliseconds:Math.round((overlapSeconds??0)*1000)}:{}),...(transitionChanged?{transition_injections:transitionInjections}:{}),...(warmChanged?{warm_start:{...(warmEnabled!==configuration.warm_start?.enabled?{enabled:warmEnabled}:{}),...(warmEnabled&&configuration.warm_start?.can_edit_temperature?{temperature_celsius:warmTemperature}:{})}}:{}),speed:desired.speed,delay:desired.delay,...(!inactiveChangeover&&canEditTemperature&&configuration.changeover?.temperature!==desired.temperature?{temperature_celsius:threshold}:{})};
  if(await reviewDraft('changeover',{desired:desiredEdit}))cancelEdit();
 }

 let comparison=$state.raw<Comparison|null>(null),comparisonInvalidated=$state(false),openedFileName=$state(''),leftFileName=$state(''),workingLabel=$state('Reading…');
 let compareInput:HTMLInputElement;
 const fileLoaded=$derived(!!configuration&&!configuration.session);
 const activeDifferences=$derived(comparison?.comparison.differences.filter(d=>!d.unavailable)??[]);
 const unavailableDifferences=$derived(comparison?.comparison.differences.filter(d=>d.unavailable)??[]);
 const sensorCalibrationDifferences=$derived(activeDifferences.filter(d=>d.section==='Generale'&&['OffsetDiff','PendenzaDiff','OffsetMapEsterno','PendenzaMapEsterno'].includes(d.key)));
 const pressureSensorChanged=$derived(sensorCalibrationDifferences.some(d=>['OffsetDiff','PendenzaDiff'].includes(d.key))&&comparison?.current.pressure?.sensor&&comparison?.target.pressure?.sensor);
 const mapCalibrationChanged=$derived(sensorCalibrationDifferences.some(d=>['OffsetMapEsterno','PendenzaMapEsterno'].includes(d.key))&&comparison?.current.pressure?.sensor&&comparison?.target.pressure?.sensor);
 const calibrationGrouped=$derived(pressureSensorChanged||mapCalibrationChanged);
 function describePressureCalibration(s:PressureSensorSettings|undefined):string{return s?`${s.offset_mbar} mbar · ${s.slope_mbar_v} mbar/V`:'Unavailable';}
 function describePressureSensor(s:PressureSensorSettings|undefined):string{return !s?'Unavailable':s.name==='Custom'?`Custom · ${describePressureCalibration(s)}`:s.name;}
 function describeMAPCalibration(s:PressureSensorSettings|undefined):string{return !s?'Unavailable':s.map_offset_mbar===100&&s.map_slope_mbar_v===500?'Standard':`${s.map_offset_mbar} mbar · ${s.map_slope_mbar_v} mbar/V`;}

 const sequenceDifferences=$derived(activeDifferences.filter(d=>d.section==='Sez0001'&&d.label.startsWith('Injector sequence ·')));
 const mapDifferences=$derived(activeDifferences.filter(d=>d.section==='MappaCoefficientiK'&&d.key.startsWith('MappaK')).length>4?activeDifferences.filter(d=>d.section==='MappaCoefficientiK'&&d.key.startsWith('MappaK')).sort((a,b)=>{const x=a.key.match(/MappaK(\d+)_(\d+)/),y=b.key.match(/MappaK(\d+)_(\d+)/);return Number(x?.[1])-Number(y?.[1])||Number(x?.[2])-Number(y?.[2]);}):[]);
 const diagnosisDifferences=$derived(activeDifferences.some(d=>d.section==='Generale'&&d.key==='Flag2'&&d.label==='ECU diagnostics')?activeDifferences.filter(d=>d.section==='Diagnosi'&&/^(Abilitazione\d|Azione\d_\d)$/.test(d.key)):[]);
 const pressureChanges=$derived(activeDifferences.filter(d=>d.section==='PressioneDifferenziale'&&/^(RifPressDiff|CoeffPressDiff)\d+$/.test(d.key)&&d.key!=='RifPressDiff0'&&d.key!=='RifPressDiff11'));
 const rpmAxisChanges=$derived(activeDifferences.filter(d=>d.section==='RiferimentiGiriK'&&/^RifGiriK\d+$/.test(d.key)));
 const rpmAxisDifferences=$derived(rpmAxisChanges.length>4?rpmAxisChanges.sort(axisPointOrder):[]);
 const petrolAxisChanges=$derived(activeDifferences.filter(d=>d.section==='RiferimentiTempiK'&&/^RifTempiK\d+$/.test(d.key)));
 const petrolAxisDifferences=$derived(petrolAxisChanges.length>4?petrolAxisChanges.sort(axisPointOrder):[]);
 const pressureDifferences=$derived(pressureChanges.length>4?pressureChanges:[]);
 const bankDifferences=$derived(activeDifferences.filter(d=>d.section==='Iniezione'&&/^CorrSecondaBancata\d+$/.test(d.key)).length>1?activeDifferences.filter(d=>d.section==='Iniezione'&&/^CorrSecondaBancata\d+$/.test(d.key)).sort((a,b)=>Number(a.key.match(/\d+$/)?.[0])-Number(b.key.match(/\d+$/)?.[0])):[]);
 const preservedTemperatures=$derived(activeDifferences.filter(d=>d.dependent&&d.supported));
 const visibleDifferenceCount=$derived(activeDifferences.length-(calibrationGrouped?sensorCalibrationDifferences.length-Number(!!pressureSensorChanged)-Number(!!mapCalibrationChanged):0)-bankDifferences.length+(bankDifferences.length?1:0)-preservedTemperatures.length-sequenceDifferences.length+(sequenceDifferences.length?1:0));
 const supportedDifferences=$derived(activeDifferences.filter(d=>d.label!==d.key&&!bankDifferences.includes(d)&&!preservedTemperatures.includes(d)&&!diagnosisDifferences.includes(d)&&!sequenceDifferences.includes(d)&&!mapDifferences.includes(d)&&!pressureDifferences.includes(d)&&!rpmAxisDifferences.includes(d)&&!petrolAxisDifferences.includes(d)&&!(calibrationGrouped&&sensorCalibrationDifferences.includes(d))));
 const otherDifferences=$derived(activeDifferences.filter(d=>d.label===d.key&&!diagnosisDifferences.includes(d)&&!mapDifferences.includes(d)&&!pressureDifferences.includes(d)&&!rpmAxisDifferences.includes(d)&&!petrolAxisDifferences.includes(d)&&!(calibrationGrouped&&sensorCalibrationDifferences.includes(d))));
 $effect(()=>{if(comparison?.session&&comparison.session!==session.session){request++;abort?.abort();comparison=null;busy=false;error='';}});
 async function compareFile(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file||!configuration)return;
  const current=configuration,oldName=openedFileName||current.name,id=++request;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparisonInvalidated=true;workingLabel='Comparing…';
  try{
   if(file.size>1024*1024)throw new Error('Choose a configuration smaller than 1 MB.');
   const target=await response(await fetch('api/configuration/open',{method:'POST',headers:{'X-Configuration-Name':encodeURIComponent(file.name)},body:file,signal:abort.signal}));
   const result=await response(await fetch('api/configuration/compare',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({current:current.data,target:target.data}),signal:abort.signal}));
   if(id===request){comparison=result;configuration=result.target;leftFileName=oldName;openedFileName=file.name;comparisonInvalidated=false;}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;compareInput.value='';}
 }
 async function loadConfiguration(){
  if(!comparison||comparison.source!=='ecu'||!comparison.comparison.can_restore||comparisonInvalidated||busy)return;
  const candidate=comparison,id=++request,sessionId=session.session;abort?.abort();abort=new AbortController();busy=true;error='';notice='';workingLabel='Loading…';
  try{const result=await response(await fetch('api/configuration/restore',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionId,expected:candidate.current.data,target:candidate.target.data,...(candidate.level_range?{level_range:candidate.level_range}:{}),...(candidate.strategy_edit?{strategy_edit:candidate.strategy_edit}:{}),...(candidate.heating_edit?{heating_edit:candidate.heating_edit}:{})}),signal:abort.signal}));
   if(id===request&&sessionId===session.session){configuration=result.configuration;comparison=null;openedFileName='';notice=`${configuration?.source==='demo'?'Demo configuration loaded.':'Configuration loaded and verified.'} Backup saved to ${result.folder.split(/[\\/]/).filter(Boolean).pop()}.`;}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError'){comparisonInvalidated=true;error=`${(e as Error).message.replace(/[.]+$/,'')}. Compare with the ECU again before loading.`;}}
  finally{if(id===request)busy=false;}
 }
 async function reviewMap(cells:MapEdit[]):Promise<boolean>{return reviewDraft('map',{cells});}
 function describeBank(bank:BankSettings|undefined){if(!bank)return 'Unavailable';const show=(n:number)=>n>0?`+${n}`:String(n);return bank.uniform===undefined?`Varies (${show(Math.min(...bank.values))} to ${show(Math.max(...bank.values))})`:show(bank.uniform);}
 async function reviewPetrol(desired:PetrolChanges):Promise<boolean>{return reviewDraft('petrol-operation',{desired});}
 async function reviewLevel(desired:LevelChanges):Promise<boolean>{return reviewDraft('level-sensor',{desired});}
 async function calculateLevel(refs:LevelRange):Promise<boolean>{return reviewDraft('level-sensor',{desired:{range:refs}},refs);}
 async function captureLevel(operation:string,references:LevelRange):Promise<boolean>{
  if(!configuration||busy||!canRead||configuration.session!==session.session)return false;
  const original=configuration,id=++request,sessionId=session.session;abort?.abort();abort=new AbortController();busy=true;error='';notice='';workingLabel='Capturing level…';
  try{const result=await response(await fetch('api/configuration/level-capture',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({session:sessionId,expected:original.data,references,operation}),signal:abort.signal}));
   if(id!==request||sessionId!==session.session)return false;
   configuration=result.configuration;notice=result.backup?'Reading captured. Backup saved.':'Reading already captured.';return true;
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;return false;}finally{if(id===request)busy=false;}
 }
 let comparisonElement=$state<HTMLElement>();
 async function reviewMapReset():Promise<boolean>{const ok=await reviewStrategy({reset_map:true});if(ok){await tick();comparisonElement?.scrollIntoView({block:'start'});comparisonElement?.focus({preventScroll:true});}return ok;}
 async function reviewStrategy(desired:StrategyChanges):Promise<boolean>{return reviewDraft('strategy',{desired},undefined,desired);}
 async function reviewOptions(desired:EngineOptionChanges):Promise<boolean>{return reviewDraft('engine-options',{desired});}
 async function reviewValvePreactivation(enabled:boolean):Promise<boolean>{return reviewDraft('valve-preactivation',{desired:enabled});}
 async function reviewHeating(desired:HeatingChanges):Promise<boolean>{return reviewDraft('injector-heating',{desired},undefined,undefined,desired);}
 async function reviewExtra(desired:ExtraChanges):Promise<boolean>{return reviewDraft('extra-injections',{desired});}
 async function reviewBank(level:number):Promise<boolean>{return reviewDraft('bank-correction',{level});}
 async function reviewEngine(desired:EngineSettings):Promise<boolean>{return reviewDraft('engine',{desired});}
 async function reviewCorrections(kind:string,edits:CorrectionEdit[],axes:PressureAxisEdit[],temperature_axes:TemperatureAxisEdit[]):Promise<boolean>{return reviewDraft('corrections',{kind,edits,axes,temperature_axes});}
 async function reviewSensors(desired:SensorChanges):Promise<boolean>{return reviewDraft('sensors',{desired});}
 async function reviewTemperature(desired:TemperatureChanges):Promise<boolean>{return reviewDraft('temperature',{desired});}
 async function reviewPressureSensor(desired:PressureSensorChanges):Promise<boolean>{return reviewDraft('pressure-sensor',{desired});}
 async function reviewPressure(changes:PressureChanges):Promise<boolean>{return reviewDraft('pressure',changes);}
 async function reviewTransients(desired:TransientChanges):Promise<boolean>{return reviewDraft('transients',{desired});}
 async function reviewDiagnostics(changes:DiagnosticChanges):Promise<boolean>{return reviewDraft('diagnostics',changes);}
 async function reviewInjector(code:number):Promise<boolean>{return reviewDraft('injector',{code});}
 async function reviewDraft(kind:'map-axes'|'manual-corrections'|'calibration-settings'|'injection-filter'|'valve-preactivation'|'pressure-sensor'|'strategy'|'level-sensor'|'engine-options'|'injector-heating'|'petrol-operation'|'extra-injections'|'bank-correction'|'map'|'engine'|'injector'|'pressure'|'temperature'|'corrections'|'sensors'|'changeover'|'diagnostics'|'transients',changes:object,levelRange?:LevelRange,strategy?:StrategyChanges,heating?:HeatingChanges):Promise<boolean>{
  if(!configuration||busy)return false;
  const original=configuration,id=++request,sessionId=session.session,wasLive=!!original.session&&original.session===sessionId&&canRead;
  if(levelRange&&!wasLive)return false;
  abort?.abort();abort=new AbortController();busy=true;error='';notice='';workingLabel='Reviewing changes…';
  try{
   const target=await response(await fetch('api/configuration/'+kind,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({data:original.data,...changes}),signal:abort.signal}));
   const result=await response(await fetch('api/configuration/compare',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(wasLive?{session:sessionId,target:target.data,...(levelRange?{level_range:levelRange}:{}),...(strategy?{strategy_edit:strategy}:{}),...(heating?{heating_edit:heating}:{})}:{current:original.data,target:target.data,...(strategy?{strategy_edit:strategy}:{}),...(heating?{heating_edit:heating}:{})}),signal:abort.signal}));
   if(id!==request||(wasLive&&sessionId!==session.session))return false;
   configuration=result.target;comparison=result;comparisonInvalidated=false;leftFileName=wasLive?(session.source==='demo'?'Demo ECU':'ECU'):(openedFileName||original.name);openedFileName='Edited configuration';return true;
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;return false;}finally{if(id===request)busy=false;}
 }
 let input:HTMLInputElement;let request=0;let abort:AbortController|undefined;
 let lastCalibration='',invalidatedCalibration='';
 $effect(()=>{const cal=session.calibration;if(cal&&!cal.active&&cal.after&&cal.id!==lastCalibration){lastCalibration=cal.id;void calibrationFinished();}if(cal&&(cal.active||(cal.result==='failed'&&!cal.after))&&cal.id!==invalidatedCalibration){invalidatedCalibration=cal.id;invalidated=true;}});
 async function calibrationFinished(){
  const id=++request,sessionId=session.session;busy=true;error='';
  try{const result=await response(await fetch('api/calibration/result'));if(id===request&&sessionId===session.session){configuration=result;comparison=null;openedFileName='';invalidated=false;}}
  catch(e){if(id===request)error=(e as Error).message;}finally{if(id===request)busy=false;}
 }

 $effect(()=>{if(configuration?.session&&configuration.session!==session.session){request++;abort?.abort();configuration=null;mapEditing=false;setupEditing=null;error='';busy=false;invalidated=false;cancelEdit();}});
 $effect(()=>{if(editing&&!editable)cancelEdit();});
 onDestroy(()=>abort?.abort());
 async function response(r:Response){if(!r.ok){const b=await r.json().catch(()=>({error:'The configuration could not be loaded.'}));throw new Error(b.error);}return r.json();}
 async function read(){
  if(busy)return;const candidate=fileLoaded?configuration:null,id=++request,sessionId=session.session;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparisonInvalidated=!!candidate;workingLabel=candidate?'Comparing…':'Reading…';
  try{
   const data=await response(await fetch(candidate?'api/configuration/compare':'api/configuration/inspect',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(candidate?{session:sessionId,target:candidate.data}:{session:sessionId}),signal:abort.signal}));
   if(id===request&&sessionId===session.session){if(candidate){comparison=data;comparisonInvalidated=false;leftFileName=session.source==='demo'?'Demo ECU':'ECU';}else{configuration=data;comparison=null;}invalidated=false;cancelEdit();}
  }catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;}
 }

 async function open(event:Event){
  const file=(event.target as HTMLInputElement).files?.[0];if(!file)return;
  const id=++request;abort?.abort();abort=new AbortController();busy=true;error='';notice='';comparison=null;
  try{if(file.size>1024*1024)throw new Error('Choose a configuration smaller than 1 MB.');const data=await response(await fetch('api/configuration/open',{method:'POST',headers:{'X-Configuration-Name':encodeURIComponent(file.name)},body:file,signal:abort.signal}));if(id===request){configuration=data;openedFileName=file.name;comparison=null;invalidated=false;cancelEdit();}}
  catch(e){if(id===request&&(e as Error).name!=='AbortError')error=(e as Error).message;}finally{if(id===request)busy=false;input.value='';}
 }
 async function save(){
  if(!configuration||saving)return;saving=true;error='';notice='';
  try{const r=await response(await fetch('api/configuration/copy',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({data:configuration.data,demo:configuration.source==='demo'})}));notice=`Saved to ${r.folder.split(/[\\/]/).filter(Boolean).pop()}.`;}
  catch(e){error=(e as Error).message;}finally{saving=false;}
 }
</script>
<section class="configuration-workspace" aria-label="Vehicle configuration">
 <header class="configuration-heading"><div><h1>Vehicle configuration</h1>{#if !editable&&!configuration?.engine&&!configuration?.injector&&!configuration?.strategy?.can_edit&&!comparison&&pane==='setup'}<span class="readonly">Read-only</span>{/if}</div><div class="configuration-actions">
  <button class="button secondary" onclick={read} disabled={!canRead||busy||saving||editing||draftEditing||!!progress}><Icon name="refresh" size={16}/>{busy?(editing?'Applying…':workingLabel):fileLoaded?'Compare with ECU':session.source==='demo'?'Load demo':'Read ECU'}</button>
  {#if fileLoaded}<button class="button secondary" onclick={()=>compareInput.click()} disabled={busy||saving||editing||draftEditing||!!progress}><Icon name="folder" size={17}/>Compare file</button>{/if}
  <button class="button secondary" onclick={()=>input.click()} disabled={busy||saving||editing||draftEditing||!!progress}><Icon name="folder" size={17}/>Open file</button>
  <button class="button secondary" onclick={save} disabled={!configuration||busy||saving||editing||draftEditing||!!progress}><Icon name="save" size={17}/>{saving?'Saving…':'Save copy'}</button>
 </div></header>
 {#if progress&&pane!=='calibration'}<div class="read-progress" role="status"><div><span>{progress.stage}</span>{#if percent!==null}<span>{percent}%</span>{/if}</div><progress aria-label={progress.stage} max="100" value={percent??undefined}></progress></div>{/if}
 {#if error}<div class="message error" role="alert"><Icon name="alert" size={17}/><span>{error}</span></div>{/if}
 {#if notice}<div class="message success" role="status"><Icon name="check" size={17}/><span>{notice}</span></div>{/if}
 {#if configuration}
  <div class="configuration-source"><strong>{configuration.name}</strong><span class:demo={configuration.source==='demo'}>{!configuration.session&&openedFileName==='Edited configuration'?(configuration.source==='demo'?'Demo draft':'Draft configuration'):configuration.source==='file'?'Configuration file':configuration.source==='demo'?'Demo settings':'ECU snapshot'}</span><time>{new Date(configuration.time).toLocaleTimeString()}</time></div>
  <nav class="configuration-tabs" aria-label="Configuration sections"><button class:chosen={pane==='setup'} onclick={()=>pane='setup'} disabled={draftEditing}>Setup</button><button class:chosen={pane==='map'} onclick={()=>pane='map'} disabled={editing||draftEditing}>Calibration map</button><button class:chosen={pane==='corrections'} onclick={()=>pane='corrections'} disabled={editing||draftEditing}>Corrections</button><button class:chosen={pane==='calibration'} onclick={()=>pane='calibration'} disabled={draftEditing}>Calibrate</button></nav>
  {#if pane==='calibration'}<CalibrationPanel {session} data={configuration.data} targetRPM={configuration.calibration_rpm} disabled={!live||configuration.session!==session.session||draftEditing||!!comparison||invalidated||busy||saving||!!progress}/>{#if configuration.calibration_settings&&(configuration.calibration_settings.parameters.length||configuration.calibration_settings.default_time)}<CalibrationSettingsPanel settings={configuration.calibration_settings} disabled={busy||saving||!!progress||invalidated||!!session.calibration?.active} onreview={desired=>reviewDraft('calibration-settings',{desired})} onediting={active=>setupEditing=active?'calibrationSettings':null}/>{/if}{/if}
  {#if pane==='map'}
   {#if configuration.map}<CalibrationMapPanel map={configuration.map} reference={comparison?.current.map??null} sample={live&&configuration.session===session.session?sample:undefined} disabled={busy||saving||!!progress||invalidated||setupEditing==='manual'||setupEditing==='axes'} onreview={reviewMap} onreset={configuration.strategy?.can_edit?reviewMapReset:undefined} onediting={active=>mapEditing=active}/>
   {#if configuration.manual_corrections}<ManualCorrectionsPanel settings={configuration.manual_corrections} disabled={busy||saving||!!progress||invalidated||mapEditing||setupEditing==='axes'} onreview={desired=>reviewDraft('manual-corrections',{desired})} onediting={active=>setupEditing=active?'manual':null}/>{/if}
   {#if configuration.map.editable}<MapAxesPanel map={configuration.map} disabled={busy||saving||!!progress||invalidated||mapEditing||setupEditing==='manual'} onreview={desired=>reviewDraft('map-axes',{desired})} onediting={active=>setupEditing=active?'axes':null}/>{/if}
   {:else}<div class="map-empty">{configuration.map_error||'Calibration map is unavailable.'}</div>{/if}
  {/if}
  {#if pane==='corrections'}<CorrectionsPanel curves={configuration.corrections??[]} reference={comparison?.current.corrections??[]} disabled={busy||saving||!!progress||invalidated||setupEditing==='filter'} onreview={reviewCorrections} onediting={active=>setupEditing=active?'corrections':null}/>{#if configuration.injection_filter}<InjectionFilterPanel settings={configuration.injection_filter} reference={comparison?.current.injection_filter} disabled={busy||saving||!!progress||invalidated||setupEditing==='corrections'} onreview={desired=>reviewDraft('injection-filter',{desired})} onediting={active=>setupEditing=active?'filter':null}/>{/if}{/if}
  {#if comparison}<section class="configuration-comparison" aria-label="Configuration comparison" tabindex="-1" bind:this={comparisonElement}>
   <div class="comparison-heading"><h2>{mapDifferences.length||otherDifferences.length?'Configuration changes':activeDifferences.length?`${visibleDifferenceCount} ${visibleDifferenceCount===1?'setting differs':'settings differ'}`:comparison.source==='ecu'?'ECU settings match':'Configurations match'}</h2><button class="edit-button" onclick={()=>comparison=null} disabled={busy}>Close comparison</button></div>
   {#if comparison.strategy_edit?.reset_map}<p class="reset-note">Factory calibration for the current injectors, including axes and related settings.</p>{/if}
   {#if comparison.comparison.reason}<div class="comparison-warning" role="status">{comparison.comparison.reason}</div>{/if}
   {#if supportedDifferences.length||bankDifferences.length||calibrationGrouped}<table><thead><tr><th>Setting</th><th>{leftFileName||'Current'}</th><th>{openedFileName||'Saved file'}</th></tr></thead><tbody>{#if pressureSensorChanged}<tr><th>{comparison.current.pressure?.sensor?.name!==comparison.target.pressure?.sensor?.name?'Pressure sensor':'Pressure calibration'}</th><td>{comparison.current.pressure?.sensor?.name!==comparison.target.pressure?.sensor?.name?describePressureSensor(comparison.current.pressure?.sensor):describePressureCalibration(comparison.current.pressure?.sensor)}</td><td>{comparison.current.pressure?.sensor?.name!==comparison.target.pressure?.sensor?.name?describePressureSensor(comparison.target.pressure?.sensor):describePressureCalibration(comparison.target.pressure?.sensor)}</td></tr>{/if}{#if mapCalibrationChanged}<tr><th>MAP calibration</th><td>{describeMAPCalibration(comparison.current.pressure?.sensor)}</td><td>{describeMAPCalibration(comparison.target.pressure?.sensor)}</td></tr>{/if}{#each supportedDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}{#if d.detail}<small>{d.detail}</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}{#if bankDifferences.length}<tr><th>Bank 2 correction{#if bankDifferences.some(d=>!d.supported)}<small>Cannot load</small>{/if}</th><td>{describeBank(comparison.current.bank_correction)}</td><td>{describeBank(comparison.target.bank_correction)}</td></tr>{/if}</tbody></table>{/if}
   {#if calibrationGrouped}<details class="other-differences"><summary>Sensor calibration ({sensorCalibrationDifferences.length} values)</summary><table><tbody>{#each sensorCalibrationDifferences as d}<tr><th>{d.key}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if bankDifferences.length}<details class="other-differences"><summary>Bank 2 correction ({bankDifferences.length} changed values)</summary><table><tbody>{#each bankDifferences as d}<tr><th>{d.label}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if preservedTemperatures.length}<details class="other-differences"><summary>{preservedTemperatures.length} temperatures preserved</summary><table><thead><tr><th>Setting</th><th>{leftFileName||'Current'}</th><th>{openedFileName||'Saved file'}</th></tr></thead><tbody>{#each preservedTemperatures as d}<tr><th>{d.label}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if rpmAxisDifferences.length}<details class="other-differences"><summary>RPM axis ({rpmAxisDifferences.length} points)</summary><div class="comparison-scroll"><table><thead><tr><th>Point</th><th>{leftFileName||'ECU'}</th><th>{openedFileName||'Configuration'}</th></tr></thead><tbody>{#each rpmAxisDifferences as d}<tr><td>{Number(d.key.replace('RifGiriK',''))+1}</td><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></div></details>{/if}
   {#if petrolAxisDifferences.length}<details class="other-differences"><summary>Petrol axis ({petrolAxisDifferences.length} points)</summary><div class="comparison-scroll"><table><thead><tr><th>Point</th><th>{leftFileName||'ECU'}</th><th>{openedFileName||'Configuration'}</th></tr></thead><tbody>{#each petrolAxisDifferences as d}<tr><td>{Number(d.key.replace('RifTempiK',''))+1}</td><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></div></details>{/if}
   {#if mapDifferences.length}<details class="other-differences"><summary>Calibration map ({mapDifferences.length} values)</summary><button class="edit-button" onclick={()=>pane='map'} disabled={busy}>View map</button><table><tbody>{#each mapDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if diagnosisDifferences.length}<details class="other-differences"><summary>Diagnostic detection and responses ({diagnosisDifferences.length} values)</summary><table><tbody>{#each diagnosisDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if pressureDifferences.length}<details class="other-differences"><summary>Pressure correction curve ({pressureDifferences.length} values)</summary><button class="edit-button" onclick={()=>pane='corrections'} disabled={busy}>View corrections</button><table><tbody>{#each pressureDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if sequenceDifferences.length}<details class="other-differences"><summary>Injector sequence ({sequenceDifferences.length} values)</summary><table><tbody>{#each sequenceDifferences as d}<tr><th>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if otherDifferences.length}<details class="other-differences"><summary>Other settings ({otherDifferences.length})</summary><table><tbody>{#each otherDifferences as d}<tr><th><small>{d.section}</small>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if unavailableDifferences.length}<details class="other-differences"><summary>Not supported by this ECU ({unavailableDifferences.length})</summary><table><tbody>{#each unavailableDifferences as d}<tr><th><small>{d.section}</small>{d.label}{#if !d.supported}<small>Cannot load</small>{/if}</th><td>{d.before}</td><td>{d.after}</td></tr>{/each}</tbody></table></details>{/if}
   {#if comparison.source==='ecu'&&activeDifferences.length}<div class="edit-actions"><button class="button primary" onclick={loadConfiguration} disabled={busy||saving||draftEditing||!!progress||!canRead||!comparison.comparison.can_restore||comparisonInvalidated||comparison.session!==session.session}>{busy?'Loading…':session.source==='demo'?'Load into demo ECU':'Load into ECU'}</button></div>{/if}
  </section>{/if}
  <div class="configuration-groups" aria-busy={busy} hidden={!!comparison||pane!=='setup'}>{#each configuration.groups as group}<section class="configuration-card"><div class="card-heading"><h2>{group.title}</h2>{#if group.title==='Gas changeover'&&editable&&!editing&&!draftEditing}<button class="edit-button" onclick={edit} disabled={busy||saving||draftEditing||!!progress}>Edit</button>{/if}</div>
    <dl>{#each group.fields.filter(f=>!(group.title==='Gas changeover'&&['Engine speed','Petrol-to-gas delay','Reducer temperature'].includes(f.label)&&(editing?inactiveChangeover:configuration?.changeover?.speed===0||configuration?.monofuel?.enabled))&&!(group.title==='Vehicle setup'&&((configuration?.engine&&f.label==='Cylinders')||(configuration?.injector&&f.label==='Gas injectors')||(configuration?.strategy&&['Injection strategy','Turbo adaptation'].includes(f.label))))) as field}<div><dt>{#if editing&&group.title==='Gas changeover'&&(['Changeover mode','Engine speed','Petrol-to-gas delay'].includes(field.label)||(field.label==='Reducer temperature'&&canEditTemperature))}<label for={'changeover-'+field.label.replace(/ /g,'-')}>{field.label}</label>{:else}{field.label}{/if}</dt><dd class:unavailable={field.value===null}>
    {#if editing&&group.title==='Gas changeover'&&field.label==='Changeover mode'}<select id={'changeover-'+field.label.replace(/ /g,'-')} bind:value={mode} disabled={!!configuration.monofuel?.enabled&&!configuration.monofuel.can_select}><option value="acceleration">Acceleration</option><option value="deceleration">Deceleration</option><option value="gas">Start on gas</option>{#if configuration.monofuel?.can_select||configuration.monofuel?.enabled}<option value="monofuel">Monofuel</option>{/if}</select>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Engine speed'}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="400" max="3000" step="50" bind:value={rpm}/><small>rpm</small>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Petrol-to-gas delay'}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="0" max="250" step="1" bind:value={delay}/><small>s</small>
    {:else if editing&&group.title==='Gas changeover'&&field.label==='Reducer temperature'&&canEditTemperature}<input id={'changeover-'+field.label.replace(/ /g,'-')} type="number" min="-40" max="120" step="1" bind:value={threshold}/><small>°C</small>{#if temperatureOption&&temperatureOption.actual!==threshold}<span class="temperature-rounding">ECU stores {temperatureOption.actual}°C</span>{/if}
    {:else}{field.value??'Unavailable'}{#if field.value!==null&&field.unit}<small>{field.unit}</small>{/if}{/if}</dd></div>{/each}</dl>
    {#if group.title==='Gas changeover'&&configuration.changeover_overlap}<dl><div><dt><label for="changeover-overlap">Petrol/gas overlap</label></dt><dd>{#if editing}<input id="changeover-overlap" type="number" min="0" max="2" step="0.02" bind:value={overlapSeconds} aria-invalid={!validOverlap}/><small>s</small>{:else}{(configuration.changeover_overlap.milliseconds/1000).toFixed(2)}<small>s</small>{/if}</dd></div></dl>{/if}
    {#if group.title==='Gas changeover'&&configuration.cylinder_transition}<dl><div><dt><label for="transition-injections">Injections between cylinders</label></dt><dd>{#if editing}<input id="transition-injections" type="number" min="0" max="15" step="1" bind:value={transitionInjections} aria-invalid={!validTransition}/>{:else}{configuration.cylinder_transition.injections}{/if}</dd></div></dl>{/if}
    {#if group.title==='Gas changeover'&&configuration.start_stop}<dl><div><dt><label for="vehicle-start-stop">Start &amp; Stop</label></dt><dd>{#if editing}<input id="vehicle-start-stop" type="checkbox" bind:checked={startStop}/>{:else}{configuration.start_stop.enabled?'On':'Off'}{/if}</dd></div></dl>{/if}
    {#if group.title==='Gas changeover'&&configuration.warm_start&&(editing?!inactiveChangeover:configuration?.changeover?.speed!==0&&!configuration.monofuel?.enabled)}
     <dl class="warm-start"><div><dt><label for="warm-start-enabled">Start on gas when warm</label></dt><dd>{#if editing}<input id="warm-start-enabled" type="checkbox" bind:checked={warmEnabled} onchange={()=>{warmTemperature=60}}/>{:else}{configuration.warm_start.enabled?'On':'Off'}{/if}</dd></div>
     {#if editing?warmEnabled:configuration.warm_start.enabled}<div><dt><label for="warm-start-temperature">Warm-start temperature</label></dt><dd>{#if editing&&configuration.warm_start.can_edit_temperature}<input id="warm-start-temperature" type="number" min="20" max="70" step="1" bind:value={warmTemperature}/><small>°C</small>{#if warmOption&&warmOption.actual!==warmTemperature}<span class="temperature-rounding">ECU stores {warmOption.actual}°C</span>{/if}{:else}{editing&&warmEnabled!==configuration.warm_start.enabled?(warmOption?.actual??warmTemperature):configuration.warm_start.temperature.celsius}<small>°C</small>{/if}</dd></div>{/if}</dl>
    {/if}
    {#if group.title==='Gas changeover'&&configuration.emergency_starts}<dl><div><dt><label for="emergency-starts">Emergency starts allowed</label></dt><dd>{#if editing&&configuration.emergency_starts.can_edit}<input id="emergency-starts" type="number" min="0" max="255" step="1" bind:value={emergencyStarts} aria-invalid={!validEmergency}/>{:else}{configuration.emergency_starts.allowed}{/if}</dd></div></dl>{/if}
    {#if group.title==='Gas changeover'&&configuration.monofuel&&(editing?mode==='monofuel':configuration.monofuel.enabled)}<MonofuelFields settings={configuration.monofuel} {editing} bind:values={monofuelValues}/>{/if}
    {#if group.title==='Gas changeover'&&editing}<div class="edit-actions"><button class="button secondary" onclick={cancelEdit}>Cancel</button><button class="button primary" onclick={reviewChangeover} disabled={!valid||(!changes.length&&!monofuelChanged&&!monofuelParameterChanged&&!warmChanged&&!transitionChanged&&!overlapChanged&&!startStopChanged&&!emergencyChanged)}>Review changes</button></div>{/if}
   {#if group.title==='Gas changeover'&&configuration.valve_preactivation?.can_edit}<ValvePreactivationPanel settings={configuration.valve_preactivation} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='valves')||!!progress||invalidated} onreview={reviewValvePreactivation} onediting={active=>setupEditing=active?'valves':null}/>{/if}
   {#if group.title==='Vehicle setup'&&configuration.injector}<InjectorSetupPanel injector={configuration.injector} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='injector')||!!progress||invalidated} onreview={reviewInjector} onediting={active=>setupEditing=active?'injector':null}/>{/if}
   {#if group.title==='Vehicle setup'&&configuration.bank_correction}<BankCorrectionPanel bank={configuration.bank_correction} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='bank')||!!progress||invalidated} onreview={reviewBank} onediting={active=>setupEditing=active?'bank':null}/>{/if}
   {#if group.title==='Vehicle setup'&&configuration.engine}<EngineSetupPanel engine={configuration.engine} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='engine')||!!progress||invalidated} onreview={reviewEngine} onediting={active=>setupEditing=active?'engine':null}/>{/if}
   {#if group.title==='Vehicle setup'&&configuration.strategy}<EngineStrategyPanel settings={configuration.strategy} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='strategy')||!!progress||invalidated} onreview={reviewStrategy} onediting={active=>setupEditing=active?'strategy':null}/>{/if}
   {#if group.title==='Vehicle setup'&&configuration.engine_options}<EngineOptionsPanel options={configuration.engine_options} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='options')||!!progress||invalidated} onreview={reviewOptions} onediting={active=>setupEditing=active?'options':null}/>{/if}
  </section>{/each}
   {#if configuration.pressure}<section class="configuration-card"><h2>Gas pressure</h2>{#if configuration.pressure.sensor}<PressureSensorPanel sensor={configuration.pressure.sensor} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='pressureSensor')||!!progress||invalidated} onreview={reviewPressureSensor} onediting={active=>setupEditing=active?'pressureSensor':null}/>{/if}<PressureSetupPanel pressure={configuration.pressure} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='pressure')||!!progress||invalidated} onreview={reviewPressure} onediting={active=>setupEditing=active?'pressure':null}/></section>{/if}
   {#if configuration.temperature||configuration.sensors}<section class="configuration-card"><h2>Temperature</h2><TemperatureSetupPanel temperature={configuration.temperature??{}} sensors={configuration.sensors} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='temperature')||!!progress||invalidated} onreview={reviewTemperature} onreviewSensors={reviewSensors} onediting={active=>setupEditing=active?'temperature':null}/></section>{/if}
   {#if configuration.diagnostics}<section class="configuration-card"><h2>Diagnostics</h2><DiagnosticSetupPanel diagnostics={configuration.diagnostics} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='diagnostics')||!!progress||invalidated} onreview={reviewDiagnostics} onediting={active=>setupEditing=active?'diagnostics':null}/></section>{/if}
   {#if configuration.transients}<section class="configuration-card"><h2>Transient response</h2><TransientSetupPanel transients={configuration.transients} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='transients')||!!progress||invalidated} onreview={reviewTransients} onediting={active=>setupEditing=active?'transients':null}/></section>{/if}
   {#if configuration.petrol_operation}<section class="configuration-card"><h2>Petrol operation</h2><PetrolOperationPanel settings={configuration.petrol_operation} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='petrol')||!!progress||invalidated} onreview={reviewPetrol} onediting={active=>setupEditing=active?'petrol':null}/></section>{/if}
   {#if configuration.level_sensor}<section class="configuration-card"><h2>Gas level</h2><LevelSensorPanel settings={configuration.level_sensor} {sample} connected={canRead&&configuration.session===session.session&&!invalidated} oncapture={captureLevel} oncalculate={calculateLevel} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='level')||!!progress||invalidated} onreview={reviewLevel} onediting={active=>setupEditing=active?'level':null}/></section>{/if}
   {#if configuration.heating}<section class="configuration-card"><h2>Injector heating</h2><InjectorHeatingPanel settings={configuration.heating} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='heating')||!!progress||invalidated} onreview={reviewHeating} onediting={active=>setupEditing=active?'heating':null}/></section>{/if}
   {#if configuration.extra_injections}<section class="configuration-card"><h2>Extra injections</h2><ExtraInjectionsPanel settings={configuration.extra_injections} disabled={busy||saving||editing||(setupEditing!==null&&setupEditing!=='extra')||!!progress||invalidated} onreview={reviewExtra} onediting={active=>setupEditing=active?'extra':null}/></section>{/if}
  </div>
  {#if configuration.notes&&!comparison&&pane==='setup'}<section class="configuration-notes"><h2>Notes</h2><p>{configuration.notes}</p></section>{/if}
 {:else}
  <div class="configuration-empty"><Icon name="settings" size={36}/><h2>{busy?'Reading configuration…':'Load a configuration'}</h2><p>{busy?'':'Read the ECU or open an AEB configuration file.'}</p></div>
 {/if}
 <input class="sr-only" type="file" bind:this={compareInput} onchange={compareFile} accept=".ml8,.ini" aria-label="Choose another configuration to compare" tabindex="-1"/>
 <input class="sr-only" type="file" bind:this={input} onchange={open} accept=".ml8,.ini" aria-label="Open an AEB configuration" tabindex="-1"/>
</section>
<style>
 .reset-note{font-size:12px;color:#61717e;margin:0 0 16px}
 .configuration-tabs{display:flex;gap:4px;margin:18px 0;border-bottom:1px solid #dfe6eb}.configuration-tabs button{font:inherit;font-size:13px;padding:10px 14px;border:0;border-bottom:2px solid transparent;background:transparent;color:#81909b;cursor:pointer}.configuration-tabs button.chosen{color:#28755e;border-bottom-color:#287b65}.configuration-tabs button:disabled{opacity:.5;cursor:default}.map-empty{padding:50px 20px;text-align:center;color:#81909b;background:white;border:1px solid #e0e6eb;border-radius:9px;font-size:13px}.configuration-comparison{background:white;border:1px solid #dbe6e0;border-radius:9px;padding:20px;margin-bottom:20px}.comparison-heading{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:12px}.comparison-heading h2{margin:0}.comparison-warning{background:#fff7e8;color:#8c6529;border-radius:5px;font-size:12px;line-height:1.6;padding:10px 12px;margin:12px 0}.configuration-comparison table{width:100%;table-layout:fixed;border-collapse:collapse;font-size:12px}.configuration-comparison th,.configuration-comparison td{padding:12px 8px;border-bottom:1px solid #edf0f3;text-align:left;overflow-wrap:anywhere;vertical-align:top}.configuration-comparison thead th{font-size:11px;font-weight:400;color:#7c8993}.configuration-comparison th:first-child{width:42%;padding-left:0}.configuration-comparison tbody th{font-weight:500}.configuration-comparison td{font-variant-numeric:tabular-nums}.configuration-comparison td:last-child{font-weight:600}.other-differences{font-size:12px;color:#61717e;margin-top:16px}.other-differences summary{cursor:pointer}.configuration-comparison small{display:block;font-size:10px;color:#8b969f;font-weight:400;margin-bottom:4px}
 .read-progress{background:#fff;border:1px solid #e0e6eb;border-radius:8px;padding:14px 16px;margin-bottom:18px}.read-progress>div{display:flex;justify-content:space-between;gap:12px;font-size:12px;color:#61717e;margin-bottom:9px;font-variant-numeric:tabular-nums}.read-progress progress{appearance:none;display:block;width:100%;height:6px;border:0;border-radius:4px;overflow:hidden;background:#e9efed;accent-color:#287b65}.read-progress progress::-webkit-progress-bar{background:#e9efed;border-radius:4px}.read-progress progress::-webkit-progress-value{background:#287b65;border-radius:4px;transition:width .12s linear}.read-progress progress::-moz-progress-bar{background:#287b65;border-radius:4px}
 .warm-start{margin-top:12px!important}.configuration-card input[type="checkbox"]{width:18px;height:18px;accent-color:#287b65;cursor:pointer}
 .temperature-rounding{display:block;color:#71808d;font-weight:400;font-size:11px;margin-top:5px}
 .message span{overflow-wrap:anywhere}
 .card-heading{display:flex;align-items:center;justify-content:space-between;margin-bottom:14px}.card-heading h2{margin:0}.edit-button{font:inherit;font-size:12px;color:#28755e;cursor:pointer;padding:4px 9px;border:1px solid #dce8e2;border-radius:5px;background:#f7fbf9}.configuration-card select,.configuration-card input{font:inherit;color:inherit;border:1px solid #cdd8de;border-radius:5px;background-color:white;padding:6px 8px;height:34px}.configuration-card input{width:90px;text-align:right}.configuration-card select{width:160px;padding-right:28px;background-position:right 8px center}.edit-actions{display:flex;gap:8px;justify-content:flex-end;margin-top:22px}.edit-actions .button{height:34px;font-size:12px}
 .configuration-workspace{margin-top:24px}.configuration-heading{display:flex;align-items:center;justify-content:space-between;gap:18px;margin-bottom:22px}.configuration-heading>div{display:flex;align-items:center;gap:12px}.configuration-heading h1{font-size:21px}.readonly{font-size:10px;color:#7b8894;border:1px solid #dce3e8;border-radius:4px;padding:3px 6px;white-space:nowrap}.configuration-actions{flex-wrap:wrap;justify-content:flex-end;gap:8px!important}.configuration-actions .button{height:36px;font-size:12px;padding:0 11px}
 .configuration-source{display:flex;align-items:center;gap:12px;margin:0 0 16px;flex-wrap:wrap}.configuration-source strong{font-size:14px;font-weight:600;overflow-wrap:anywhere}.configuration-source span{font-size:10px;padding:4px 7px;border-radius:4px;background:#eaf5f1;color:#28755e}.configuration-source .demo{background:#fff4dd;color:#956615}time{font-size:11px;color:#8995a0;margin-left:auto}.configuration-groups{display:grid;grid-template-columns:1fr 1fr;gap:20px}.configuration-card,.configuration-notes{background:#fff;border:1px solid #e0e6eb;border-radius:9px;padding:20px}h2{font-size:14px;font-weight:650;margin:0 0 14px}dl{margin:0}dl>div{display:flex;align-items:baseline;justify-content:space-between;gap:20px;padding:13px 0;border-bottom:1px solid #edf0f3;font-size:13px}dl>div:last-child{border-bottom:0;padding-bottom:0}dt{color:#71808d}dd{margin:0;color:#263846;font-weight:550;text-align:right;font-variant-numeric:tabular-nums}dd small{font-size:11px;color:#81909b;margin-left:5px;font-weight:400}dd.unavailable{font-size:12px;font-weight:400;color:#a2abb3}.configuration-notes{margin-top:20px}.configuration-notes p{font-size:13px;color:#61717e;white-space:pre-wrap;margin:0;overflow-wrap:anywhere}.configuration-empty{display:flex;align-items:center;flex-direction:column;text-align:center;padding:90px 20px;color:#96a3ad;gap:14px}.configuration-empty h2{font-size:19px;color:#516370;margin:0}.configuration-empty p{font-size:13px;margin:0}
 @media(max-width:900px){.configuration-heading{align-items:flex-start;flex-wrap:wrap}.configuration-groups{gap:14px}.configuration-card{padding:16px}}
 @media(max-width:600px){.configuration-groups{grid-template-columns:1fr}.configuration-actions{width:100%;justify-content:flex-start}.configuration-heading{gap:14px}.configuration-heading h1{font-size:19px}dl>div{gap:12px}}
</style>
