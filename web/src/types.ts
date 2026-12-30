import type {DiagnosticReport} from './diagnostic-data';
export type Channel = {id:string;group:number;name:string;petrol:number|null;gas:number|null};
export type Diagnosis = {emergency_starts_used?:number;time:string;faults:{index:number;name:string;known:boolean}[];gas_override_mask?:number;gas_fault_mask?:number;petrol_fault_mask?:number;gas_minutes?:number;petrol_minutes?:number};
export type OBDReading={time:string;value:number};
export type OBDStateReading={time:string;on:boolean};
export type EngineSample={ac_compressor?:OBDStateReading;ltft_bank1?:OBDReading;ltft_bank2?:OBDReading;coolant?:OBDReading;vehicle_speed?:OBDReading;time:string;aux_time?:string;rpm?:number;stft_bank1_pct?:number;stft_bank2_pct?:number;fuel_system_status:[number,number]};
export type Sample = {engine_only?:boolean;engine?:EngineSample;level?:number;level_capture?:boolean;petrol_ms?:number;time:string;rpm:number;mode:string;pressure:number;low_gas_pressure?:number;map:number;channels:Channel[];reducer?:number;gas_temp?:number;battery?:number;diagnosis?:Diagnosis};
export type FuelPeriod={start:string;end:string;count:number;rpm:number;map:number};
export type FuelComparison={session:string;simulated:boolean;reason?:string;petrol?:FuelPeriod;gas?:FuelPeriod;channels?:{id:string;group:number;name:string;petrol:number;on_gas:number;difference:number;percent:number}[]};
export type InjectorStatus={supported:boolean;state:string;channel?:string;expires?:string;kind?:string;mask?:number};
export type InjectorAction={kind:'injector_action'|'diagnosis_action'|'fuel_action'|'bank_action'|'configuration_action'|'calibration_action';time:string;completed_at?:string;operation:string;channel?:string;requested_mask:number;result:string;error?:string;simulated:boolean;before?:Diagnosis;after?:Diagnosis;fuel?:string;observed_mode?:string};
export type CalibrationState={target_rpm?:number;rpm?:number;id:string;active:boolean;stage:string;percent:number;can_stop:boolean;ecu_stage?:number;result?:string;error?:string;backup?:string;after?:string;problems?:string[]};
export type Marker = {id:string;time:string;description?:string};
export type State = {markers?:Marker[];can_reset_emergency_starts?:boolean;calibration?:CalibrationState;configuration_progress?:{stage:string;completed:number;total:number};title?:string;simulated?:boolean;status:string;recording?:boolean;has_recording?:boolean;recording_started?:string;recording_count?:number;source:string;device?:string;error?:string;count:number;started:string;session:string;history?:Sample[];timeline?:{id:string;start:string;end:string};injector?:InjectorStatus;actions?:InjectorAction[];can_clear_faults?:boolean;can_change_fuel?:boolean;can_save_configuration?:boolean};
// Bank 1: blues/teal. Bank 2: complementary copper/amber/gold.
export const colors:Record<string,string>={A:'#214d94',B:'#287bc1',C:'#168d9e',D:'#4f66bc',I:'#536e83',E:'#93431d',F:'#c26b19',G:'#aa8b1a',H:'#ae6049',L:'#7c5835'};
export const channelName=(c:Pick<Channel,'group'|'name'>)=>`${c.name}${c.group===2?"'":""}`;
export const modeName=(m?:string)=>({gas:'On gas',petrol:'On petrol',waiting:'Switching to gas',inactive:'ECU inactive'}[m??'']??'—');
export const active=(s:string)=>['connecting','live','recording','stopping'].includes(s);

export type OBDState={inspection?:DiagnosticReport;diagnostic_command?:string;compressor_enabled?:boolean;diagnostics?:boolean;status:string;device?:string;error?:string;rate_hz?:number;sample?:EngineSample};
