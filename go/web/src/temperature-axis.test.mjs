import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {temperatureAxisChoice,validTemperatureAxes,temperatureAxisEdits} from './temperature-axis.ts';

test('temperature axis previews and neighbour guards match all 5356 native grid cases',()=>{
 const native=JSON.parse(readFileSync(new URL('../../research/temperature_axes_evidence.json',import.meta.url)));
 const sensors=JSON.parse(readFileSync(new URL('../../research/sensor_selection_evidence.json',import.meta.url)));
 let count=0;
 for(const profile of native.profiles){
  const name=profile.kind==='gas_temperature'?['default','reducer1','reducer2_38','reducer3','reducer4','reducer5','reducer6'][profile.selector&31]:['default','gas1','gas2'][profile.selector>>5];
  const forward=sensors.profiles.find(p=>p.curve===name).forward_c;
  const low=Math.floor(Math.min(...forward)),high=Math.ceil(Math.max(...forward));
  const values=profile.conversions.filter(([n])=>n>=low&&n<=high).map(([value,,stored])=>({value,stored}));
  const points=profile.headings_hot_to_cold.map((x,i)=>({index:i+1,x})).reverse();
  points.push({index:0});
  for(const [index,n,accepted,,stored] of profile.grid){
   const current=profile.headings_hot_to_cold[index-1];
   const fits=(v)=>(index===1||v<profile.headings_hot_to_cold[index-2])&&(index===8||v>profile.headings_hot_to_cold[index]);
   const expected=n===current?current:accepted&&n>=low&&n<=high&&fits(stored)?stored:undefined;
   assert.equal(temperatureAxisChoice(points,values,index,n),expected,`${profile.selector} ${profile.kind} ${index} ${n}`);
   count++;
  }
  assert.equal(profile.over_locked,true);
  for(const index of [-1,0,9,10])assert.equal(temperatureAxisChoice(points,values,index,20),undefined);
 }
 assert.equal(count,5356);
});

test('temperature drafts preserve unchanged raw headings and reject missing, colliding and fractional inputs',()=>{
 const points=[{index:3,x:10},{index:2,x:20},{index:1,x:30},{index:0}];
 const values=[{value:10,stored:11},{value:12,stored:12},{value:15,stored:15},{value:16,stored:16},{value:19,stored:20},{value:21,stored:20},{value:25,stored:25},{value:35,stored:35}];
 assert.equal(validTemperatureAxes(points,values,{1:30,2:20,3:10}),true);
 assert.equal(temperatureAxisChoice(points,values,3,10),10);
 assert.equal(temperatureAxisChoice(points,values,3,19),undefined);
 assert.equal(temperatureAxisChoice(points,values,2,21),20);
 assert.deepEqual(temperatureAxisEdits(points,values,{1:30,2:21,3:10}),[]);
 assert.deepEqual(temperatureAxisEdits(points,values,{1:35,2:20,3:12}),[{index:3,celsius:12},{index:1,celsius:35}]);
 assert.equal(validTemperatureAxes(points,values,{1:30,2:15,3:16}),false);
 for(const n of [undefined,NaN,Infinity,12.5,-1000])assert.equal(validTemperatureAxes(points,values,{1:30,2:20,3:n}),false);
});
