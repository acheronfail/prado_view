import test from 'node:test';
import assert from 'node:assert/strict';
import {get} from 'svelte/store';
import {createChartCollapse} from './chart-collapse.ts';

function preferencesAPI(initial={allCollapsed:false,charts:{}}){
 let saved=initial;
 return async (_url,options)=>{
  if(options){saved=JSON.parse(options.body);return new Response(null,{status:204});}
  return Response.json(saved);
 };
}
test('charts start expanded and closed charts survive reopening',async()=>{
 const request=preferencesAPI(),charts=createChartCollapse(request);
 await charts.load();
 assert.deepEqual(get(charts),{allCollapsed:false,charts:{}});
 await charts.toggle('gas:Petrol');
 const reopened=createChartCollapse(request);
 await reopened.load();
 assert.deepEqual(get(reopened),{allCollapsed:false,charts:{'gas:Petrol':true}});
 await reopened.toggle('gas:Petrol');
 assert.equal(get(reopened).charts['gas:Petrol'],false);
});
test('modifier toggles all to the clicked chart target, including charts mounted later',async()=>{
 const charts=createChartCollapse(preferencesAPI());
 await charts.toggle('gas:Petrol');
 await charts.toggle('gas:Gas',true);
 assert.deepEqual(get(charts),{allCollapsed:true,charts:{}});
 await charts.toggle('obd:Short-term fuel trim');
 assert.equal(get(charts).charts['obd:Short-term fuel trim'],false);
 await charts.toggle('gas:Petrol',true);
 assert.deepEqual(get(charts),{allCollapsed:false,charts:{}});
});
test('clicks during load and rapid toggles preserve ordering',async()=>{
 const charts=createChartCollapse(preferencesAPI({allCollapsed:false,charts:{'gas:Petrol':true}}));
 await Promise.all([charts.toggle('gas:Petrol'),charts.toggle('gas:Gas'),charts.toggle('gas:Gas')]);
 assert.deepEqual(get(charts),{allCollapsed:false,charts:{'gas:Petrol':false,'gas:Gas':false}});
});
test('unavailable or malformed saved preferences leave charts usable',async()=>{
 for(const request of [async()=>{throw Error('offline');},async()=>Response.json({allCollapsed:'wrong',charts:[]})]){
  const charts=createChartCollapse(request);
  await charts.load();
  assert.deepEqual(get(charts),{allCollapsed:false,charts:{}});
 }
});
