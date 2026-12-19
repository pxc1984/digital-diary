import { asDate, dateKey, shiftDay } from './dates.js';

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
      (row.totalVolume === null || (Number.isFinite(row.totalVolume) && row.totalVolume >= 0)) &&
      Array.isArray(row.exercises) && row.exercises.every(name => typeof name === 'string');
  });
}

export function readLyfta(text) {
  let data;
  try { data = JSON.parse(text); } catch { /* Report the same format error below. */ }
  if (!validWorkouts(data?.workouts) || !data.workouts.length)
    throw new Error('Выбери JSON с тренировками Lyfta из чата.');
  return data.workouts.map(({workoutId, title, performedAt, totalVolume, exercises}) =>
    ({workoutId, title, performedAt, totalVolume, exercises}));
}

export function mergeWorkouts(previous = [], rows) {
  const byId = new Map([...previous, ...rows].map(row => [row.workoutId, row]));
  return [...byId.values()].sort((a,b) => b.performedAt.localeCompare(a.performedAt));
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
