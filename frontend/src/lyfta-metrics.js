import { dateKey, shiftDay } from './dates.js';

const daysBetween = (a,b) => Math.round((Date.parse(b)-Date.parse(a))/86400000);
const dayOf = row => row.performedAt.slice(0,10);

export function series(rows,period,metric,today=dateKey()) {
  const oldest = rows.reduce((first,row)=>dayOf(row)<first ? dayOf(row) : first,today);
  const start = period==='all' ? oldest : period==='month' ? today.slice(0,8)+'01' : shiftDay(today,1-Number(period));
  const days = daysBetween(start,today)+1;
  const step = days<=14 ? 1 : days<=31 ? 3 : days<=98 ? 7 : Math.ceil(days/12);
  const bins = Array.from({length:Math.ceil(days/step)},(_,i)=>{
    const from = shiftDay(start,i*step);
    const to = shiftDay(start,Math.min(days,(i+1)*step)-1);
    return {from,to,value:0};
  });
  const previous = shiftDay(start,-days);
  let before=0, total=0;
  for (const row of rows) {
    const day = dayOf(row);
    if(day<previous || day>today) continue;
    const value = metric==='volume' ? row.totalVolume : 1;
    const add = n => value===null || n===null ? null : n+value;
    if(day<start) before=add(before);
    else {
      const bin = bins[Math.floor(daysBetween(start,day)/step)];
      bin.value=add(bin.value);
      total=add(total);
    }
  }
  const delta = oldest<=previous && before>0 && total!==null ? Math.round((total-before)*100/before) : null;
  return {bins,step,delta,days,start,total};
}

// Approximate primary groups only. A session contributes at most once to each axis.
const groups = [
  ['Грудь',/bench press|chest press|seated fly|chest fly|push[ -]?up|жим лёжа|отжимани/],
  ['Плечи',/lateral raise|shoulder press|overhead press|front raise|battling ropes|разведени.*сторон|жим стоя/],
  ['Трицепс',/triceps|pushdown|dip on floor|трицепс/],
  ['Спина',/pull[ -]?up|pulldown|chin[ -]?up|\brow\b|hyperextension|подтягив|тяга блока|гиперэкстен/],
  ['Бицепс',/biceps? curl|preacher curl|hammer curl|бицепс/],
  ['Предплечья',/wrist curl|forearm curl|сгибание запяст/],
  ['Пресс',/plank|crunch|leg raise|sit[ -]?up|планка|скручив/],
  ['Передняя часть бедра',/squat|leg press|leg extension|lunge|присед|выпад|жим ног/],
  ['Задняя часть бедра',/deadlift|leg curl|становая тяга|румынская тяга|сгибание ног/],
  ['Ягодицы',/squat|hip thrust|hip abduction|hip extension|donkey kickback|glute bridge|deadlift|lunge|ягодич|присед|выпад/],
  ['Икры',/calf raise|подъём.*носк/]
];

export function muscleStats(sessions){
  return groups.map(([name,pattern])=>{
    const names = new Set();
    let count=0,last='';
    for(const row of sessions){
      const matches=row.exercises.filter(ex=>{
        const key=ex.trim().toLowerCase();
        return !/stretch|растяж|yoga|pose|mobility/.test(key) && pattern.test(key);
      });
      if(!matches.length)continue;
      count++;
      if(dayOf(row)>last)last=dayOf(row);
      matches.forEach(ex=>names.add(ex.trim()));
    }
    return {name,count,last,names:[...names]};
  });
}
