import test from 'node:test';
import assert from 'node:assert/strict';
import {statsRange,summarize} from '../src/statistics.js';
const date='2024-02-29';
const range=statsRange('month',date,date);
const calc=(extra,rows=[])=>summarize({tasks:[],...extra},rows,range,['study','training','voice','other']);
const task={date,category:'study',done:true,time:'10:00',end:'11:00'};
test('periods include today, leap days and no future days',()=>{
  assert.equal(range.start,'2024-02-01');
  assert.equal(range.next,null);
  assert.equal(statsRange('30',date,date).start,'2024-01-31');
  assert.equal(statsRange('365',date,date).start,'2023-03-02');
  assert.equal(statsRange('year','2023-06-01',date).end,'2023-12-31');
  assert.equal(statsRange('month','2025-01-01',date).end,date);
  assert.equal(calc({}).days.length,29);
});
test('full days require a plan and exclude incomplete days',()=>{
  const result=calc({tasks:[task,{...task,date:'2024-02-28'},{...task,date:'2024-02-27',done:false},{...task,date:'2024-01-31'}],
    habits:[{title:'A',marks:{[date]:'done','2024-02-28':'rest'}}],journal:{'2024-02-25':{rest:true}}});
  assert.deepEqual([result.full,result.active,result.best,result.done,result.rest,result.habits[0].marks],[2,3,2,2,1,1]);
  assert.equal(result.scheduled,7200);
  assert.equal(result.weekdays[3],1);
  assert.equal(calc({}).active,0);
});
test('timer overrides schedule per category and training is counted once',()=>{
  const result=calc({tasks:[task,{...task,title:'Gym',category:'training',duration:30}],
    focusSessions:[{day:date,category:'study',seconds:1200},{day:date,category:'training',seconds:1800}]},
    [{performedAt:date+' 11:00:00',title:'Gym',durationSeconds:3060}]);
  assert.equal(result.seconds,4260);
  assert.equal(result.recorded,1260);
  assert.equal(result.scheduled,0);
});
test('recurring vocal sessions match the diary schedule',()=>{
  const result=calc({vocal:{weekday:4},tasks:[{...task,category:'voice',externalId:'vocal|'+date}]});
  assert.equal(result.total,5);
  assert.equal(result.full,1);
});
