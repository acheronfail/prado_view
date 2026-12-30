import test from 'node:test';
import assert from 'node:assert/strict';
import {captureProblem,captureText,comparePosition} from './seat-comparison.ts';

function sample(payload='01 01'){
 return {device:'one',captured:'12 pm',report:{adapter:'ELM327 V1.5',reads:[
  {request:'21E1',frames:['84F05861E1010110'],local_data:[payload]},
  {request:'21E2',frames:['84F05861E2010111'],local_data:['01 01']},
  {request:'13',frames:['83F05853915302'],candidate_dtcs:['B1153']}
 ]}};
}

test('the three captured Prado replies can be compared without assigning a sensor state',()=>{
 const s=[sample(),sample(),sample()];
 assert.equal(captureProblem(s.slice(0,2),s[2]),'');
 assert.equal(comparePosition(s,'21E1'),'Unchanged');
 assert.equal(comparePosition(s,'21E2'),'Unchanged');
 assert.match(captureText(s),/Forward again .*\n21E1  84F05861E1010110\n21E2  84F05861E2010111\n13  83F05853915302/);
});
test('only highlight data bits which change and return, excluding DTC and checksum',()=>{
 const s=[sample(),sample('81 04'),sample('01 05')];
 s[1].report.reads[1].frames=['different framing'];
 s[1].report.reads[2].frames=['different codes'];
 assert.equal(comparePosition(s,'21E1'),'Switched back · byte 1 mask 0x80, byte 2 mask 0x01');
 assert.equal(comparePosition(s,'21E2'),'Unchanged');
 assert.equal(comparePosition(s,'13'),'');
 assert.equal(comparePosition([sample(),sample('02 02'),sample('02 02')],'21E1'),'Changed without switching back');
});
test('avoid comparing missing, ambiguous or mismatched samples',()=>{
 assert.equal(comparePosition([sample(),sample('01'),sample()],'21E1'),'Cannot align payloads');
 const invalid=sample();
 invalid.report.reads[0].frames.push('another');
 assert.equal(comparePosition([sample(),invalid,sample()],'21E1'),'Cannot align payloads');
 invalid.report.reads[0].negative_response='12';
 assert.ok(captureProblem([],invalid));
 assert.ok(captureProblem([],{...sample(),report:{reads:null}}));
 assert.ok(captureProblem([sample()],{...sample(),device:'other'}));
 assert.ok(captureProblem([],{...sample(),report:{error:'NO DATA'}}));
});
