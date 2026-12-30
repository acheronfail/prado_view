import type {EngineSample,OBDState,Sample} from './types';

// HTTP refreshes often repeat the latest cycle. Keep each actual OBD cycle once.
export function appendOBDHistory(history:EngineSample[],state:OBDState,now=Date.now()):EngineSample[]{
 const sample=state.sample;
 if(state.status!=='connected'||!sample)return history;
 const time=Date.parse(sample.time),age=now-time;
 if(!Number.isFinite(time)||age<0||age>5000)return history;
 const previous=history[history.length-1];
 if(previous&&time<=Date.parse(previous.time))return history;
 return [...history.slice(-8999),sample];
}

export function obdChartSamples(history:EngineSample[]):Sample[]{
 // Only engine metrics are available. NaN leaves AEB-only measurements absent;
 // an unknown mode leaves the unobserved fuel selection unspecified.
 return history.map(engine=>({time:engine.time,engine,mode:'unknown',channels:[],rpm:NaN,pressure:NaN,map:NaN}));
}
