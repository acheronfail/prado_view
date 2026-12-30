import test from 'node:test';
import assert from 'node:assert/strict';
import {get} from 'svelte/store';

test('system follows a live appearance change, overrides persist in selection order',async t=>{
 const media=Object.assign(new EventTarget(),{matches:true});
 const root={dataset:{appearance:'system'}};
 globalThis.document={documentElement:root};
 globalThis.window={matchMedia:query=>{
  assert.equal(query,'(prefers-color-scheme: dark)');
  return media;
 }};
 const saves=[];
 t.mock.method(globalThis,'fetch',async (url,options)=>{
  assert.equal(url,'api/appearance');
  saves.push(JSON.parse(options.body));
  return new Response(null,{status:202});
 });
 const {chooseAppearance,signalColor,saveFailed}=await import('./appearance.ts');
 const switchSystem=dark=>{
  media.matches=dark;
  media.dispatchEvent(new Event('change'));
 };
 assert.equal(root.dataset.theme,'dark');
 const line='#214d94';
 assert.notEqual(get(signalColor)(line),line);
 switchSystem(false);
 assert.equal(root.dataset.theme,'light');
 assert.equal(get(signalColor)(line),line);
 chooseAppearance('light');
 switchSystem(true);
 assert.equal(root.dataset.theme,'light');
 chooseAppearance('dark');
 switchSystem(false);
 assert.equal(root.dataset.theme,'dark');
 await chooseAppearance('system');
 assert.equal(root.dataset.theme,'light');
 assert.deepEqual(saves,['light','dark','system']);
 assert.equal(get(saveFailed),false);
});
