import { asDate, dateKey, shiftDay, monthKey } from './dates.js';

// Only used to namespace browser data after the server has authenticated the user.
export function lyftaKey(token) {
  const payload = token.split('.')[1].replace(/-/g,'+').replace(/_/g,'/');
  const { sub } = JSON.parse(atob(payload));
  if (!/^\d+$/.test(sub)) throw new Error('Не удалось определить аккаунт.');
  return 'moy-ritm:lyfta:' + sub;
}

export function savedLyfta(key) {
  const rows = JSON.parse(localStorage.getItem(key) ?? '[]');
  if (!validWorkouts(rows)) throw new Error('Не удалось прочитать историю Lyfta.');
  return rows;
}

export function validWorkouts(rows) {
  return Array.isArray(rows) && rows.every(row => {
    if (!Number.isSafeInteger(row?.workoutId) || row.workoutId <= 0 ||
        typeof row.title !== 'string' || typeof row.performedAt !== 'string' ||
        !/^\d{4}-\d{2}-\d{2}[ T](?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d+)?Z?$/.test(row.performedAt)) return false;
    const day = row.performedAt.slice(0,10);
    return dateKey(asDate(day)) === day &&
      [row.timerSeconds,row.durationSeconds,row.manualSeconds].every(n=>n==null || (Number.isInteger(n) && n>0 && n<=86400)) &&
      (row.totalVolume === null || (Number.isFinite(row.totalVolume) && row.totalVolume >= 0)) &&
      Array.isArray(row.exercises) && row.exercises.every(name => typeof name === 'string');
  });
}

export function readLyfta(text) {
  let data;
  try { data = JSON.parse(text); } catch { /* Report the same format error below. */ }
  if (!validWorkouts(data?.workouts) || !data.workouts.length)
    throw new Error('Выбери JSON с тренировками Lyfta из чата.');
  return data.workouts.map(({workoutId,title,performedAt,totalVolume,exercises,timerSeconds,durationSeconds}) =>
    ({workoutId,title,performedAt,totalVolume,exercises,
      ...(timerSeconds ? {timerSeconds} : {}), ...(durationSeconds ? {durationSeconds} : {})}));
}

export function mergeWorkouts(previous = [], rows) {
  const byId = new Map(previous.map(row => [row.workoutId,row]));
  for(const row of rows) byId.set(row.workoutId,{...byId.get(row.workoutId),...row});
  return [...byId.values()].sort((a,b) => b.performedAt.localeCompare(a.performedAt));
}

export function timeLabel(seconds) {
  const h=Math.floor(seconds/3600), m=Math.floor(seconds/60)%60, s=seconds%60;
  return [h && `${h} ч`,m && `${m} мин`,s && `${s} с`].filter(Boolean).join(' ') || '0 мин';
}

export function workoutTime(row) {
  const full=row.manualSeconds ?? row.durationSeconds;
  return { seconds:full ?? row.timerSeconds ?? 0, partial:!full && !!row.timerSeconds };
}

// Match completed entries one-to-one. Different workouts on the same day still count.
export function monthTime(tasks,rows,day) {
  const month=monthKey(day);
  const plan=tasks.filter(t=>t.done && t.category==='training' && monthKey(t.date)===month);
  const result={plan:plan.reduce((sum,t)=>sum+(t.duration??0)*60,0),added:0,partial:0,missing:0,matched:0};
  const available=[...plan];
  const normalize=s=>s.trim().replace(/\s+/g,' ').toLowerCase();
  for(const row of rows){
    const date=row.performedAt.slice(0,10);
    if(monthKey(date)!==month || row.timeMode==='skip') continue;
    const index=row.timeMode==='add' ? -1 : available.findIndex(t=>t.date===date && normalize(t.title)===normalize(row.title));
    const existing=index<0 ? 0 : (available.splice(index,1)[0].duration??0)*60;
    const {seconds,partial}=workoutTime(row);
    if(index>=0) result.matched++;
    if(!seconds && !existing) result.missing++;
    if(partial && seconds>existing) result.partial++;
    result.added+=Math.max(0,seconds-existing);
  }
  return {...result,total:result.plan+result.added};
}

export function lyftaStats(rows, period, today = dateKey()) {
  const start = period === 'all' ? '' : period === 'month' ? today.slice(0,8)+'01' : shiftDay(today, 1 - Number(period));
  const sessions = rows.filter(row => {
    const day = row.performedAt.slice(0,10);
    return day >= start && day <= today;
  });
  const counts = new Map();
  let volume = null;
  for (const row of sessions) {
    if (row.totalVolume !== null) volume = (volume ?? 0) + row.totalVolume;
    for (const name of new Set(row.exercises)) counts.set(name, (counts.get(name) ?? 0) + 1);
  }
  return { sessions, volume, unique: counts.size,
    top: [...counts].sort((a,b) => b[1] - a[1]).slice(0,5) };
}
