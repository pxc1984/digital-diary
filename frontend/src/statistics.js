import { asDate, monthKey, shiftDay, shiftMonth } from './dates.js';
import { monthTime } from './lyfta.js';

export function statsRange(period,anchor,today) {
  const end=anchor>today ? today : anchor;
  if(period==='month'||period==='year'){
    const start=period==='year' ? end.slice(0,4)+'-01-01' : monthKey(end);
    const next=shiftMonth(start,period==='year'?12:1);
    return {start,end:next>today ? today : shiftDay(next,-1),previous:shiftDay(start,-1),next:next>today ? null : next};
  }
  const span=period==='365'?365:30;
  const start=shiftDay(end,1-span);
  return {start,end,previous:shiftDay(start,-1),next:end===today?null:[today,shiftDay(end,span)].sort()[0]};
}

const minutes=t=>Number(t.slice(0,2))*60+Number(t.slice(3,5));
function plannedMinutes(t) {
  return t.duration || (t.time && t.end ? Math.max(0,minutes(t.end)-minutes(t.time)) : 0);
}

export function summarize(state,workouts,range,categories) {
  const {start,end}=range;
  const days=new Map(), months=new Map();
  const sections=Object.fromEntries(categories.map(id=>[id,{id,total:0,done:0,focus:0,recorded:0,scheduled:0,seconds:0}]));
  for(let key=start;key<=end;key=shiftDay(key,1)){
    const month=monthKey(key);
    const day={key,total:0,done:0,rest:!!state.journal?.[key]?.rest,focus:{},planned:{},training:[],lyfta:[]};
    days.set(key,day);
    if(!months.has(month))months.set(month,[]);
    months.get(month).push(day);
  }
  const vocalDays=new Set();
  for(const t of state.tasks){
    const day=days.get(t.date);
    if(!day)continue;
    if(t.externalId==='vocal|'+t.date)vocalDays.add(t.date);
    const section=sections[t.category];
    day.total++; section.total++;
    if(!t.done)continue;
    day.done++; section.done++;
    if(t.category==='training')day.training.push(t);
    else day.planned[t.category]=(day.planned[t.category]??0)+plannedMinutes(t)*60;
  }
  for(const s of state.focusSessions??[]){
    const day=days.get(s.day);
    if(day)day.focus[s.category]=(day.focus[s.category]??0)+s.seconds;
  }
  for(const w of workouts)days.get(w.performedAt.slice(0,10))?.lyfta.push(w);
  let best=0,streak=0,partial=0,missing=0;
  const weekdays=Array(7).fill(0);
  for(const day of days.values()){
    const weekday=asDate(day.key).getDay();
    if(state.vocal?.weekday===weekday && !vocalDays.has(day.key)){
      day.total++; sections.voice.total++;
    }
    day.full=day.total>0 && day.done===day.total;
    weekdays[(weekday+6)%7]+=day.done;
    streak=day.full ? streak+1 : 0;
    best=Math.max(streak,best);
    const exercise=monthTime(day.training,day.lyfta,day.key);
    partial+=exercise.partial;
    missing+=exercise.missing;
    for(const section of Object.values(sections)){
      const id=section.id;
      const focus=day.focus[id]??0;
      const recorded=id==='training'?exercise.total:0;
      const estimate=id==='training'?day.training.reduce((n,t)=>n+plannedMinutes(t)*60,0):day.planned[id]??0;
      // Focus and imported durations can describe the same activity.
      section.focus+=focus;
      section.recorded+=Math.max(0,recorded-focus);
      section.scheduled+=focus||recorded ? 0 : estimate;
      section.seconds+=Math.max(focus,recorded)||estimate;
    }
  }
  const list=[...days.values()];
  const rows=Object.values(sections);
  const sum=field=>rows.reduce((n,r)=>n+r[field],0);
  const habits=(state.habits??[]).map(h=>({title:h.title,marks:Object.entries(h.marks).filter(([key,v])=>days.has(key)&&v==='done').length})).sort((a,b)=>b.marks-a.marks);
  return {rows,months,days:list,weekdays,best,partial,missing,habits,
    full:list.filter(d=>d.full).length,active:list.filter(d=>d.total).length,rest:list.filter(d=>d.rest).length,
    total:sum('total'),done:sum('done'),seconds:sum('seconds'),scheduled:sum('scheduled'),focus:sum('focus'),recorded:sum('recorded')};
}
