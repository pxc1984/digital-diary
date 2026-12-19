import test from 'node:test';
import assert from 'node:assert/strict';
import { mergeWorkouts,monthTime,readLyfta,timeLabel } from '../src/lyfta.js';

const day='2026-02-20';
const task={title:'Прогулка',date:day,category:'training',duration:30,done:true};
const row={workoutId:1,performedAt:day+' 10:00:00',title:' прогулка ',timerSeconds:700,exercises:[],totalVolume:0};
const parse = item=>readLyfta(JSON.stringify({workouts:[item]}));

test('months, incomplete plans and seconds',()=>{
  const total=monthTime([task,{...task,done:false}],[{...row,title:'Другой зал'},{...row,performedAt:'2026-01-31 13:00:00'}],day);
  assert.equal(timeLabel(total.total),'41 мин 40 с');
  assert.equal(total.partial,1);
});
test('match once, preserve overrides, avoid doubling on re-import',()=>{
  assert.equal(monthTime([task],[row],day).total,1800);
  assert.equal(monthTime([task],[row,{...row,workoutId:2}],day).total,2500);
  const rows=mergeWorkouts([{...row,manualSeconds:3600}],parse({...row,timerSeconds:undefined}));
  assert.equal(rows[0].timerSeconds,700);
  assert.equal(monthTime([task],rows,day).total,3600);
  assert.equal(monthTime([task],[{...row,timeMode:'add'}],day).total,2500);
  assert.equal(monthTime([],[{...row,timeMode:'skip'}],day).total,0);
});
test('full duration replaces timers, unknown duration is flagged',()=>{
  assert.equal(monthTime([],parse({...row,durationSeconds:2400}),day).total,2400);
  assert.equal(monthTime([],parse({...row,timerSeconds:undefined}),day).missing,1);
  assert.throws(()=>parse({...row,timerSeconds:-1}));
});
