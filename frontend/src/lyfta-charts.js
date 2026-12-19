import { dateKey, formatDay } from './dates.js';
import { series, muscleStats } from './lyfta-metrics.js';
import { escape } from './ui.js';

const short = day => formatDay(day,{day:'numeric', month:'short'});
const num = value => value == null ? '—' : value.toLocaleString('ru-RU',{maximumFractionDigits:2});

export function trendChart(rows,period,metric,today=dateKey()) {
  const {bins,step,delta,days,start,total}=series(rows,period,metric,today);
  const peak=Math.max(2,...bins.map(b=>b.value??0));
  const max=Math.ceil(peak/2)*2;
  const x=i=>bins.length===1 ? 192 : 46+292*i/(bins.length-1);
  const y=v=>158-130*v/max;
  const label=b=>short(b.from)+(b.to===b.from?'':' – '+short(b.to));
  const lines=bins.map((b,i)=>b.value===null?'':`${x(i)},${y(b.value)}`).join('|').split(/\|{2,}/).filter(Boolean);
  return `<div class="ly-range">${short(start)} — ${short(today)} · ${today.slice(0,4)}</div>
    ${delta===null?'':`<p><b>${delta>0?'+':''}${delta}%</b> к предыдущему периоду (${days} дн.)</p>`}
    <svg viewBox="0 0 360 194" role="img" aria-label="${metric==='count'?'Тренировки':'Объём'} за период — ${num(total)}">
      <defs><linearGradient id="ly-fill" x2="0" y2="1"><stop stop-color="#83a184" stop-opacity=".55"/><stop offset="1" stop-color="#83a184" stop-opacity=".06"/></linearGradient></defs>
      ${[0,max/2,max].map(v=>`<path d="M46 ${y(v)}H338" stroke="#d7dfd1"/><text x="38" y="${y(v)+4}" text-anchor="end">${v>=1000?num(Math.round(v/100)/10)+'к':v}</text>`).join('')}
      ${lines.map(line=>{
        const coords=line.split('|').filter(Boolean);
        if(!coords.length)return '';
        return `<polygon points="${coords[0].split(',')[0]},158 ${coords.join(' ')} ${coords.at(-1).split(',')[0]},158" fill="url(#ly-fill)"/>
          <polyline points="${coords.join(' ')}" fill="none" stroke="#416446" stroke-linejoin="round" stroke-width="2.6"/>`;
      }).join('')}
      ${bins.map((b,i)=>`<g><title>${label(b)} · ${num(b.value)}</title>
        ${b.value===null?'':`<circle cx="${x(i)}" cy="${y(b.value)}" r="4" fill="#fffdf7" stroke="#416446" stroke-width="2.3"/>`}
        ${i===0||i===bins.length-1||(bins.length>3&&i===Math.floor(bins.length/2))?`<text x="${x(i)}" y="181" text-anchor="${i===bins.length-1&&i?'end':'middle'}">${short(b.from)}</text>`:''}</g>`).join('')}
    </svg>
    <small>Одна точка — ${step===1?'день':step===7?'неделя':step+' дн.'}. По загруженным записям.</small>
    <details><summary>Значения по датам</summary>${bins.map(b=>`<div class="ly-pair"><span>${label(b)}</span><b>${num(b.value)}</b></div>`).join('')}</details>`;
}


// Mirrored halves of a fitted sports shirt and running tights.
const upper=[
 'M.8 12 Q6 9 10 12 L9 18 Q4 20 .8 18Z',
 'M8 9 Q15 8 15 16 L10 15Z',
 'M11 16 L15 17 L16 24 L12 23Z',
 'M1 10 L9 11 Q11 20 4 25 L1 30Z',
 'M10 15 Q15 15 14 23 L12 24Z',
 'M13 25 L17 24 L19 34 L16 34Z',
 'M.7 20 L5 20 L4 29 L.7 31Z'
];
const lower=[
 'M1 9 Q5 11 10 8 Q11 16 6 24 L3 23Z',
 'M2 12 L10 11 L7 23 L3 24Z',
 'M1 4 L9 3 Q13 14 2 11Z',
 'M4 26 Q11 24 7 36 L4 37Z'
];
function figure(i,active){
  const torso=i<7, back=[2,3,8,9,10].includes(i);
  const suit=torso?'M0 10 L4 7 L12 9 Q16 10 16 20 L19 34 L16 35 L11 24 L9 18 L8 25 L10 33 H0':'M0 1 H8 Q13 11 8 24 Q11 29 7 40 H4 L2 24 L0 13';
  const seams=torso?(back?'M0 10 L8 17 L4 24 L0 29 M10 13 L9 18 M12 24 L16 23':'M0 19 Q7 21 10 14 M0 24 H5 M0 28 H4 M12 24 L16 23'):'M0 4 H9 M1 10 L6 24 L5 39 M3 25 H8';
  const half=`<path d="${suit}" fill="#f3f1e8"/>
    <path d="${torso?upper[i]:lower[i-7]}" fill="${active?'#ce735b':'#c3cabc'}" stroke="none"/>
    <path d="${seams}" fill="none" stroke-width=".75"/>`;
  return `<g stroke="#526553" stroke-linejoin="round" stroke-width="1.1" transform="translate(0 -20)">
    ${torso?'<circle cx="0" cy="4" r="4" fill="#dbe2d5"/>':''}
    ${half}<g transform="scale(-1 1)">${half}</g></g>`;
}

export function muscleChart(sessions){
  const stats=muscleStats(sessions);
  const max=Math.max(...stats.map(s=>s.count));
  const xy=(i,r)=>{
    const a=2*Math.PI*i/stats.length;
    return [180+r*Math.sin(a),179-r*Math.cos(a)];
  };
  const ring=r=>stats.map((_,i)=>xy(i,r).join(',')).join(' ');
  const dots=stats.map((s,i)=>xy(i,116*s.count/(max||1)));
  return `<section class="ly-muscles"><h2>Группы мышц</h2>
    <small>Число тренировок за период · по названиям упражнений</small>
    ${max?`<svg viewBox="0 0 360 354" role="img" aria-label="Частота занятий по группам мышц. Внешний контур — ${max}">
      <g stroke="#d6d3df" fill="none">
        ${[29,58,87,116].map(r=>`<polygon points="${ring(r)}"/>`).join('')}
        ${stats.map((_,i)=>`<path d="M180 179L${xy(i,116)}"/>`).join('')}
      </g>
      <polygon points="${dots.join(' ')}" fill="#9985b9" fill-opacity=".32" stroke="#766193" stroke-linejoin="round" stroke-width="2.5"/>
      ${stats.map((s,i)=>`<g><title>${s.name} · ${s.count}</title>
        ${s.count?`<circle cx="${dots[i][0]}" cy="${dots[i][1]}" r="3.6" fill="#766193" stroke="white"/>`:''}
        <g transform="translate(${xy(i,150)})">${figure(i,s.count)}
          <circle cx="15" cy="15" r="9" fill="${s.count?'#625078':'#e2e3db'}"/>
          <text x="15" y="19" text-anchor="middle" style="fill:${s.count?'white':'#596051'}">${s.count}</text>
        </g></g>`).join('')}
    </svg>`:'<p>За этот период нет упражнений, для которых удалось определить группу мышц.</p>'}
    <small>Одна отметка на группу за занятие. Растяжка и нераспознанные упражнения пропущены.</small>
    </section>
    ${max?`<section class="ly-last"><h2>Последние занятия</h2>
      <small>В выбранном периоде · нажми на группу, чтобы увидеть упражнения</small>
      <div class="ly-list">${stats.map((s,i)=>s.count?`<details><summary>
        <svg viewBox="-22 -22 44 44" aria-hidden="true">${figure(i,true)}</svg>
        <span>${s.name} · ${s.count}</span><time datetime="${s.last}">${short(s.last)}</time></summary>
        <ul>${s.names.map(name=>`<li>${escape(name)}</li>`).join('')}</ul></details>`:'').join('')}</div>
    </section>`:''}`;
}
