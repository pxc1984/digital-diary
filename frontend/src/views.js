import { asDate, dateKey, displayDate, formatDay, monthDays, monthKey, shiftDay, weekStart } from './dates.js';
import { eventsForDay, formatEventTime } from './caldav.js';
import { dogTrail, icon } from './visuals.js';
import { button, dayData, escape, itemData, labels } from './ui.js';
import { focusCards, habitCard, monthCard, rewardShop, sectionHero, weekStrip, wordOfDay } from './journal-views.js';
import { effectiveRewards, wallet, wordsFor } from './journal-data.js';
export { button, escape, labels } from './ui.js';
export { authView } from './auth-view.js';

export const pages = {
  stats: ['Статистика','stats'],
  today: ['Главная', 'today'], week: ['Неделя и задачи', 'calendar'], goals: ['Цели', 'target'],
  habits: ['Привычки', 'list'], french: ['Французский', 'words'], growth: ['Развитие', 'idea'],
  creative: ['Блог и контент', 'film'], health: ['Здоровье', 'heart'],
  care: ['Бренды и уход', 'bag'], vocal: ['Вокал', 'mic']
};
export const ideaTags = ['Любой формат', 'Короткие видео', 'Влоги', 'Монтаж', 'Эксперименты'];
export const weekdayOptions = ['Воскресенье', 'Понедельник', 'Вторник', 'Среда', 'Четверг', 'Пятница', 'Суббота'];

export function tasksFor(state, day) {
  const tasks = state.tasks.filter(task => task.date === day);
  if (state.vocal && asDate(day).getDay() === state.vocal.weekday && !tasks.some(task => task.externalId === `vocal|${day}`)) {
    tasks.push({
      id: `vocal|${day}`, externalId: `vocal|${day}`, category: 'voice', title: 'Занятие по вокалу',
      kind: 'fixed', date: day, time: state.vocal.time, end: state.vocal.end, done: false, note: '', virtual: true
    });
  }
  return tasks.sort((a, b) => a.kind.localeCompare(b.kind) || (a.time || '99').localeCompare(b.time || '99'));
}

export function header(page) {
  function links(keys) {
    return keys.map(key => {
      const [title, symbol] = pages[key];
      return `<a href="#${key}" ${key === page ? 'aria-current="page"' : ''}>
        ${icon(symbol, 17)}<span>${title}</span></a>`;
    }).join('');
  }

  return `<header class="journal-rail"><div class="rail-inner">
    <a class="brand" href="#today" aria-label="yulia"><strong>yulia</strong><span class="brand-dot" aria-hidden="true"></span></a>
    <nav aria-label="Разделы">
      <div class="nav-group"><p>Общее</p>${links(['today', 'week', 'habits','stats'])}</div>
      <div class="nav-group"><p>Проекты</p>${links(['french', 'growth', 'creative', 'health', 'care', 'goals', 'vocal'])}</div>
    </nav>
    ${button('settings', 'Настройки и данные', { symbol: 'gear', style: 'rail-settings', title: 'Настройки и данные' })}
    <p class="storage-note"><span></span>Записи сохранены в аккаунте</p>
  </div></header>`;
}

export function searchBar() {
  return `<form class="journal-search" role="search" data-search>
    <button class="search-icon" type="submit" aria-label="Поиск">${icon('search', 17)}</button>
    <input type="search" name="query" aria-label="Найти в дневнике" autocomplete="off"
      placeholder="Поиск: задачи, идеи, тренировки, проекты" aria-controls="journal-results">
    <div class="search-results card" id="journal-results" aria-live="polite" hidden></div>
  </form>`;
}

export function searchResults(state, query) {
  const sources = [
    ...state.tasks.map(item => ({ ...item, type: 'task', detail: `${labels[item.category]} · ${displayDate(item.date)}` })),
    ...['fr', 'en'].flatMap(lang => wordsFor(state,lang).map(item => ({
      ...item, title: item.word, type: 'word', note: item.meaning, detail: lang === 'fr' ? 'Французский' : 'Английский'
    }))),
    ...state.ideas.map(item => ({ ...item, type: 'idea', detail: `Видео · ${item.tag}` })),
    ...state.goals.map(item => ({
      ...item, type: 'goal', detail: `Цель · ${labels[item.category]}`, note: item.steps.map(step => step.title).join(' ')
    }))
  ];
  const words = query.toLocaleLowerCase('ru-RU').split(/\s+/);
  const hits = sources.filter(item => {
    const content = `${item.title} ${item.detail} ${item.note}`.toLocaleLowerCase('ru-RU');
    return words.every(word => content.includes(word));
  }).slice(0, 8);
  return hits.map(item => `<button type="button" class="search-result" data-action="search-result"
    data-type="${item.type}" ${itemData(item.id)}><strong>${escape(item.title)}</strong><small>${escape(item.detail)}</small></button>`
  ).join('') || '<p class="empty-inline">По этому запросу ничего не найдено.</p>';
}

function dateControl(day, unit = 'day') {
  const weekly = unit === 'week';
  const date = weekly ? `${displayDate(weekStart(day))} – ${displayDate(shiftDay(weekStart(day), 6))}`
    : formatDay(day, { day: 'numeric', month: 'long', weekday: 'long' });
  return `<div class="date-control">
    ${button('previous', '', { symbol: 'left', style: 'icon-button', title: weekly ? 'Предыдущая неделя' : 'Предыдущий день' })}
    <button type="button" class="date-title" data-action="pick-date" aria-label="Выбрать дату, ${escape(date)}">${icon('calendar', 16)}${escape(date[0].toLocaleUpperCase('ru-RU') + date.slice(1))}</button>
    ${button('next', '', { symbol: 'right', style: 'icon-button', title: weekly ? 'Следующая неделя' : 'Следующий день' })}
  </div>`;
}

function category(key) {
  return `<span class="tag ${key}">${labels[key]}</span>`;
}

// Rows of the connected CalDAV calendar for one day.
export function calendarRows(events, day) {
  const dayEvents = eventsForDay(events ?? [], day);
  if (!dayEvents.length) return '';
  return `<div class="calendar-events">${dayEvents.map(event =>
    `<button type="button" class="calendar-event" data-action="calendar-event"
      data-uid="${escape(event.uid)}" data-start="${escape(event.start)}"
      title="${escape(event.summary)}${event.location ? ` · ${event.location}` : ''}">
      <time>${escape(formatEventTime(event))}</time>
      <span class="calendar-event-title">${escape(event.summary)}</span>
      ${event.location ? `<small>${escape(event.location)}</small>` : ''}
      ${event.recurrenceRule ? '<span class="calendar-repeat" title="Повторяется" aria-hidden="true">↻</span>' : ''}
    </button>`).join('')}</div>`;
}

export function taskRows(tasks) {
  return tasks.map(task => `<div class="task-row ${task.done ? 'is-done' : ''}">
    <button type="button" class="task-check" data-action="check-task" ${itemData(task.id)} ${dayData(task.date)} role="checkbox" aria-checked="${task.done}" aria-label="${escape(task.title)}">${task.done ? icon('check', 14) : ''}</button>
    <div class="task-copy"><span class="task-title">${escape(task.title)}</span>${task.platform ? `<span class="task-time">${escape(task.platform)}</span>` : task.duration ? `<span class="task-time">${task.duration} мин</span>` : ''}${task.time ? `<span class="task-time">${icon('clock', 13)} ${task.time}${task.end ? `–${task.end}` : ''}</span>` : ''}</div>
    ${category(task.category)}
    ${button('edit-task', '', { symbol: 'more', style: 'icon-button small', data: `${itemData(task.id)} ${dayData(task.date)}`, title: `Редактировать: ${task.title}` })}
  </div>`).join('');
}

function taskGroup(tasks, day, fixed) {
  const rows = tasks.filter(task => (task.kind === 'fixed') === fixed);
  const title = fixed ? 'По расписанию' : 'Гибкие задачи';
  return `<section class="task-group"><div class="group-title"><h3>${icon(fixed ? 'clock' : 'today', 17)} ${title}</h3><span>${rows.length}</span></div>
    ${rows.length ? taskRows(rows) : `<p class="empty-inline">${fixed ? 'На этот день свободное расписание.' : 'Гибких задач пока нет.'}</p>`}
    ${button('new-task', fixed ? 'Добавить событие' : 'Добавить задачу', { symbol: 'plus', style: 'text-button', data: `${dayData(day)} data-kind="${fixed ? 'fixed' : 'flex'}"` })}
  </section>`;
}

export function todayView(state, day, view) {
  const tasks = tasksFor(state, day);
  const finished = tasks.filter(task => task.done).length;
  const percent = tasks.length ? Math.round(100 * finished / tasks.length) : 0;
  const { available } = wallet(state);
  const featured = effectiveRewards(state).find(item => !item.redeemed);
  const dayCounts = key => tasksFor(state, key);
  const ready = Boolean(noteReady(state.journal[day]));
  const projectTypes=['creative','training','voice'];
  const projectTasks=tasks.filter(task=>projectTypes.includes(task.category));
  const otherTasks=tasks.filter(task=>!projectTypes.includes(task.category));
  const note = state.journal[day] ?? {};
  const water = note.water ?? 0;
  const hour = new Date().getHours();
  const greeting = hour < 6 ? 'Доброй ночи' : hour < 12 ? 'Доброе утро' : hour < 18 ? 'Добрый день' : 'Добрый вечер';
  const isToday = day === dateKey();
  const weekday = formatDay(day, { weekday: 'long' });
  const taskCount = new Intl.PluralRules('ru').select(tasks.length);

  return `<div class="today-grid">
    <div class="today-main"><div class="day-intro">
    <div class="day-eyebrow">
      <button type="button" class="journal-day" data-action="pick-date" aria-label="Выбрать дату">
        <span>(${asDate(day).getDate().toString().padStart(2, '0')})</span> Мой дневник
      </button>
      <span>${weekday}</span>
    </div>
    <p class="script-greeting" lang="fr">bonjour, ma belle</p>
    <h1>${isToday ? greeting : displayDate(day)}</h1>
    <p class="day-summary">${isToday ? 'Сегодня ' : ''}${weekday}, ${displayDate(day)}. В плане ${tasks.length} ${{one:'задача',few:'задачи',many:'задач',other:'задачи'}[taskCount]}.
      ${note.focus ? `Главное дело — ${escape(note.focus)}.` : 'Какое дело сегодня самое важное?'}</p>
    <div class="day-pills">
      ${button('reflection', note.reflection ? 'Итог дня · записано' : 'Итог дня', {style:'journal-pill evening', symbol:'moon', title:'Открыть итог дня'})}
      ${button('previous', 'Прошлый день', {style:'journal-pill', symbol:'calendar'})}
      ${button('jump-calendar','Календарь',{style:'journal-pill mobile-calendar',symbol:'calendar'})}
      ${!isToday ? button('go-today', 'Сегодня', {style:'journal-pill'}) + button('next', 'Следующий день', {style:'journal-pill'}) : ''}
    </div>
    <div class="water-pill" role="group" aria-label="Стаканы воды">
      ${icon('drop', 13)} <span>${water}/8</span>
      ${water ? button('water', '−', {style:'water-button', data:'data-amount="-1"', title:'Убрать стакан'}) : ''}
      ${water < 8 ? button('water', '+', {style:'water-button', data:'data-amount="1"', title:'Добавить стакан'}) : ''}
    </div>
  </div>
  <section class="card journey-card" aria-label="Путь к лакомству">
    <div class="journey-heading">
      <p>${finished === 0 ? 'Пушистая помощница отдыхает… отметь первую задачу' :
        finished === tasks.length ? 'Все дела сделаны. Лакомство заслужено!' : 'Пушистая помощница идёт за лакомством'}</p>
      <strong role="progressbar" aria-label="Выполненные задачи" aria-valuenow="${finished}"
        aria-valuemax="${tasks.length || 1}">${finished}/${tasks.length} · ${percent}%</strong>
    </div>
    ${dogTrail(percent)}
    <div class="journey-footer">
      <span class="points-pill"><span aria-hidden="true">✦</span> <strong>${available}</strong> баллов <span class="daily-points">· сегодня +${tasksFor(state, dateKey()).filter(task => task.done).length}</span></span>
      ${featured ? button('shop', `${featured.title} · ${featured.saved}/${featured.price}`, {style:'reward-pill'}) : ''}
      ${button('shop', 'Магазин наград →', {style:'reward-link'})}
    </div>
  </section>
  ${view.shop ? rewardShop(state) : ''}
  <details class="card start-card" ${ready ? '' : 'open'}>
    <summary class="start-heading"><h2>Старт дня</h2><span>${ready ? 'Изменить отметки' : 'Ответь, и карточка свернётся'}</span></summary>
    <div class="start-scores">
      ${scoreRow('energy', 'Энергия', 'без сил → полна сил', note.energy)}
      ${scoreRow('mood', 'Настроение', 'грустно → отлично', note.mood)}
    </div>
    <form class="start-focus" data-start-focus>
      <label for="start-focus">Главное на сегодня</label>
      <div><input id="start-focus" name="focus" value="${escape(note.focus ?? '')}" maxlength="180" placeholder="Одно главное дело на сегодня">
        <button type="submit" class="button outline">Сохранить</button></div>
    </form>
    ${tasks.length ? `<div class="focus-suggestions"><span>Или из задач:</span>${tasks.filter(task => !task.done).slice(0, 3).map(task => button('choose-focus', task.title, {style:'outline',data:itemData(task.id)})).join('')}</div>` : ''}
  </details>
  <div class="day-cards">
    <div class="day-tools">${focusCards(state, day, view.focusRange)}${wordOfDay(state,day)}${habitCard(state, day)}</div>
    <section class="card plan-card">
      <div class="card-heading"><div><h2>План на день</h2><p>${finished} из ${tasks.length} задач выполнено</p></div>
      ${button('new-task', 'Новая задача', { symbol: 'plus', style: 'primary', data: dayData(day) })}</div>
      <div class="focus-row"><div><h3>Фокус дня</h3><p>${note.focus ? escape(note.focus) : 'Одно главное дело'}</p></div>
        ${button('focus', note.focus ? 'Изменить фокус' : 'Выбрать фокус', {symbol:'edit', style:'outline'})}</div>
      <div class="plan-tabs">
        ${[['previous','Вчера',shiftDay(dateKey(),-1)],['go-today','Сегодня',dateKey()],['next','Завтра',shiftDay(dateKey(),1)]].map(([,label,key]) => button('open-day',label,{style:key === day ? 'primary' : 'outline',data:dayData(key)})).join('')}
        ${button('pick-date', displayDate(day), {symbol:'calendar', style:'outline', title:'Дата плана'})}
        ${button('rest-day',note.rest ? 'Отдых ✓' : 'Отдых',{style:note.rest ? 'primary' : 'outline',symbol:'moon',data:`aria-pressed="${Boolean(note.rest)}"`})}
      </div>
      ${!view.timeline && projectTasks.length ? `<div class="project-task-groups"><h3 class="caps">Из разделов</h3>${projectTypes.map(key=>{
        const rows=projectTasks.filter(task=>task.category===key);
        return rows.length ? `<details open><summary>${labels[key]} <span>${rows.filter(task=>task.done).length}/${rows.length}</span></summary>${taskRows(rows)}</details>` : '';
      }).join('')}</div>` : ''}
      <h3 class="caps plan-list-title">Мои задачи</h3>
      <div class="plan-tabs view-tabs">
        ${button('day-mode', 'Список', {symbol:'list', style:view.timeline ? 'outline' : 'primary',data:'data-mode="list"'})}
        ${button('day-mode', 'По времени', {symbol:'clock', style:view.timeline ? 'primary' : 'outline',data:'data-mode="time"'})}
      </div>
      ${view.timeline ? timelineView(tasks, day) : taskGroup(otherTasks, day, true) + taskGroup(otherTasks, day, false)}
      ${view.calendar?.events ? `<h3 class="caps plan-list-title">Из календаря</h3>${calendarRows(view.calendar.events, day)}` : ''}
    </section>
    <section class="card reflection-card"><div class="card-heading"><div><h2>Итог дня</h2><p>Что получилось сегодня?</p></div></div>
      ${note.reflection ? `<p class="note-preview">${escape(note.reflection)}</p>` : ''}
      ${button('reflection', note.reflection ? 'Изменить запись' : 'Добавить запись', { symbol: note.reflection ? 'edit' : 'plus', style: 'outline' })}</section>
  </div>
  ${weekStrip(day, dayCounts)}
  <nav class="section-tiles" aria-label="Быстрые ссылки">${Object.entries(pages).filter(([page]) => page !== 'today').map(([page,[title,symbol]]) =>
    `<a class="card section-tile" href="#${page}"><span>${icon(symbol,22)}</span>${title}</a>`).join('')}</nav>
  <div class="home-backup">${icon('note',17)} Все данные дневника одним файлом ${button('backup','Скачать копию данных',{style:'outline'})}</div>
  </div>
  ${monthCard(view.month, day, dayCounts, key=>state.journal[key]?.rest)}
  </div>`;
}

function noteReady(note) {
  return note?.energy && note?.mood && note?.focus.trim();
}

function timelineView(tasks, day) {
  const timed = tasks.filter(task => task.time);
  return `<div class="day-timeline">${timed.length ? timed.map((task, index) => {
    const end = timed[index - 1]?.end;
    const free = end && end < task.time;
    return `${free ? `<p class="timeline-gap">${end}–${task.time} · свободно</p>` : ''}
      <div class="timeline-slot"><time>${task.time}</time><div>${taskRows([task])}</div></div>`;
  }).join('') : '<p class="empty-inline">На этот день свободное расписание.</p>'}
    ${button('new-task', 'Добавить событие', {symbol:'plus',style:'text-button',data:`${dayData(day)} data-kind="fixed"`})}
    <h3>Без времени</h3>${taskRows(tasks.filter(task => !task.time))}
  </div>`;
}

function scoreRow(field, name, scale, selected) {
  return `<div class="score-row"><h3>${name}</h3><div class="scores" role="group" aria-label="${name}">
    ${Array.from({ length: 5 }, (_, i) => button('score', i + 1, {
      data: `data-field="${field}" data-score="${i + 1}" aria-pressed="${selected === i + 1}"`, title: `${name}: ${i + 1} из 5`
    })).join('')}</div><p>${scale}</p></div>`;
}

function pageHeading(title, description, actions = '') {
  return `<div class="page-heading"><div><h1>${title}</h1><p>${description}</p></div><div class="heading-actions">${actions}</div></div>`;
}

export function weekView(state, day, calendar) {
  const monday = weekStart(day);
  const days = Array.from({ length: 7 }, (_, index) => shiftDay(monday, index));
  const weekly=state.tasks.filter(item=>item.date>=monday&&item.date<=days.at(-1));
  return `${sectionHero('Неделя и задачи','ma semaine','Пары, встречи и гибкие дела на семь дней.','calendar',[
    [weekly.length,'в плане недели'],[weekly.filter(item=>item.done).length,'выполнено']
  ],'sage')}
    <div class="week-controls">${dateControl(day,'week')}${button('calendar-settings','Календарь CalDAV',{symbol:'calendar',style:'outline',title:'Подключить внешний календарь'})}${button('import-calendar','Импорт .ics',{symbol:'calendar',style:'outline'})}</div>
    <div class="week-grid">${days.map(key => {
      const tasks = tasksFor(state, key);
      const events = calendar?.events ? calendarRows(calendar.events, key) : '';
      return `<section class="card week-day ${key === dateKey() ? 'current' : ''}">
        <div class="card-heading"><button class="day-link" type="button" data-action="open-day" ${dayData(key)}><strong>${formatDay(key, { weekday: 'long' })}</strong><span>${displayDate(key)}</span></button>
        ${button('new-task', '', { symbol: 'plus', style: 'icon-button', title: `Добавить задачу на ${displayDate(key)}`, data: dayData(key) })}</div>
        ${tasks.length ? taskRows(tasks) : '<p class="empty-inline">Свободный день</p>'}
        ${events ? `<div class="week-calendar">${events}</div>` : ''}
      </section>`;
    }).join('')}</div>`;
}

export function goalView(state) {
  return `${pageHeading('Цели', 'Большие планы состоят из маленьких шагов.',
    button('new-goal', 'Новая цель', { symbol: 'plus', style: 'primary' }))}
    <div class="goal-grid">${state.goals.map(goal => {
      const done = goal.steps.filter(step => step.done).length;
      return `<section class="card goal-card"><div class="card-heading">
        <div>${category(goal.category)}<h2>${escape(goal.title)}</h2>
        ${goal.deadline ? `<p>${goal.start ? `${displayDate(goal.start)} – ` : 'До '}${displayDate(goal.deadline)} ${asDate(goal.deadline).getFullYear()}</p>` : ''}</div>
        ${button('edit-goal', '', { symbol: 'more', style: 'icon-button', data: itemData(goal.id), title: 'Редактировать цель' })}
      </div>
      <div class="goal-progress"><span>${done} из ${goal.steps.length} шагов</span><progress value="${done}" max="${goal.steps.length || 1}" aria-label="Выполненные шаги"></progress></div>
      <div class="steps">${goal.steps.map(step => {
        const task = state.tasks.find(item => item.id === step.taskId);
        const data = `${itemData(goal.id)} data-step="${escape(step.id)}"`;
        return `<div class="goal-step ${step.done ? 'is-done' : ''}">
          <button type="button" class="task-check" data-action="check-step" ${data} role="checkbox" aria-label="${escape(step.title)}" aria-checked="${step.done}">${step.done ? icon('check', 14) : ''}</button>
          <div class="task-copy"><span class="task-title">${escape(step.title)}</span>${task ? `<button class="day-link step-date" type="button" data-action="open-day" ${dayData(task.date)}>${displayDate(task.date)}</button>` : ''}</div>
          ${!step.done && !task ? button('plan-step', '', { symbol: 'calendar', title: 'Добавить шаг в план дня', style: 'icon-button small', data }) : ''}
        </div>`;
      }).join('')}</div></section>`;
    }).join('') || '<section class="card empty-card">Добавь свою первую цель.</section>'}</div>`;
}

const prompts = {
  'Короткие видео': [
    'Покажи знакомое действие за 15 секунд и добавь неожиданный финальный кадр.',
    'Сними мини-историю без слов: три кадра, один цвет и одна эмоция.',
    'Сделай ролик из пяти деталей одного места. Последний кадр раскрывает, где ты.'
  ],
  'Влоги': [
    'Сними маленькую паузу в своём дне. Свяжи три короткие сцены закадровым голосом.',
    'Возьми одно занятие и покажи его в формате «перед», «во время» и «после».',
    'Собери портрет дня из бытовых звуков и добавь одну фразу в конце.'
  ],
  'Монтаж': [
    'Смонтируй одну сцену в двух темпах и сравни, как меняется её настроение.',
    'Соедини два разных места переходом по движению или похожей форме.',
    'Подбери три разных звуковых дорожки для одной сцены.'
  ],
  'Эксперименты': [
    'Придумай историю от лица обычного предмета. Сними всё с его точки зрения.',
    'Сними сцену, где меняется только освещение, и передай этим поворот сюжета.',
    'Сделай раскадровку для видео, в котором никто ни разу не появляется в кадре.'
  ]
};

export function randomIdea(filter, previous) {
  const options = filter === ideaTags[0]
    ? Object.entries(prompts).flatMap(([tag, titles]) => titles.map(title => ({ title, tag })))
    : prompts[filter].map(title => ({ title, tag: filter }));
  const candidates = options.filter(idea => idea.title !== previous?.title);
  return candidates[Math.floor(Math.random() * candidates.length)];
}

const platforms = ['YouTube','Instagram','Telegram','TikTok'];

function contentCalendar(tasks, day, view) {
  const monday=weekStart(day);
  const weekly=view.contentRange==='week';
  const days=weekly ? Array.from({length:7},(_,i)=>shiftDay(monday,i)) : monthDays(view.month);
  const label=weekly ? `${displayDate(monday)} – ${displayDate(days.at(-1))}` : formatDay(view.month,{month:'long',year:'numeric'}).replace(/\s*г\.$/,'');
  const controls=weekly ? dateControl(day,'week') : `<div class="date-control">
    ${button('month-offset','',{symbol:'left',style:'icon-button small',data:'data-offset="-1"',title:'Предыдущий месяц'})}<strong>${label}</strong>
    ${button('month-offset','',{symbol:'right',style:'icon-button small',data:'data-offset="1"',title:'Следующий месяц'})}</div>`;
  return `<section class="card content-calendar"><div class="card-heading"><div class="plan-tabs">
    ${[['week','Неделя'],['month','Месяц']].map(([key,title])=>button('content-range',title,{
      style:view.contentRange===key ? 'primary' : 'outline',data:`data-range="${key}"`
    })).join('')}</div>${controls}</div>
    <div class="content-grid">${['ПН','ВТ','СР','ЧТ','ПТ','СБ','ВС'].map(title=>`<small>${title}</small>`).join('')}
    ${days.map(key=>`<div class="content-cell ${!weekly&&monthKey(key)!==view.month ? 'outside' : ''} ${key===dateKey() ? 'current' : ''}">
      <div><time>${asDate(key).getDate()}</time>${button('new-task','',{symbol:'plus',style:'icon-button small',title:`Публикация на ${displayDate(key)}`,
        data:`${dayData(key)} data-category="creative" data-channel="${view.contentPlatform==='all' ? 'YouTube' : view.contentPlatform}"`})}</div>
      ${tasks.filter(task=>task.date===key).map(task=>`<button type="button" class="content-tag ${task.done ? 'is-done' : ''}" data-action="edit-task" ${dayData(key)} ${itemData(task.id)} title="${escape(task.title)}">${task.done ? '✓ ' : ''}${escape(task.platform ? task.platform.slice(0,2).toUpperCase()+' · ' : '')}${escape(task.title)}</button>`).join('')}
    </div>`).join('')}</div></section>`;
}

export function creativeView(state, filter, generated, view, day) {
  const ideas = state.ideas.filter(idea => filter === ideaTags[0] || filter === idea.tag);
  const all=state.tasks.filter(task=>task.category==='creative' && (view.contentPlatform==='all' || task.platform===view.contentPlatform));
  const monday=weekStart(day);
  const inWeek=all.filter(task=>task.date>=monday&&task.date<=shiftDay(monday,6));
  const done=inWeek.filter(task=>task.done).length;
  return `${sectionHero(view.contentPlatform==='all' ? 'Блог и контент' : view.contentPlatform,'mon blog',
    'Идеи, съёмки и публикации в одном плане.','film',[[inWeek.length,'в плане недели'],[done,'вышло на неделе'],[state.ideas.length,'идей в банке']])}
    <div class="editorial-tabs">${[['all','Все площадки'],...platforms.map(name=>[name,name])].map(([key,title])=>button('content-platform',title,{
      style:view.contentPlatform===key ? 'primary' : 'outline',data:`data-platform="${key}"`
    })).join('')}</div>
    <div class="content-tabs">${[['plan','План'],['ideas','Идеи'],['stats','Статистика']].map(([key,title])=>button('content-tab',title,{
      style:view.contentTab===key ? 'primary' : 'outline',data:`data-tab="${key}"`
    })).join('')}</div>
    ${view.contentTab==='plan' ? contentCalendar(all,day,view) : view.contentTab==='stats' ? `<section class="card content-stat"><h2 class="caps">Публикации по площадкам</h2>
      ${platforms.map(name=>{const tasks=all.filter(task=>task.platform===name);return `<p><span>${name}</span><strong>${tasks.filter(task=>task.done).length} / ${tasks.length}</strong></p>`;}).join('')}</section>`
      : `<section class="card content-ideas"><div class="card-heading"><h2>Банк идей</h2>${button('new-idea', 'Новая идея', { symbol:'plus', style:'primary' })}</div>
    <div class="filter-row" role="group" aria-label="Формат видео">${ideaTags.map((tag,index)=>button('filter',tag,{
      style:'outline',data:`data-index="${index}" aria-pressed="${tag===filter}"`
    })).join('')}</div>
    <div class="prompt-card"><div><span class="hero-label">${icon('sparkle',18)} Генератор идей</span>
      <h2>${generated ? escape(generated.title) : 'С чего начать следующий ролик?'}</h2></div>
      <div class="heading-actions">${button('generate',generated ? 'Ещё идея' : 'Подкинуть идею',{symbol:'shuffle',style:'primary'})}
      ${generated ? button('save-generated','В банк идей',{symbol:'plus',style:'outline'}) : ''}</div>
    </div>
    <div class="project-grid">${ideas.map(idea=>`<article class="project-entry"><div class="card-heading">
      <div><span class="tag creative">${escape(idea.tag)}</span><h3>${escape(idea.title)}</h3></div>
      ${button('edit-idea','',{symbol:'more',style:'icon-button',title:'Редактировать идею',data:itemData(idea.id)})}
      </div>${idea.note ? `<p class="note-preview">${escape(idea.note)}</p>` : ''}</article>`).join('') || '<p class="empty-inline">Здесь появятся сохранённые идеи.</p>'}</div>
    </section>`}`;
}

export function vocalView(state) {
  const tasks = state.tasks.filter(task => task.category === 'voice' && !task.externalId?.startsWith('vocal|'))
    .sort((a, b) => a.date.localeCompare(b.date));
  return `${pageHeading('Вокал', 'Еженедельное занятие и время для самостоятельной практики.',
    button('new-task', 'Добавить практику', { symbol: 'plus', style: 'primary', data: 'data-category="voice"' }))}
    <div class="dashboard">
    <section class="card plan-card"><div class="card-heading"><div><h2>Моя практика</h2></div></div>
      ${tasks.length ? tasks.map(task => `<div class="practice"><button class="day-link step-date" type="button" data-action="open-day" ${dayData(task.date)}>${displayDate(task.date)}</button>${taskRows([task])}</div>`).join('') : '<p class="empty-inline">Запланируй распевку, разбор песни или запись.</p>'}
    </section>
    <section class="card state-card"><div class="card-heading"><div><h2>Занятие</h2>
      <p>${state.vocal ? `${weekdayOptions[state.vocal.weekday]}, ${state.vocal.time}${state.vocal.end ? `–${state.vocal.end}` : ''}` : 'Выбери день и время занятия.'}</p></div><span class="tile-icon lilac">${icon('mic', 23)}</span></div>
      ${button('vocal-slot', state.vocal ? 'Изменить расписание' : 'Настроить занятие', { symbol: 'calendar', style: 'outline' })}
    </section></div>`;
}
