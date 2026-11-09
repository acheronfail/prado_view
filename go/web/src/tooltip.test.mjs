import test from 'node:test';
import assert from 'node:assert/strict';
import {tooltipPosition} from './tooltip.ts';
const host={left:40,top:200,width:700,height:220},viewport={width:1200,height:800},size={width:180,height:170};
test('tooltip prefers the left, keeping newer data to the right unobstructed',()=>{
 const p=tooltipPosition({x:600,y:100},host,viewport,size);
 assert.equal(p.left,408);assert.ok(p.left+p.width<600);
});
test('tooltip flips right near the left edge',()=>{
 const p=tooltipPosition({x:20,y:100},host,viewport,size);
 assert.equal(p.left,32);
});
test('tooltip stays within a narrow viewport and flips above its bottom edge',()=>{
 const h={left:230,top:680,width:220,height:100};
 const p=tooltipPosition({x:190,y:90},h,{width:430,height:800},size);
 assert.ok(h.left+p.left>=8);assert.ok(h.left+p.left+p.width<=422);
 assert.ok(h.top+p.top>=8);assert.ok(h.top+p.top+size.height<=792);
});
test('oversized tooltip shrinks to the visible chart width',()=>{
 const p=tooltipPosition({x:60,y:30},{left:0,top:0,width:130,height:100},{width:130,height:300},{width:270,height:90});
 assert.equal(p.width,114);assert.equal(p.left,8);assert.ok(p.top>=8);
});
