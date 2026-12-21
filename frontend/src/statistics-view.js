import { asDate, dateKey, formatDay } from './dates.js';
import { button, dayData, escape, labels } from './ui.js';
import { sectionHero } from './journal-views.js';
import { authStore } from './auth.js';
import { lyftaKey, savedLyfta, timeLabel } from './lyfta.js';
import { statsRange, summarize } from './statistics.js';

const palette={study:'#778f65',work:'#9b83b2',creative:'#cc8069',voice:'#bc7595',training:'#478683',home:'#d5a348',other:'#8d939f'};
const weekdays=['Пн','Вт','Ср','Чт','Пт','Сб','Вс'];
const fmt=key=>formatDay(key,{day:'numeric',month:'short',year:'numeric'});
const percent=(n,total)=>total?Math.round(n*100/total):0;
const clock=n=>timeLabel(n>=60?Math.floor(n/60)*60:n);
function tabs(action,values,current){
  return values.map(([key,title])=>button(action,title,{style:current===key?'primary':'outline',data:`data-tab="${key}" aria-pressed="${current===key}"`})).join('');
}

function breakdown(data,metric){
  const total=data[metric];
  const rows=data.rows.slice().sort((a,b)=>b[metric]-a[metric]);
  let offset=0;
  const arcs=rows.filter(r=>r[metric]).map(r=>{
    const from=offset;
    offset+=r[metric]*100/total;
    return `${palette[r.id]} ${from}% ${offset}%`;
  });
  return `<section class="card st-breakdown">
    <div class="card-heading"><h2>По разделам</h2><div class="plan-tabs">${tabs('stats-metric',[['seconds','Время'],['done','Задачи']],metric)}</div></div>
    <div class="st-balance">
      <div class="st-ring" aria-hidden="true" style="background:${arcs.length?'conic-gradient('+arcs.join(',')+')':'#e6e9df'}">
        <div><strong>${metric==='seconds'?clock(total):total}</strong><small>${metric==='seconds'?'всего':'выполнено'}</small></div>
      </div>
      <div class="st-table">
        <div class="st-row st-head"><span>Раздел</span><span>Время</span><span>Готово</span></div>
        ${rows.map(r=>`<div class="st-row" style="--ink:${palette[r.id]}">
          <span><i></i>${labels[r.id]}</span><span>${r.seconds?clock(r.seconds):'—'}</span><span>${r.done} / ${r.total}</span>
          <div class="st-track"><i style="width:${total?r[metric]*100/total:0}%"></i></div></div>`).join('')}
      </div>
    </div>
    <p class="st-note">${total?`${metric==='seconds'?'Больше всего времени':'Больше всего выполненных задач'} — ${labels[rows[0].id].toLowerCase()} (${percent(rows[0][metric],total)}%).`:metric==='seconds'?'Здесь появится время из таймера фокуса, тренировок и расписания.':'За этот период пока нет выполненных задач.'}</p>
    <details><summary>Как посчитано время</summary>
      <p>Фокус — ${timeLabel(data.focus)}. Дополнительно из тренировок — ${timeLabel(data.recorded)}. По расписанию — ${timeLabel(data.scheduled)}.</p>
      <p>Для каждого раздела за день берём сохранённые сеансы фокуса. Для тренировок сравниваем их с длительностью занятий из плана и Lyfta и берём большее значение. Если были разные занятия, итог может быть ниже фактического.</p>
      <p>Когда время не записано, используем интервал от начала до конца выполненной задачи. Задачи без времени учитываются только в количестве. События внешнего календаря не включены.</p>
      ${data.partial||data.missing?`<p>В Lyfta по таймерам подходов учтено занятий — ${data.partial}, без времени — ${data.missing}.</p>`:''}
    </details>
  </section>`;
}

function flower(){
  return `<svg viewBox="-16 -16 32 32" aria-hidden="true">${Array.from({length:6},(_,i)=>`<ellipse cy="-8" rx="4.6" ry="7.5" transform="rotate(${i*60})" fill="currentColor"/>`).join('')}<circle r="4.5" fill="#ffdfa1"/></svg>`;
}
function garden(data){
  const annual=data.days.length>31;
  return `<section class="card st-garden"><h2>Сад полных дней</h2>
    <p class="st-note">Цветок за каждый день, когда выполнены все задачи. Без задач — ${data.days.length-data.active} из ${data.days.length} дней.</p>
    ${annual?`<div class="st-year">${[...data.months].map(([key,days])=>{
      const full=days.filter(d=>d.full).length,active=days.filter(d=>d.total).length;
      return `<button data-action="stats-month" ${dayData(key)} title="Открыть месяц">
        <b>${formatDay(key,{month:'short',year:'2-digit'})}</b>
        <span class="st-dots">${days.map(d=>`<i class="${d.full?'bloom':d.done?'bud':d.total?'seed':''}"></i>`).join('')}</span>
        <small>${full} из ${active}</small></button>`;
    }).join('')}</div>`:`<div class="st-calendar">
      ${weekdays.map(d=>`<small>${d}</small>`).join('')}
      ${data.days.map((d,i)=>{
        const title=fmt(d.key)+' · '+(d.total?`выполнено ${d.done} из ${d.total}`:'без задач')+(d.rest?' · отдых':'');
        return `<button data-action="open-day" ${dayData(d.key)} title="${title}" aria-label="${title}"
          class="${d.full?'bloom':d.done?'bud':d.total?'seed':''}" ${i?'':`style="grid-column:${(asDate(d.key).getDay()+6)%7+1}"`}>
          ${d.full?flower():''}<span>${Number(d.key.slice(-2))}</span></button>`;
      }).join('')}</div>`}
    <div class="st-key"><span class="bloom">Всё</span><span class="bud">Часть</span><span class="seed">В плане</span><span>Без задач</span></div>
    <p class="st-note">${annual?'Нажми на месяц, чтобы рассмотреть его по дням.':'Нажми на дату, чтобы открыть записи дня.'}</p>
  </section>`;
}

function patterns(data){
  const peak=Math.max(...data.weekdays);
  const hits=data.habits.filter(h=>h.marks);
  return `<section class="card st-week"><h2>Ритм недели</h2>
    <p class="st-note">Выполненные задачи по дням недели</p>
    <div class="st-bars">${data.weekdays.map((n,i)=>`<div><b>${n}</b><i style="height:${peak?92*n/peak:0}px"></i><span>${weekdays[i]}</span></div>`).join('')}</div>
    <p class="st-note">Лучшая серия полных дней подряд — ${data.best}. Дней с отметкой «Отдых» — ${data.rest}.</p></section>
    <section class="card st-habits"><h2>Привычки</h2><p class="st-note">Всего отметок «Выполнено» — ${hits.reduce((s,h)=>s+h.marks,0)}</p>
      ${hits.length?hits.slice(0,5).map(h=>`<div class="st-habit"><span>${escape(h.title)}</span><b>${h.marks} дн.</b></div>`).join(''):'<p class="st-note">Здесь появятся пять самых частых привычек.</p>'}
      <a href="#habits">К трекеру привычек →</a>
    </section>`;
}

export function statisticsView(state,anchor,{statsPeriod='30',statsMetric='seconds'}){
  const today=dateKey();
  const range=statsRange(statsPeriod,anchor,today);
  let rows=[],error=false;
  try { rows=savedLyfta(lyftaKey(authStore.getToken())); } catch {error=true;}
  const data=summarize(state,rows,range,Object.keys(labels));
  const move=(day,symbol,title)=>button('stats-move','',{symbol,style:'outline icon-button small',data:dayData(day),title});
  return `<div class="st-page">
    ${sectionHero('Статистика','mon rythme',fmt(range.start)+' — '+fmt(range.end),'stats',[
      [clock(data.seconds),'учтено времени'],[data.done+' / '+data.total,'задач выполнено'],
      [data.full+' / '+data.active,'полных дней из дней с задачами'],
      [data.total?percent(data.done,data.total)+'%':'—','плана выполнено']
    ],'sage')}
    <div class="st-controls"><div class="plan-tabs">${tabs('stats-period',[['30','30 дней'],['365','365 дней'],['month','Месяц'],['year','Год']],statsPeriod)}</div>
      <div class="plan-tabs">${move(range.previous,'left','Предыдущий период')}
        ${button('stats-move','Сегодня',{style:'outline',data:dayData(today)})}
        ${range.next?move(range.next,'right','Следующий период'):''}</div></div>
    ${error?'<p class="st-note">Не удалось прочитать Lyfta. Показаны данные дневника.</p>':''}
    ${!data.total&&!data.seconds?'<p class="st-note">За этот период нет задач и записанного времени. Можно выбрать другой период или дату вверху.</p>':''}
    <div class="st-grid">${breakdown(data,statsMetric)}${garden(data)}${patterns(data)}</div>
    <p class="st-note">Задачи считаются по дате в плане. Дни без задач не входят в долю полных дней. Время Lyfta доступно в браузере, куда загружены тренировки.</p>
  </div>`;
}
