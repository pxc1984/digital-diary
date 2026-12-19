import { asDate, dateKey, displayDate, formatDay, monthKey, shiftDay, weekStart } from './dates.js';
import { button, dayData, escape, itemData } from './ui.js';
import { projectPanel, sectionHero, weekStrip } from './journal-views.js';
import { booksFor, projectSections, projectsFor } from './journal-data.js';
import { icon } from './visuals.js';
import { lyftaStats, savedLyfta, lyftaKey, monthTime, workoutTime, timeLabel } from './lyfta.js';
import { authStore } from './auth.js';

import { trendChart, muscleChart } from './lyfta-charts.js';

function lyftaTime(row){
  const {seconds,partial}=workoutTime(row);
  return `${seconds?timeLabel(seconds):'Время не указано'}${partial?' по таймерам':''}${row.timeMode==='skip'?' · исключено из итога':''}`;
}

function lyftaPanel(rows,period = 'all', metric = 'count') {
  if(!rows) return '<section class="card">Не удалось открыть историю Lyfta в этом браузере. Проверь доступ к хранилищу сайта и обнови страницу.</section>';
  const { sessions, volume, unique, top } = lyftaStats(rows, period);
  const number = n => n == null ? '—' : n.toLocaleString('ru-RU',{maximumFractionDigits:2});
  return `<section class="card training-panel lyfta">
    <div class="card-heading"><h2>Статистика Lyfta</h2>
      ${button('lyfta-import','Импортировать JSON',{symbol:'plus'})}</div>
    ${!rows.length ? '<p>Загрузи файл с тренировками Lyfta из чата. Здесь появятся сводка, частые упражнения и история занятий.</p>' : `
      <div class="plan-tabs">${tabs('lyfta-period',[['7','7 дней'],['month','Этот месяц'],['30','30 дней'],['84','12 недель'],['all','Вся история']],period)}</div>
      ${!sessions.length ? '<p>За этот период нет загруженных тренировок.</p>' : `
        <div class="lyfta-totals">${[[sessions.length,'Тренировок'],[volume,'Объём по Lyfta'],[unique,'Разных упражнений']].map(([value,label])=>
          `<div><strong>${number(value)}</strong>${label}</div>`).join('')}</div>
        <div class="ly-figures">
          <section class="ly-trend"><h2>Ритм занятий</h2>
            <div class="plan-tabs">${tabs('lyfta-metric',[['count','Тренировки'],['volume','Объём']],metric)}</div>
            ${trendChart(rows,period,metric)}
          </section>
          ${muscleChart(sessions)}
        </div>
        ${top.length ? `<h3 class="caps">В скольких тренировках встречалось упражнение</h3>
          ${top.map(([name,count])=>`<div class="lyfta-row"><span>${escape(name)}</span><progress max="${sessions.length}" value="${count}" aria-label="${escape(name)}"></progress><b>${count}</b></div>`).join('')}` : ''}
        <h3 class="caps">История занятий</h3>
        ${sessions.map(row=>`<details><summary>${formatDay(row.performedAt.slice(0,10),{day:'numeric',month:'short',year:'numeric'})} · ${escape(row.title || 'Тренировка')} · ${lyftaTime(row)}</summary>
          ${button('lyfta-time','Указать время',{style:'outline',data:itemData(row.workoutId)})}
          <p>Объём по Lyfta — ${number(row.totalVolume)}</p>
          <ul>${row.exercises.map(name=>`<li>${escape(name)}</li>`).join('')}</ul></details>`).join('')}`}
      <div class="plan-tabs"><small>В браузере сохранено тренировок из Lyfta — ${rows.length}</small>
        ${button('lyfta-clear','Очистить историю Lyfta',{style:'outline'})}</div>`}
  </section>`;
}

export const bookTabs = [['reading','Читаю сейчас'],['want','Хочу прочитать'],['done','Прочитано'],['stopped','Бросила']];
export const mealLabels = { breakfast:'Завтрак', lunch:'Обед', dinner:'Ужин', snack:'Перекусы' };
export const symptoms = ['Всё хорошо','Усталость','Головная боль','Боль в животе','Вздутие','Боль в пояснице','Плохо спала','Перепады настроения'];

function tabs(action, items, selected) {
  return items.map(([id,label]) => button(action,label,{style:id===selected ? 'primary' : 'outline',data:`data-tab="${id}" aria-pressed="${id===selected}"`})).join('');
}

function shiftControls(day) {
  return `<div class="plan-tabs">${button('local-day','',{symbol:'left',style:'outline icon-button small',data:dayData(shiftDay(day,-1)),title:'Предыдущий день'})}
    ${button('local-day','Сегодня',{style:'outline',data:dayData(dateKey())})}
    ${button('local-day','',{symbol:'right',style:'outline icon-button small',data:dayData(shiftDay(day,1)),title:'Следующий день'})}</div>`;
}

export function booksView(state, tab) {
  const books=booksFor(state);
  const year=asDate(dateKey()).getFullYear();
  const goal=state.bookGoal ?? 12;
  const read=books.filter(book=>book.status==='done' && book.finished?.startsWith(String(year)));
  const pages=read.reduce((sum,book)=>sum+(book.pages ?? 0),0);
  const items=books.filter(book=>book.status===tab);

  return `${sectionHero('Книги','mes livres','Моя библиотека: читаю, хочу прочитать и сохраняю цитаты.','note',[
    [books.filter(item=>item.status==='reading').length,'читаю'],[`${read.length}/${goal}`,`книг в ${year}`],
    [books.filter(item=>item.status==='want').length,'в списке «хочу»'],[pages,`страниц в ${year}`]
  ],'sage')}
  <section class="card book-goal"><div class="card-heading"><label>Цель на ${year}: <input min="1" max="500" type="number" value="${goal}" data-book-goal> книг</label>
    ${button('book-edit','Добавить книгу',{symbol:'plus',style:'primary'})}</div>
    <progress value="${read.length}" max="${goal}" aria-label="Годовая цель по книгам"></progress></section>
  <div class="editorial-tabs">${tabs('book-tab',bookTabs,tab)}</div>
  <section class="card library-grid">${items.map((book,index)=> `<article class="book-card">
    <button class="book-cover cover-${index%5}" type="button" data-action="book-edit" ${itemData(book.id)} aria-label="Открыть книгу «${escape(book.title)}»">
      ${book.image ? `<img alt="" src="${escape(book.image)}">` : `<span><small>${escape(book.author)}</small><strong>${escape(book.title)}</strong></span>`}
    </button><h2>${escape(book.title)}</h2><p>${escape(book.author)}</p>
    ${book.note ? `<p class="note-preview">${escape(book.note)}</p>` : ''}
    ${button('book-edit','Цитата и заметка',{symbol:'edit',style:'text-button',data:itemData(book.id)})}</article>`).join('') || '<p class="empty-inline">Здесь пока нет книг.</p>'}</section>`;
}

const prompts = [
  'Что важнее для нового навыка: любопытство или регулярность?',
  'Как объяснить любимое занятие человеку, который о нём не слышал?',
  'Какое небольшое решение может заметно улучшить день?',
  'Что делает хорошую историю запоминающейся?'
];
const words = [
  ['прерогатива','исключительное право','Решение о маршруте — прерогатива организатора.'],
  ['лаконичный','краткий и выразительный','Лаконичный ответ уместился в две фразы.'],
  ['нюанс','тонкое различие или оттенок','Последний нюанс изменил смысл всей сцены.']
];
export function growthExtras(state, tab, view) {
  if (tab==='practice'||tab==='math') return `<section class="card lesson-cards"><article class="lesson-green"><h3>Счёт в уме</h3><p>Короткий раунд примеров на сложение и умножение.</p>
    ${button('math-start','Начать',{symbol:'play',style:'outline'})}</article></section>`;
  if (tab!=='speech') return '';
  const [word,meaning,example]=words[asDate(dateKey()).getDate()%words.length];
  const prompt=prompts[view.speechPrompt%prompts.length];
  const today=(state.speechDays ?? []).includes(dateKey());
  return `<section class="card speech-panel"><div class="speech-grid"><article class="speech-exercise"><p class="caps">Упражнение дня · 2 мин</p>
    <h2>Опиши предмет красиво</h2><p>Выбери обычный предмет рядом и опиши его цвет, фактуру и звук так, чтобы собеседник мог его представить.</p>
    <div class="plan-tabs">${button('speech-timer',view.speechEnd ? 'Остановить' : 'Таймер 2 мин',{symbol:'clock',style:'outline'})}
    ${view.speechEnd ? '<time data-speech-clock>02:00</time>' : ''}
    ${button('speech-done',today ? 'Сделано ✓' : 'Сделала',{style:'primary'})}</div></article>
    <article class="speech-word"><p class="caps">Слово дня</p><h2>${word}</h2><p>${meaning}</p><p><em>${example}</em></p>
    ${button('speech-save-word','В мои слова',{symbol:'plus',style:'outline',data:`data-word="${word}" data-meaning="${meaning}"`})}</article></div>
    <form class="speech-form" data-speech-form>
      <div class="card-heading"><div><h2 class="caps">Практика речи</h2><p>${prompt}</p></div>${button('speech-other','Другая тема',{style:'outline'})}</div>
      <label class="field"><span>Своя тема</span><input name="topic" maxlength="160" placeholder="${prompt}"></label>
      <label class="field"><span>Мой ответ</span><textarea rows="4" name="answer" required maxlength="6000"></textarea></label>
      <button type="submit" class="button primary">Сохранить ответ</button>
    </form></section>`;
}

export function healthView(state, day, view, forDay, taskRows) {
  const water=state.journal[day]?.water ?? 0;
  const tab=view.healthTab;
  const top=`<div class="growth-tabs">${tabs('health-tab',[['training','Тренировки'],['food','Питание'],['cycle','Цикл']],tab)}</div>`;
  if (tab==='food') {
    const selections=state.journal[day]?.meals ?? {};
    const recipes=projectsFor(state).filter(item=>item.page==='health' && item.tab==='recipes');
    return `${top}${sectionHero('Питание','bon appétit','Меню, любимые рецепты и список продуктов.','drop',[[Object.values(selections).filter(Boolean).length,'записей за день'],[`${water}/8`,'стаканов воды'],[recipes.length,'рецептов']],'lemon')}
    <div class="editorial-tabs">${tabs('health-inner',[['menu','Меню и дневник'],['shopping','Список покупок'],['recipes','Рецепты']],view.healthInner)}</div>
    ${view.healthInner==='menu' ? `<section class="card meal-panel"><div class="card-heading"><h2>${displayDate(day)}</h2>${shiftControls(day)}</div>
      ${weekStrip(day,key=>Object.values(state.journal[key]?.meals ?? {}).filter(Boolean).map(title=>({title,category:'home',done:false})),true)}
      <form class="meal-grid" data-meal-form>
        ${Object.entries(mealLabels).map(([id,title])=>`<div class="meal-cell">
          <label class="field"><span>${title}</span><input name="${id}" value="${escape(selections[id] ?? '')}" maxlength="260" placeholder="Что запланировано"></label>
          ${recipes.length ? `<select aria-label="Рецепт на ${title.toLowerCase()}" data-meal-recipe="${id}"><option value="">Выбрать рецепт…</option>${recipes.map(item=>`<option value="${escape(item.title)}">${escape(item.title)}</option>`).join('')}</select>` : ''}</div>`).join('')}
        <button type="submit" class="button primary">Сохранить меню</button>
      </form>
      <div class="meal-water"><h3 class="caps">Вода</h3>${button('water','−',{style:'outline',data:'data-amount="-1"',title:'Убрать стакан'})}<strong>${water}/8</strong>
        ${button('water','+',{style:'primary',data:'data-amount="1"',title:'Добавить стакан'})}</div>
      </section>` : projectPanel(state,'health',view.healthInner)}`;
  }
  if (tab==='cycle') {
    const relevant=Object.entries(state.journal).filter(([,entry])=>entry.cycleStart || entry.symptoms?.length).sort(([a],[b])=>b.localeCompare(a));
    const starts=relevant.filter(([key,entry])=>entry.cycleStart&&key<=day);
    const diff=(a,b)=>Math.round((Date.parse(a)-Date.parse(b))/86400000);
    const elapsed=starts[0] ? diff(day,starts[0][0])+1 : '—';
    const note=state.journal[day] ?? {};
    return `${top}${sectionHero('Цикл','ma lune','Отмечай даты и самочувствие в личном журнале.','moon',[[elapsed,'день от последней отметки'],[starts.length,'записанных начал']])}
      <div class="editorial-tabs">${tabs('health-inner',[['cycle-day','Сегодня'],['history','История'],['patterns','Закономерности']],view.healthInner)}</div>
      ${view.healthInner==='cycle-day' ? `<section class="card cycle-panel"><div class="card-heading"><h2>${displayDate(day)}</h2>${shiftControls(day)}</div>
        <div class="cycle-mark">${button('cycle-start',note.cycleStart ? 'Начало отмечено ✓' : 'Отметить начало',{style:'primary',symbol:'drop'})}</div>
        <h3 class="caps">Самочувствие</h3><div class="plan-tabs">${symptoms.map((name,index)=>button('cycle-symptom',name,{
          style:note.symptoms?.includes(name) ? 'primary' : 'outline',data:`data-index="${index}" aria-pressed="${Boolean(note.symptoms?.includes(name))}"`
        })).join('')}</div></section>`
        : view.healthInner==='history' ? `<section class="card cycle-panel"><h2 class="caps">История</h2>${relevant.map(([day,item])=>`<div class="cycle-history">
          ${button('local-day',displayDate(day),{style:'outline',data:`${dayData(day)} data-cycle="true"`})}<span>${item.cycleStart ? 'Начало цикла' : ''} ${escape((item.symptoms ?? []).join(' · '))}</span></div>`).join('') || '<p class="empty-inline">Здесь появятся твои отметки.</p>'}</section>`
        : `<section class="card cycle-panel"><h2 class="caps">Интервалы между отмеченными датами</h2><div class="cycle-history">${starts.slice(0,-1).map(([key],index)=>`<p>${displayDate(starts[index+1][0])} — ${displayDate(key)} · ${diff(key,starts[index+1][0])} дн.</p>`).join('') || '<p class="empty-inline">Для сравнения нужны две даты начала.</p>'}</div></section>`}`;
  }
  const monday=weekStart(day);
  const days=Array.from({length:7},(_,i)=>shiftDay(monday,i));
  const training=state.tasks.filter(item=>item.category==='training');
  const weekly=training.filter(item=>item.date>=monday&&item.date<=days.at(-1));
  const monthly=training.filter(item=>monthKey(item.date)===monthKey(day)&&item.done);
  let workouts;
  try { workouts=savedLyfta(lyftaKey(authStore.getToken())); }
  catch { workouts=null; }
  const time=monthTime(training,workouts??[],day);
  return `${top}${sectionHero('Тренировки','mon corps','Тренировки, прогулки и отдых на неделе.','heart',[
      [`${weekly.filter(item=>item.done).length}/${weekly.length}`,'на этой неделе'],[monthly.length,'по плану за месяц'],[timeLabel(time.total),'времени за месяц']
    ],'sage')}
    ${workouts?.some(row=>monthKey(row.performedAt)===monthKey(day))?`<p class="month-total">
      ${formatDay(day,{month:'long',year:'numeric'})} · План — ${timeLabel(time.plan)} · Lyfta — +${timeLabel(time.added)}.
      ${time.partial?'Учтены таймеры подходов, полное время может быть больше.':''}
      ${time.missing?`Без времени — ${time.missing}.`:''}
      ${time.matched?'Для совпадений по дате и названию взято большее время.':''}
      ${time.partial||time.missing?'Уточнить время можно в истории Lyfta.':''}</p>`:''}
    <div class="editorial-tabs">${tabs('health-inner',[...projectSections.health.lists.slice(0,3).map(([name,id])=>[id,name]),['lyfta','Lyfta']],view.healthInner)}</div>
    ${view.healthInner==='lyfta' ? lyftaPanel(workouts,view.lyftaPeriod,view.lyftaMetric) :
      view.healthInner==='training' ? `<section class="card training-panel">
      <div class="card-heading"><h2>${displayDate(monday)} – ${displayDate(days.at(-1))}</h2><div class="plan-tabs">
      ${button('local-day','',{symbol:'left',style:'outline icon-button small',data:dayData(shiftDay(day,-7)),title:'Неделя тренировок назад'})}
      ${button('local-day','Эта неделя',{style:'outline',data:dayData(dateKey())})}
      ${button('local-day','',{symbol:'right',style:'outline icon-button small',data:dayData(shiftDay(day,7)),title:'Неделя тренировок вперёд'})}</div></div>
      <div class="training-grid">${days.map(key=>`<div class="training-day ${key===dateKey() ? 'current' : ''}"><h3><small>${formatDay(key,{weekday:'short'})}</small> ${asDate(key).getDate()}</h3>
        ${taskRows(forDay(key).filter(item=>item.category==='training'))}
        ${button('new-task','Тренировка',{symbol:'plus',style:'outline',data:`${dayData(key)} data-category="training"`})}</div>`).join('')}</div>
      <h3 class="caps">Быстро добавить на сегодня</h3><div class="plan-tabs">${['Прогулка','Растяжка','Йога','Силовая тренировка','Пилатес','Лёгкая пробежка',
        ...projectsFor(state).filter(item=>item.page==='health'&&item.tab==='templates').map(item=>item.title)].map(title=>button('new-task',title,{
          symbol:'plus',style:'outline',data:`${dayData(dateKey())} data-category="training" data-title="${escape(title)}"` })).join('')}</div>
      </section>` : projectPanel(state,'health',view.healthInner)}`;
}
