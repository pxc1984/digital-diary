import test from 'node:test';
import assert from 'node:assert/strict';
import { series, muscleStats } from '../src/lyfta-metrics.js';
import { lyftaStats } from '../src/lyfta.js';

const row=(day,exercises=[],totalVolume=0)=>({performedAt:day+' 10:00:00',exercises,totalVolume});
test('calendar month and 12 weekly bins include both endpoints',()=>{
  const rows=[row('2026-03-02'),row('2026-03-01'),row('2026-02-28'),row('2025-12-09')];
  assert.equal(lyftaStats(rows,'month','2026-03-01').sessions.length,1);
  const weekly=series(rows,'84','count','2026-03-01');
  assert.equal(weekly.bins.length,12);
  assert.equal(weekly.bins.at(-1).value,2);
  assert.equal(weekly.delta,null);
  assert.equal(series([rows[1]],'all','count','2026-03-01').bins.length,1);
});
test('missing volume is distinct from zero and prevents comparison',()=>{
  const data=series([row('2026-05-01',[],10),row('2026-05-14',[],null)],'7','volume','2026-05-14');
  assert.equal(data.bins[0].value,0);
  assert.equal(data.bins.at(-1).value,null);
  assert.equal(data.delta,null);
});
test('one mark per session, ignoring stretches and unknown names',()=>{
  const result=muscleStats([row('2026-03-02',['Plank','Crunch','Crunch']),row('2026-02-01',['Plank','Squat Stretch','Other'])]);
  const abs=result.find(group=>group.name==='Пресс');
  assert.equal(abs.count,2);
  assert.equal(abs.last,'2026-03-02');
  assert.equal(result.filter(group=>group.count).length,1);
});
