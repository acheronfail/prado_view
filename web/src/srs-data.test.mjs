import test from 'node:test';
import assert from 'node:assert/strict';
import {summary,bits,delta} from './srs-data.ts';

const a={request:'21E1',frames:['84F05861E1010110']};
test('byte views strip framing and preserve service 13 data',()=>{
 assert.equal(summary(a),'01 01');
 assert.equal(bits(a),'00000001 00000001');
 assert.equal(summary({request:'13',frames:['83F05853915302']}),'91 53');
 assert.equal(summary({request:'14',frames:['81F058541D']}),'ACK');
});
test('align the same request and compare only data bits',()=>{
 assert.equal(delta(a,a),'Unchanged');
 assert.equal(delta(a,{...a,frames:['84F05861E1810493']}),'XOR 80 05');
 assert.equal(delta(a,{...a,request:'21E2'}),'—');
 assert.equal(delta(a,undefined),'—');
});
test('keep declined, partial and multiple replies distinct',()=>{
 const declined={...a,negative_response:'12'};
 assert.equal(summary(declined),'NRC 12');
 assert.equal(bits(declined),'');
 assert.equal(delta(a,{...declined,frames:['83F0587F21127D']}),'Different reply');
 assert.equal(delta(a,{...a,frames:[...a.frames,...a.frames]}),'Different reply');
 assert.equal(delta(a,{...a,frames:['83F05861E1010E']}),'Different reply');
});
