import '@fontsource-variable/manrope';
import '@fontsource/chewy/latin-400.css';
import '@fontsource/oranienbaum/cyrillic-400.css';
import '@fontsource/oranienbaum/latin-400.css';
import '@fontsource/marck-script/cyrillic-400.css';
import '@fontsource/marck-script/latin-400.css';
import '@fontsource/cormorant-garamond/cyrillic-400-italic.css';
import '@fontsource/cormorant-garamond/latin-400-italic.css';
import './style.css';
import './journal.css';
import './statistics.css';
import { statisticsView } from './statistics-view.js';
import { dateKey, displayDate, formatDay, monthKey, shiftDay, shiftMonth, weekStart } from './dates.js';
import { clockText, projectSections, projectsFor, stopwatchSeconds, wordsFor } from './journal-data.js';
import { habitsView, projectView, wordPage } from './journal-views.js';
import { booksView, growthExtras, healthView, mealLabels, symptoms } from './collections.js';
import { journalControls } from './journal-controls.js';
import { practiceShell, warmupQuestions, wordQuestions } from './practice.js';
import { diaryStore, newId, validateData } from './store.js';
import { lyftaKey, savedLyfta, readLyfta, mergeWorkouts, timeLabel } from './lyfta.js';
import { authStore } from './auth.js';
import { calendarClient, eventDay, formatEventTime } from './caldav.js';
import { importCalendar } from './calendar.js';
import {
  authView, button, creativeView, escape, goalView, header, ideaTags, labels, pages,
  randomIdea, searchBar, searchResults, taskRows, tasksFor, todayView, vocalView, weekdayOptions, weekView
} from './views.js';

const app = document.querySelector('#app');
const dialog = document.querySelector('#editor');
const status = document.querySelector('#status');
let state;
let selectedDay = dateKey();
let activeFilter = ideaTags[0];
let generatedIdea;
let pendingSave = Promise.resolve();
let announcement;
let submitting = false;
let practice;
let currentView;
let authenticating = false;
let ticker;
const view = {
  month: monthKey(selectedDay), timeline: false, shop: false, focusRange: 'day',
  wordTab: 'words', wordInner: 'dictionary', growthTab: 'english', projectTab: null, contentTab: 'ideas', contentRange: 'month', contentPlatform:'all',
  bookTab:'want', healthTab:'training', healthInner:'training', speechPrompt:0, speechEnd:0,
  calendar: { events: [], start: '', end: '', loading: false, failed: 0 }
};

const currentPage = () => Object.hasOwn(pages, location.hash.slice(1)) ? location.hash.slice(1) : 'today';
const blankJournal = () => ({ focus: '', reflection: '', mood: null, energy: null });

function say(message) {
  status.textContent = message;
  clearTimeout(announcement);
  announcement = setTimeout(() => { status.textContent = ''; }, 4500);
}

function showAuth(mode = 'login') {
  state = undefined;
  practice = undefined;
  Object.assign(view.calendar, { events: [], start: '', end: '', loading: false, failed: 0 });
  if (dialog.open) dialog.close();
  app.innerHTML = authView(mode);
}

function render() {
  if (!authStore.getToken()) return showAuth();
  const page = currentPage();
  const focus = document.activeElement;
  if (currentView && currentView !== page) view.projectTab = null;
  currentView = page;
  const project = key => {
    const tab=view.projectTab ?? projectSections[key].lists[0][1];
    return projectView(state,key,tab,key==='grow' ? growthExtras(state,tab,view) : '');
  };
  const growth = () => `<div class="growth-tabs">${[['english','Английский'],['grow','Саморазвитие'],['books','Книги']].map(([key,title]) =>
    button('growth-tab',title,{style:view.growthTab===key ? 'primary' : 'outline',data:`data-tab="${key}"`})).join('')}</div>
    ${view.growthTab === 'english' ? wordPage(state,'en',view) : view.growthTab==='books' ? booksView(state,view.bookTab) : project('grow')}`;
  const views = {
    stats: () => statisticsView(state,selectedDay,view),
    today: () => todayView(state, selectedDay, view),
    week: () => weekView(state, selectedDay, view.calendar),
    habits: () => habitsView(state, selectedDay, view.month),
    french: () => wordPage(state, 'fr', view),
    growth,
    goals: () => goalView(state),
    creative: () => creativeView(state, activeFilter, generatedIdea, view, selectedDay),
    health: () => healthView(state,selectedDay,view,day=>tasksFor(state,day),taskRows),
    care: () => project('care'),
    vocal: () => vocalView(state)
  };
  if (practice) {
    app.innerHTML = practiceShell(state, practice);
    return;
  }
  const shortDate = formatDay(selectedDay, {weekday:'long',day:'numeric',month:'long'});
  app.innerHTML = `<div class="journal-layout">${header(page)}<main class="shell">
    <div class="journal-top">${searchBar()}${button('pick-date',shortDate,{style:'top-date',title:'Дата дневника'})}
    ${button('quick-add','',{symbol:'plus',style:'primary icon-button top-add',title:'Быстро добавить'})}</div>
    ${views[page]()}</main></div>`;
  if (focus?.dataset.action) {
    const next = [...app.querySelectorAll('[data-action]')].find(element =>
      Object.entries(focus.dataset).every(([key, value]) => element.dataset[key] === value));
    if (next?.closest('details:not([open])')) {
      next.closest('details').querySelector('summary').focus({ preventScroll: true });
    } else {
      next?.focus({ preventScroll: true });
    }
  }
  ensureCalendarEvents();
}

// Window of date keys visible on the Today and Week pages. The margins cover
// local days spilling over UTC midnight in extreme timezones.
function calendarWindow() {
  const today = dateKey();
  const monday = weekStart(selectedDay);
  const lower = [selectedDay, today, monday].reduce((a, b) => a < b ? a : b);
  const upper = [selectedDay, today, shiftDay(monday, 6)].reduce((a, b) => a > b ? a : b);
  return [shiftDay(lower, -1), shiftDay(upper, 2)];
}

// Loads the connected CalDAV occurrences once per window; the result is kept
// in memory and the page renders again when it arrives.
function ensureCalendarEvents() {
  if (!state || !['today', 'week'].includes(currentPage())) return;
  const [from, until] = calendarWindow();
  const cache = view.calendar;
  if (cache.loading || (cache.failed && Date.now() - cache.failed < 60000)) return;
  if (cache.start && cache.start <= from && cache.end >= until) return;
  cache.loading = true;
  calendarClient.events(from, until).then(({ events }) => {
    Object.assign(cache, { events, start: from, end: until, loading: false, failed: 0 });
    render();
  }).catch(() => {
    Object.assign(cache, { loading: false, failed: Date.now() });
  });
}

function change(edit) {
  const write = pendingSave.then(async () => {
    const next = structuredClone(state);
    edit(next);
    await diaryStore.save(next);
    state = next;
    render();
  });
  pendingSave = write.catch(() => {});
  return write;
}

function apply(edit, message) {
  return change(edit).then(() => { if (message) say(message); }).catch(() => say('Не удалось сохранить данные.'));
}

function syncStep(next, id, done) {
  for (const goal of next.goals) {
    for (const step of goal.steps) {
      if (step.taskId !== id) continue;
      if (done === undefined) delete step.taskId;
      else step.done = done;
    }
  }
}

function formField(label, name, value = '', { type = 'text', required = false, hint = '', max } = {}) {
  return `<label class="field"><span>${label}</span>
    <input name="${name}" type="${type}" value="${escape(value)}" ${required ? 'required' : ''} ${max ? `maxlength="${max}"` : ''}>${hint ? `<small>${hint}</small>` : ''}</label>`;
}

function textArea(label, name, value = '', max = 1200) {
  return `<label class="field"><span>${label}</span><textarea name="${name}" rows="4" maxlength="${max}">${escape(value)}</textarea></label>`;
}

function optionsField(label, name, options, selected) {
  return `<label class="field"><span>${label}</span><select name="${name}" aria-label="${escape(label)}">${options.map(([value, name]) =>
    `<option value="${escape(value)}" ${String(value) === String(selected) ? 'selected' : ''}>${escape(name)}</option>`).join('')}</select></label>`;
}

function editor(title, fields, submit, { submitText = 'Сохранить', extra = '', bind } = {}) {
  dialog.innerHTML = `<div class="dialog-inner"><div class="card-heading"><h2 id="editor-title">${escape(title)}</h2>
    ${button('close', '', { symbol: 'close', style: 'icon-button', title: 'Закрыть' })}</div>
    <form class="editor-form">${fields}<p class="form-error" role="alert" hidden></p>
    <div class="form-actions">${extra}${submit ? `<button type="submit" class="button primary">${submitText}</button>` : ''}</div></form></div>`;
  dialog.setAttribute('aria-labelledby', 'editor-title');
  const form = dialog.querySelector('form');
  bind?.(form);
  form.onsubmit = async event => {
    event.preventDefault();
    if (!submit || submitting) return;
    const error = form.querySelector('.form-error');
    error.hidden = true;
    const submitButton = form.querySelector('[type=submit]');
    submitting = true;
    submitButton.disabled = true;
    try {
      await submit(new FormData(form));
      dialog.close();
    } catch (issue) {
      error.textContent = issue.message || 'Не удалось сохранить.';
      error.hidden = false;
    } finally {
      submitting = false;
      submitButton.disabled = false;
    }
  };
  if (!dialog.open) dialog.showModal();
  form.querySelector('input:not([type=file]), textarea, select')?.focus();
}

const formText = (values, name) => String(values.get(name) ?? '').trim();

function requiredText(values, name, message) {
  const value = formText(values, name);
  if (!value) throw new Error(message);
  return value;
}

function removeConfirm(title, message, remove) {
  editor(title, `<p class="dialog-description">${escape(message)}</p>`, remove, {
    submitText: 'Удалить', extra: button('close', 'Отмена', { style: 'outline' })
  });
}

function taskEditor({ existing, day = selectedDay, kind = 'flex', category = 'study', title = '', channel = '' }) {
  if (existing?.externalId?.startsWith('vocal|')) return vocalEditor();
  const start = existing?.time ?? '';
  const end = existing?.end ?? '';
  const type = existing?.kind ?? kind;
  editor(existing ? 'Редактировать задачу' : kind === 'fixed' ? 'Новое событие' : 'Новая задача',
    formField('Название', 'title', existing?.title ?? title, { required: true, max: 180 }) +
    `<div class="form-grid">${formField('Дата', 'date', existing?.date ?? day, { type: 'date', required: true })}
    ${optionsField('Раздел', 'category', Object.entries(labels), existing?.category ?? category)}</div>` +
    optionsField('Тип планирования', 'kind', [['flex', 'Гибкая задача'], ['fixed', 'По расписанию']], type) +
    `<div class="form-grid" data-time-fields>${formField('Начало', 'time', start, { type: 'time' })}${formField('Окончание', 'end', end, { type: 'time' })}</div>` +
    `<div data-training-fields>${formField('Длительность, мин','duration',existing?.duration,{type:'number'})}</div>` +
    `<div data-content-fields>${optionsField('Площадка','platform',[['','Творческая задача'],['YouTube','YouTube'],['Instagram','Instagram'],['Telegram','Telegram'],['TikTok','TikTok']],existing?.platform ?? channel)}</div>` +
    textArea('Заметка', 'note', existing?.note), async values => {
      const kind = formText(values, 'kind');
      const time = kind === 'fixed' ? formText(values, 'time') : '';
      const end = kind === 'fixed' ? formText(values, 'end') : '';
      if (end && (!time || end <= time)) throw new Error('Время окончания должно быть позже начала.');
      const category=formText(values,'category');
      const duration=category==='training' ? Number(values.get('duration') || 0) : 0;
      if (!Number.isSafeInteger(duration)||duration<0||duration>1440) throw new Error('Укажи длительность от 0 до 1440 минут.');
      const platform=category==='creative' ? formText(values,'platform') : '';
      const saved = {
        ...existing, id: existing?.id ?? newId(), done: existing?.done ?? false, duration, platform,
        title: requiredText(values, 'title', 'Введи название задачи.'), date: formText(values, 'date'),
        category: formText(values, 'category'), kind, time, end, note: formText(values, 'note')
      };
      await change(next => { next.tasks = existing ? next.tasks.map(task => task.id === saved.id ? saved : task) : [...next.tasks, saved]; });
      say('Задача сохранена');
    }, {
      bind(form) {
        const sync = () => {
          form.querySelector('[data-time-fields]').hidden = form.elements.kind.value !== 'fixed';
          form.querySelector('[data-training-fields]').hidden = form.elements.category.value !== 'training';
          form.querySelector('[data-content-fields]').hidden = form.elements.category.value !== 'creative';
        };
        form.elements.kind.addEventListener('change', sync);
        form.elements.category.addEventListener('change', sync);
        sync();
      },
      extra: existing ? button('delete-task', 'Удалить', { style: 'danger', data: `data-id="${escape(existing.id)}"` }) +
        (existing.kind === 'flex' && !existing.done ? button('move-task', 'На завтра', { style: 'outline', data: `data-id="${escape(existing.id)}"` }) : '') : ''
    });
}

function journalEditor(field) {
  const day = selectedDay;
  const value = state.journal[day]?.[field];
  const focus = field === 'focus';
  editor(focus ? 'Фокус дня' : 'Итог дня', focus ? formField('Главное дело', 'text', value, { max: 180 }) :
    textArea('Что получилось? Что хочется перенести?', 'text', value), values =>
    change(next => { next.journal[day] = { ...blankJournal(), ...next.journal[day], [field]: formText(values, 'text') }; }));
}

function goalEditor(existing) {
  editor(existing ? 'Редактировать цель' : 'Новая цель',
    formField('Название', 'title', existing?.title, { required: true, max: 180 }) +
    optionsField('Раздел', 'category', Object.entries(labels), existing?.category ?? 'study') +
    `<div class="form-grid">${formField('Старт', 'start', existing?.start, { type: 'date' })}${formField('Срок', 'deadline', existing?.deadline, { type: 'date' })}</div>` +
    textArea('Шаги, по одному на строку', 'steps', existing?.steps.map(step => step.title).join('\n'), 2500),
    async values => {
      const steps = formText(values, 'steps').split('\n').map(line => line.trim()).filter(Boolean);
      const old = [...(existing?.steps ?? [])];
      const start = formText(values, 'start');
      const deadline = formText(values, 'deadline');
      if (start && deadline && start > deadline) throw new Error('Дата начала должна быть раньше срока.');
      const goal = {
        id: existing?.id ?? newId(), title: requiredText(values, 'title', 'Введи название цели.'),
        category: formText(values, 'category'), start, deadline,
        steps: steps.map(title => {
          const index = old.findIndex(step => step.title === title);
          return index >= 0 ? old.splice(index, 1)[0] : { id: newId(), title, done: false };
        })
      };
      await change(next => { next.goals = existing ? next.goals.map(item => item.id === goal.id ? goal : item) : [...next.goals, goal]; });
    }, { extra: existing ? button('delete-goal', 'Удалить', { style: 'danger', data: `data-id="${escape(existing.id)}"` }) : '' });
}

function planStep(goal, step) {
  const today = dateKey();
  const start = goal.start > today ? goal.start : today;
  const dates = goal.steps.map(item => state.tasks.find(task => task.id === item.taskId)?.date).filter(Boolean).sort();
  const offset = goal.category === 'creative' ? 3 : 1;
  const following = dates.length ? shiftDay(dates.at(-1), offset) : start;
  const suggested = goal.deadline >= start && following > goal.deadline ? goal.deadline : (following < start ? start : following);
  editor('Добавить шаг в план', `<p class="dialog-description">${escape(step.title)}</p>` +
    formField('Дата', 'date', suggested, { type: 'date', required: true }), values => change(next => {
      const target = next.goals.find(item => item.id === goal.id)?.steps.find(item => item.id === step.id);
      if (!target || target.taskId) return;
      const task = { id: newId(), title: target.title, category: goal.category, date: formText(values, 'date'),
        time: '', end: '', kind: 'flex', done: target.done, note: goal.title };
      target.taskId = task.id;
      next.tasks.push(task);
    }), { submitText: 'Добавить в план' });
}

function ideaEditor(existing, initial) {
  const source = existing ?? initial;
  editor(existing ? 'Редактировать идею' : 'Новая идея',
    formField('Идея', 'title', source?.title, { required: true, max: 220 }) +
    optionsField('Формат', 'tag', ideaTags.slice(1).map(tag => [tag, tag]), source?.tag ?? activeFilter) +
    textArea('Детали и наброски', 'note', source?.note), async values => {
      const idea = { id: existing?.id ?? newId(), title: requiredText(values, 'title', 'Введи название идеи.'),
        tag: formText(values, 'tag'), note: formText(values, 'note') };
      await change(next => { next.ideas = existing ? next.ideas.map(item => item.id === idea.id ? idea : item) : [...next.ideas, idea]; });
      if (activeFilter !== ideaTags[0] && activeFilter !== idea.tag) {
        activeFilter = idea.tag;
        render();
      }
    }, { extra: existing ? button('delete-idea', 'Удалить', { style: 'danger', data: `data-id="${escape(existing.id)}"` }) : '' });
}

function vocalEditor() {
  const initial = state.vocal;
  const days = [1, 2, 3, 4, 5, 6, 0].map(index => [index, weekdayOptions[index]]);
  editor('Еженедельное занятие', optionsField('День недели', 'weekday', days, initial?.weekday) +
    `<div class="form-grid">${formField('Начало', 'time', initial?.time, { type: 'time', required: true })}
    ${formField('Окончание', 'end', initial?.end, { type: 'time' })}</div>`, async values => {
      const time = formText(values, 'time');
      const end = formText(values, 'end');
      if (end && end <= time) throw new Error('Время окончания должно быть позже начала.');
      await change(next => { next.vocal = { weekday: Number(values.get('weekday')), time, end }; });
    }, { extra: initial ? button('delete-vocal', 'Убрать повтор', { style: 'danger' }) : '' });
}

function downloadBackup() {
  const url = URL.createObjectURL(new Blob([JSON.stringify(state, null, 2)], { type: 'application/json' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = `moy-ritm-${dateKey()}.json`;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  say('Резервная копия скачана');
}

function importBackup() {
  editor('Восстановить дневник', '<p class="dialog-description">Данные из файла заменят записи в аккаунте.</p><label class="field"><span>Файл резервной копии</span><input type="file" name="file" accept=".json,application/json" required></label>', async values => {
    const restored = validateData(JSON.parse(await values.get('file').text()));
    await change(next => {
      for (const key of Object.keys(next)) delete next[key];
      for (const [key,value] of Object.entries(restored)) {
        if (key !== '__proto__') next[key]=value;
      }
    });
    say('Дневник восстановлен');
  }, { submitText: 'Заменить записи' });
}

function calendarEditor() {
  editor('Импорт расписания', '<p class="dialog-description">Загрузи файл .ics из календаря. События появятся в расписании. Повторяющиеся события добавятся на год вперёд.</p><label class="field"><span>Файл календаря</span><input name="file" type="file" accept=".ics,text/calendar" required></label>', async values => {
    let events;
    try {
      events = importCalendar(await values.get('file').text());
    } catch {
      throw new Error('Не удалось прочитать файл .ics.');
    }
    let count = 0;
    await change(next => {
      const imported = new Set(next.tasks.map(task => task.externalId));
      const newTasks = events.filter(task => !imported.has(task.externalId));
      count = newTasks.length;
      next.tasks.push(...newTasks);
    });
    say(count ? `Добавлено событий: ${count}` : 'Новых событий нет');
  }, { submitText: 'Импортировать' });
}

// Connects an external CalDAV calendar; saving probes the server first.
async function calendarSettings() {
  let account = { configured: false };
  let known = [];
  try {
    account = await calendarClient.account();
    if (account.configured) known = await calendarClient.discover({}).then(data => data.calendars ?? []).catch(() => []);
  } catch { /* let the user type from scratch */ }
  const options = [['', 'Автоматически — первый доступный'],
    ...known.map(item => [item.path, `${item.name || 'Календарь'}${item.readOnly ? ' (только чтение)' : ''}`])];
  editor('Календарь CalDAV', '<p class="dialog-description">События из внешнего календаря появятся на «Сегодня» и «Неделя». Пароль хранится на сервере.</p>' +
    formField('Адрес сервера', 'url', account.url ?? '', { required: true, hint: 'Например https://dav.example.com/' }) +
    `<div class="form-grid">${formField('Логин', 'username', account.username ?? '')}
    ${formField('Пароль', 'password', '', { type: 'password', hint: account.configured ? 'Оставь пустым, чтобы не менять' : '' })}</div>` +
    optionsField('Календарь', 'calendarPath', options, account.calendarPath ?? ''),
  async values => {
    try {
      await calendarClient.save({
        url: requiredText(values, 'url', 'Укажи адрес сервера.'),
        username: formText(values, 'username'),
        password: String(values.get('password') ?? ''),
        calendarPath: formText(values, 'calendarPath')
      });
    } catch (issue) {
      throw new Error(issue.message === 'Календарь недоступен.' ? 'Не удалось подключиться: проверь адрес, логин и пароль.' : issue.message);
    }
    Object.assign(view.calendar, { events: [], start: '', end: '', loading: false, failed: 0 });
    say('Календарь подключён');
  }, {
    submitText: 'Подключить',
    extra: account.configured ? button('calendar-disconnect', 'Отключить', { style: 'danger' }) : ''
  });
}

function openDay(day) {
  selectDay(day);
  if (currentPage() === 'today') render();
  else location.hash = 'today';
}

function matchingStep(target) {
  const goal = state.goals.find(item => item.id === target.dataset.id);
  return { goal, step: goal?.steps.find(item => item.id === target.dataset.step) };
}

function selectDay(day) {
  selectedDay = day;
  view.month = monthKey(day);
}

function saveFocus(focus) {
  const day = selectedDay;
  return apply(next=>{
    next.journal[day]={...blankJournal(),...next.journal[day],focus};
  });
}

function quickAdd() {
  const fields = [
    ['new-task','Задача','today',`data-day="${selectedDay}"`],
    ['new-task','Событие','calendar',`data-day="${selectedDay}" data-kind="fixed"`],
    ['new-idea','Идея','film',''],['habit-edit','Привычка','list',''],
    ['new-goal','Цель','target',''],['reward-edit','Награда','bag','']
  ];
  editor('Быстро добавить',`<div class="settings-grid">${fields.map(([id,title,symbol,data])=>button(id,title,{symbol,data,style:'outline'})).join('')}</div>`);
}

function speakWord(word, lang) {
  if (!globalThis.speechSynthesis) return say('Озвучка недоступна в этом браузере.');
  const utterance = new SpeechSynthesisUtterance(word);
  utterance.lang=lang==='fr' ? 'fr-FR' : 'en-US';
  speechSynthesis.cancel();
  utterance.onerror=event=>{ if (event.error!=='interrupted' && event.error!=='canceled') say('Голос для этого языка недоступен.'); };
  speechSynthesis.speak(utterance);
}

function beginPractice(kind,mode,lang,questions) {
  if (!questions.length) return say('Добавь слова в словарь или повтори уже изученные.');
  practice={kind,mode,lang,questions,stage:'active',index:0,correct:0,errors:0,started:Date.now(),feedback:'',revealed:false};
  render();
  window.scrollTo(0,0);
}

async function finishPractice() {
  if (practice.stage!=='active') return;
  practice.stage='done';
  practice.tenths=Math.max(1,Math.round((Date.now()-practice.started)/100));
  if (practice.kind==='warmup') {
    const run={day:dateKey(),tenths:practice.tenths,errors:practice.errors};
    try {
      await change(next=>{
        next.warmups=[...(next.warmups ?? []),run].slice(-366);
        next.warmupOpened=run.day;
      });
    } catch {
      say('Результат не сохранился.');
    }
  }
  render();
}

function nextQuestion(correct) {
  if (correct) practice.correct++;
  else practice.errors++;
  if (practice.kind==='warmup' && !correct) {
    practice.feedback='Попробуй ещё раз';
    render();
    return;
  }
  if (practice.index+1 >= practice.questions.length || (practice.mode==='game' && practice.errors>=3)) {
    finishPractice();
    return;
  }
  practice.index++;
  practice.revealed=false;
  render();
}

function closePractice() {
  if (practice?.kind !== 'word') {
    practice=undefined;
    return apply(next=>{next.warmupOpened=dateKey();});
  }
  practice=undefined;
  render();
}

function practiceAnswer(index) {
  if (practice?.stage!=='active' || practice.mode==='cards') return;
  const question=practice.questions[practice.index];
  const answer=question.options[index];
  if (answer !== undefined) nextQuestion(answer===question.answer);
}

const extraActions=journalControls({
  get:()=>state,day:()=>selectedDay,change,apply,editor,formField,textArea,optionsField,formText,
  requiredText,removeConfirm,say,dialog,newId,bookTab:tab=>{view.bookTab=tab;render();}
});

function updateSearch(form) {
  const query = form.elements.query.value.trim();
  const results = form.querySelector('#journal-results');
  results.hidden = query === '';
  results.innerHTML = query ? searchResults(state, query) : '';
  return results;
}

app.addEventListener('input', event => {
  const form = event.target.closest('[data-search]');
  if (form && state) updateSearch(form);
  if (event.target.matches('[data-project-search]')) {
    const query=event.target.value.trim().toLocaleLowerCase('ru-RU');
    event.target.closest('.project-panel').querySelectorAll('.project-entry').forEach(item=>{
      item.hidden=!item.textContent.toLocaleLowerCase('ru-RU').includes(query);
    });
  }
});

app.addEventListener('submit', async event => {
  if (event.target.matches('[data-auth-form]')) {
    event.preventDefault();
    if (authenticating) return;
    const form = event.target;
    const mode = form.dataset.mode;
    const values = new FormData(form);
    const error = form.querySelector('.form-error');
    const submitButton = form.querySelector('[type=submit]');
    error.hidden = true;
    authenticating = true;
    submitButton.disabled = true;
    try {
      const credentials = { login: formText(values, 'login'), password: String(values.get('password') ?? '') };
      await (mode === 'register' ? authStore.register(credentials) : authStore.login(credentials));
      await start();
    } catch (issue) {
      if (form.isConnected) {
        error.textContent = issue.message || (mode === 'register' ? 'Не удалось зарегистрироваться.' : 'Не удалось войти.');
        error.hidden = false;
      }
    } finally {
      authenticating = false;
      submitButton.disabled = false;
    }
    return;
  }
  if (event.target.matches('[data-start-focus]')) {
    event.preventDefault();
    saveFocus(event.target.elements.focus.value.trim());
  } else if (event.target.matches('[data-meal-form]')) {
    event.preventDefault();
    const day=selectedDay;
    const values=new FormData(event.target);
    return apply(next=>{
      next.journal[day]={...blankJournal(),...next.journal[day],
        meals:Object.fromEntries(Object.keys(mealLabels).map(meal=>[meal,formText(values,meal)]))};
    },'Меню сохранено');
  } else if (event.target.matches('[data-speech-form]')) {
    event.preventDefault();
    const values=new FormData(event.target);
    const note=formText(values,'answer');
    if (!note) return;
    const title=formText(values,'topic') || event.target.elements.topic.placeholder;
    return apply(next=>{
      next.projectEntries=[...projectsFor(next),{id:newId(),title,note,link:'',page:'grow',tab:'speech',done:true,count:0}];
      if (!(next.speechDays ?? []).includes(dateKey())) next.speechDays=[...(next.speechDays ?? []),dateKey()];
    },'Ответ сохранён');
  } else if (event.target.matches('[data-search]')) {
    event.preventDefault();
    updateSearch(event.target).querySelector('button')?.focus();
  }
});

app.addEventListener('keydown', event => {
  const form = event.target.closest('[data-search]');
  if (form && event.key === 'Escape') {
    form.querySelector('#journal-results').hidden = true;
    form.elements.query.focus();
  }
});

const actions = {
  'stats-period':target=>{view.statsPeriod=target.dataset.tab;selectDay(dateKey());render();},
  'stats-metric':target=>{view.statsMetric=target.dataset.tab;render();},
  'stats-move':target=>{selectDay(target.dataset.day);render();},
  'stats-month':target=>{view.statsPeriod='month';selectDay(target.dataset.day);render();},
  ...extraActions,
  'quick-add':quickAdd,
  'jump-calendar':()=>app.querySelector('.month-card')?.scrollIntoView({block:'start'}),
  'warmup-start':()=>beginPractice('warmup','practice',null,warmupQuestions(state)),
  'warmup-skip':closePractice,
  'practice-close':closePractice,
  'practice-answer':target=>practiceAnswer(Number(target.dataset.index)),
  'practice-reveal':()=>{practice.revealed=true; render();},
  'practice-card':async target=>{
    const {lang,index,questions}=practice;
    const known=target.dataset.known==='true';
    const id=questions[index].item.id;
    try {
      await change(next=>{next.words={...next.words,[lang]:wordsFor(next,lang).map(item=>item.id===id ? {...item,known} : item)};});
      nextQuestion(known);
    } catch {
      say('Не удалось сохранить отметку.');
    }
  },
  'practice-speak':()=>{
    const question=practice?.questions[practice.index];
    if (question?.item) speakWord(question.item.word,practice.lang ?? question.lang);
  },
  'word-quiz':target=>{
    const {lang,mode}=target.dataset;
    const questions=wordQuestions(state,lang,mode);
    if ((mode==='game'||mode==='truth') && wordsFor(state,lang).length < 2) return say('Для игры нужно хотя бы два слова.');
    beginPractice('word',mode,lang,questions);
  },
  'word-speak':target=>{
    const {lang,id}=target.dataset;
    const item=wordsFor(state,lang).find(word=>word.id===id);
    if (item) speakWord(item.word,lang);
  },
  'word-tab':target=>{view.wordTab=target.dataset.tab; render();},
  'word-inner':target=>{view.wordInner=target.dataset.tab; render();},
  'growth-tab':target=>{view.growthTab=target.dataset.tab;view.projectTab=null;render();},
  'project-tab':target=>{view.projectTab=target.dataset.tab;render();},
  'book-tab':target=>{view.bookTab=target.dataset.tab;render();},
  'health-tab':target=>{
    view.healthTab=target.dataset.tab;
    view.healthInner={training:'training',food:'menu',cycle:'cycle-day'}[view.healthTab];
    render();
  },
  'health-inner':target=>{view.healthInner=target.dataset.tab;render();},
  'lyfta-period':target=>{view.lyftaPeriod=target.dataset.tab;render();},
  'lyfta-metric':target=>{view.lyftaMetric=target.dataset.tab;render();},
  'lyfta-time':target=>{
    const key=lyftaKey(authStore.getToken());
    const id=Number(target.dataset.id);
    const row=savedLyfta(key).find(item=>item.workoutId===id);
    if(!row)return say('Обнови историю Lyfta.');
    const fallback=row.durationSeconds ? timeLabel(row.durationSeconds) : row.timerSeconds ? timeLabel(row.timerSeconds)+' по таймерам' : 'время не указано';
    editor('Время тренировки',`<p class="dialog-description">${escape(row.title)} · Из файла — ${fallback}.</p>`+
      formField('Вся тренировка, минут','minutes',row.manualSeconds ? row.manualSeconds/60 : '',{type:'number',hint:'Оставь пустым, чтобы использовать время из файла.'})+
      optionsField('Как учитывать за месяц','mode',[['auto','При совпадении даты и названия взять большее время'],['skip','Не добавлять — уже есть в плане'],['add','Добавить как отдельную тренировку']],row.timeMode??'auto'),
      values=>{
        const minutes=formText(values,'minutes');
        if(minutes && (!Number.isInteger(+minutes)||+minutes<1||+minutes>1440))throw new Error('Введи целое число минут от 1 до 1440.');
        const rows=savedLyfta(key);
        const item=rows.find(entry=>entry.workoutId===id);
        if(!item)throw new Error('Запись не найдена.');
        if(minutes)item.manualSeconds=Number(minutes)*60;
        else delete item.manualSeconds;
        item.timeMode=formText(values,'mode');
        localStorage.setItem(key,JSON.stringify(rows));
        render();
        say('Время обновлено');
      });
  },
  'lyfta-import':()=>editor('Тренировки из Lyfta',
    '<p class="dialog-description">Выбери JSON с тренировками Lyfta из чата. Повторные записи обновятся. История останется только в этом браузере и не войдёт в резервную копию дневника.</p><label class="field"><span>Файл из чата</span><input name="file" type="file" accept=".json,application/json" required></label>',
    async values=>{
      const rows=readLyfta(await values.get('file').text());
      const key=lyftaKey(authStore.getToken());
      localStorage.setItem(key,JSON.stringify(mergeWorkouts(savedLyfta(key),rows)));
      view.lyftaPeriod='all';
      render();
      say('Статистика Lyfta обновлена');
    }, {submitText:'Импортировать'}),
  'lyfta-clear':()=>removeConfirm('Очистить историю Lyfta?', 'Из этого браузера исчезнут только импортированные тренировки. Записи в Lyfta сохранятся.',
    ()=>{localStorage.removeItem(lyftaKey(authStore.getToken()));render();}),
  'local-day':target=>{
    selectDay(target.dataset.day);
    if (target.dataset.cycle) view.healthInner='cycle-day';
    render();
  },
  'cycle-start':()=>{
    const day=selectedDay;
    return apply(next=>{
      const note={...blankJournal(),...next.journal[day]};
      note.cycleStart=!note.cycleStart;
      next.journal[day]=note;
    });
  },
  'cycle-symptom':target=>{
    const day=selectedDay;
    const name=symptoms[Number(target.dataset.index)];
    return apply(next=>{
      const note={...blankJournal(),...next.journal[day]};
      const values=note.symptoms ?? [];
      note.symptoms=values.includes(name) ? values.filter(value=>value!==name) : [...values,name];
      next.journal[day]=note;
    });
  },
  'speech-other':()=>{view.speechPrompt++;render();},
  'speech-timer':()=>{view.speechEnd=view.speechEnd ? 0 : Date.now()+120000;render();},
  'speech-done':()=>apply(next=>{
    const day=dateKey();
    const days=next.speechDays ?? [];
    next.speechDays=days.includes(day) ? days.filter(value=>value!==day) : [...days,day];
  }),
  'speech-save-word':target=>apply(next=>{
    const {word,meaning}=target.dataset;
    const items=projectsFor(next);
    if (!items.some(item=>item.page==='grow'&&item.tab==='speech'&&item.title===word)) {
      next.projectEntries=[...items,{id:newId(),title:word,note:meaning,link:'',page:'grow',tab:'speech',done:false,count:0}];
    }
  },'Слово сохранено'),
  'math-start':()=>beginPractice('word','practice',null,warmupQuestions(state).filter(item=>!item.item)),
  'content-platform':target=>{view.contentPlatform=target.dataset.platform;render();},
  'content-tab':target=>{view.contentTab=target.dataset.tab;render();},
  'content-range':target=>{view.contentRange=target.dataset.range;render();},
  'month-offset':target=>{view.month=shiftMonth(view.month,Number(target.dataset.offset));render();},
  'day-mode':target=>{view.timeline=target.dataset.mode==='time';render();},
  'focus-range':target=>{view.focusRange=target.dataset.range;render();},
  'choose-focus':target=>{
    const task=tasksFor(state,selectedDay).find(item=>item.id===target.dataset.id);
    if (task) saveFocus(task.title);
  },
  shop:()=>{
    view.shop=!view.shop;
    render();
    if (view.shop) document.querySelector('#rewards-shop').scrollIntoView({block:'nearest'});
  },
  close: () => { if (!submitting) dialog.close(); },
  previous: () => { selectDay(shiftDay(selectedDay, ['week','creative'].includes(currentPage()) ? -7 : -1)); render(); },
  next: () => { selectDay(shiftDay(selectedDay, ['week','creative'].includes(currentPage()) ? 7 : 1)); render(); },
  'pick-date': () => editor('Перейти к дате', formField('Дата', 'date', selectedDay, { type: 'date', required: true }),
    values => { selectDay(formText(values, 'date')); render(); }, { submitText: 'Открыть' }),
  'open-day': target => openDay(target.dataset.day),
  'go-today': () => openDay(dateKey()),
  'rest-day':()=>{
    const day=selectedDay;
    return apply(next=>{
      const note={...blankJournal(),...next.journal[day]};
      note.rest=!note.rest;
      next.journal[day]=note;
    });
  },
  'search-result': target => {
    const { type, id } = target.dataset;
    if (type === 'task') {
      const task = state.tasks.find(item => item.id === id);
      if (task) {
        openDay(task.date);
        taskEditor({ existing: task });
      }
    } else if (type === 'word') {
      const language=['fr','en'].find(lang=>wordsFor(state,lang).some(item=>item.id===id));
      if (!language) return;
      view.wordTab='words';
      view.wordInner='dictionary';
      view.growthTab='english';
      location.hash=language==='fr' ? 'french' : 'growth';
      extraActions['word-edit']({dataset:{id,lang:language}});
    } else if (type === 'idea') {
      view.contentTab='ideas';
      activeFilter = ideaTags[0];
      location.hash = 'creative';
      ideaEditor(state.ideas.find(item => item.id === id));
    } else {
      location.hash = 'goals';
      goalEditor(state.goals.find(item => item.id === id));
    }
  },
  water: target => {
    const day = selectedDay;
    const amount = Number(target.dataset.amount);
    return apply(next => {
      const note = { ...blankJournal(), ...next.journal[day] };
      note.water = Math.max(0, Math.min(8, (note.water ?? 0) + amount));
      next.journal[day] = note;
    });
  },
  focus: () => journalEditor('focus'),
  reflection: () => journalEditor('reflection'),
  score: target => {
    const { field, score } = target.dataset;
    const day = selectedDay;
    return apply(next => {
      const note = { ...blankJournal(), ...next.journal[day] };
      note[field] = note[field] === Number(score) ? null : Number(score);
      next.journal[day] = note;
    });
  },
  'new-task': target => taskEditor(target.dataset),
  'edit-task': target => {
    const task = tasksFor(state, target.dataset.day).find(item => item.id === target.dataset.id);
    if (task) taskEditor({ existing: task });
  },
  'check-task': target => {
    const { day, id } = target.dataset;
    return apply(next => {
      const current = tasksFor(next, day).find(item => item.id === id);
      if (!current) return;
      if (current.virtual) {
        const { virtual, ...task } = current;
        next.tasks.push({ ...task, done: true });
      } else if (current.externalId?.startsWith('vocal|')) {
        next.tasks = next.tasks.filter(item => item.id !== id);
      } else {
        current.done = !current.done;
        syncStep(next, id, current.done);
      }
    });
  },
  'move-task': async target => {
    const { id } = target.dataset;
    const destination = shiftDay(state.tasks.find(item => item.id === id).date, 1);
    try {
      await change(next => { next.tasks.find(item => item.id === id).date = destination; });
      say(`Перенесено на ${displayDate(destination)}`);
      dialog.close();
    } catch {
      say('Не удалось перенести задачу.');
    }
  },
  'delete-task': target => removeConfirm('Удалить задачу?', 'Запись исчезнет из плана.', () => change(next => {
    next.tasks = next.tasks.filter(item => item.id !== target.dataset.id);
    syncStep(next, target.dataset.id);
  })),
  'new-goal': () => goalEditor(),
  'edit-goal': target => goalEditor(state.goals.find(item => item.id === target.dataset.id)),
  'delete-goal': target => removeConfirm('Удалить цель?', 'Задачи, уже добавленные в план, останутся в плане.',
    () => change(next => { next.goals = next.goals.filter(item => item.id !== target.dataset.id); })),
  'plan-step': target => { const { goal, step } = matchingStep(target); if (step) planStep(goal, step); },
  'check-step': target => {
    const { id, step: stepId } = target.dataset;
    return apply(next => {
      const step = next.goals.find(item => item.id === id)?.steps.find(item => item.id === stepId);
      if (!step) return;
      step.done = !step.done;
      const task = next.tasks.find(item => item.id === step.taskId);
      if (task) task.done = step.done;
    });
  },
  'new-idea': () => {
    view.contentTab='ideas';
    ideaEditor();
  },
  'edit-idea': target => ideaEditor(state.ideas.find(item => item.id === target.dataset.id)),
  'delete-idea': target => removeConfirm('Удалить идею?', 'Идея исчезнет из банка.',
    () => change(next => { next.ideas = next.ideas.filter(item => item.id !== target.dataset.id); })),
  filter: target => { activeFilter = ideaTags[Number(target.dataset.index)]; generatedIdea = undefined; render(); },
  generate: () => { generatedIdea = randomIdea(activeFilter, generatedIdea); render(); },
  'save-generated': () => ideaEditor(null, generatedIdea),
  'vocal-slot': vocalEditor,
  'delete-vocal': () => removeConfirm('Убрать еженедельный повтор?', 'Отмеченные занятия сохранятся в дневнике.',
    () => change(next => { next.vocal = null; })),
  'import-calendar': calendarEditor,
  'calendar-settings': calendarSettings,
  'calendar-disconnect': () => removeConfirm('Отключить календарь?', 'События исчезнут с экранов дневника. В самом календаре ничего не изменится.',
    async () => {
      try {
        await calendarClient.remove();
      } catch (issue) {
        say(issue.message);
        return;
      }
      Object.assign(view.calendar, { events: [], start: '', end: '', loading: false, failed: 0 });
      dialog.close();
      render();
      say('Календарь отключён');
    }),
  'calendar-event': target => {
    const event = view.calendar.events?.find(item =>
      item.uid === target.dataset.uid && item.start === target.dataset.start);
    if (!event) return;
    const day = eventDay(event);
    const lines = [
      `${displayDate(day)} · ${formatEventTime(event)}`,
      event.location ? `Место: ${event.location}` : '',
      event.description || ''
    ].filter(Boolean);
    editor('Событие календаря', `<div class="calendar-details">
      <h3>${escape(event.summary)}</h3>
      ${lines.map(line => `<p>${escape(line)}</p>`).join('')}
      ${event.recurrenceRule ? `<p><small>Повторяется: ${escape(event.recurrenceRule)}</small></p>` : ''}
      <p><small>Событие из внешнего календаря — правки вносятся в самом календаре.</small></p>
    </div>`, null, { extra: button('close', 'Закрыть', { style: 'outline' }) });
  },
  settings: () => editor('Данные дневника', '<p class="dialog-description">Дневник хранит записи в аккаунте. Резервную копию можно скачать и восстановить здесь.</p><div class="settings-grid">' +
    button('backup', 'Скачать копию', { symbol: 'note', style: 'outline' }) +
    button('restore', 'Восстановить копию', { symbol: 'inbox', style: 'outline' }) +
    button('import-calendar', 'Импорт календаря', { symbol: 'calendar', style: 'outline' }) +
    button('calendar-settings', 'Календарь CalDAV', { symbol: 'calendar', style: 'outline' }) +
    button('open-warmup', 'Разминка', {symbol:'idea',style:'outline'}) +
    button('logout', 'Выйти', {style:'danger'}) + '</div>'),
  'open-warmup':()=>{dialog.close();practice={stage:'intro'};render();window.scrollTo(0,0);},
  logout: () => { authStore.logout(); showAuth(); },
  backup: downloadBackup,
  restore: importBackup
};

app.addEventListener('change', event=>{
  if (event.target.matches('[data-meal-recipe]')) {
    const {mealRecipe}=event.target.dataset;
    if (event.target.value) event.target.closest('form').elements[mealRecipe].value=event.target.value;
  }
  if (event.target.matches('[data-book-goal]') && event.target.reportValidity()) {
    const goal=Number(event.target.value);
    if (Number.isSafeInteger(goal) && goal>=1 && goal<=500) apply(next=>{next.bookGoal=goal;});
  }
  if (event.target.matches('[data-focus-category]')) {
    const category=event.target.value;
    apply(next=>{next.focusCategory=category;});
  }
});

window.addEventListener('keydown', event=>{
  if (practice?.stage!=='active' || event.repeat || event.altKey || event.ctrlKey || event.metaKey) return;
  if (['1','2','3','4'].includes(event.key)) practiceAnswer(Number(event.key)-1);
  if (practice.mode==='truth' && ['ArrowLeft','ArrowRight'].includes(event.key)) {
    event.preventDefault();
    practiceAnswer(event.key==='ArrowLeft' ? 0 : 1);
  }
  if (event.key==='Escape') closePractice();
});

function tick() {
  const timer=app.querySelector('[data-stopwatch]');
  if (timer) timer.textContent=clockText(stopwatchSeconds(state.focusClock));
  const speech=app.querySelector('[data-speech-clock]');
  if (speech && view.speechEnd) {
    const seconds=Math.max(0,Math.ceil((view.speechEnd-Date.now())/1000));
    speech.textContent=clockText(seconds);
    if (!seconds) {
      view.speechEnd=0;
      speech.hidden=true;
      app.querySelector('[data-action="speech-timer"]').textContent='Таймер 2 мин';
      say('Две минуты закончились');
    }
  }
  if (practice?.stage==='active' && practice.mode==='truth') {
    const remaining=Math.max(0,60-Math.floor((Date.now()-practice.started)/1000));
    const time=app.querySelector('[data-practice-time]');
    if (time) time.textContent=`${remaining} с`;
    if (!remaining) finishPractice();
  }
}

document.addEventListener('click', event => {
  const search = app.querySelector('[data-search]');
  if (search && !search.contains(event.target)) search.querySelector('#journal-results').hidden = true;
  const target = event.target.closest('[data-action]');
  if (target?.dataset.action === 'auth-mode' && !authenticating) {
    showAuth(target.dataset.mode);
    return;
  }
  if (!target || !state || submitting) return;
  actions[target.dataset.action]?.(target);
});

window.addEventListener('hashchange', () => {
  if (!state) return;
  render();
  window.scrollTo(0, 0);
});

async function start() {
  if (!authStore.getToken()) {
    showAuth();
    return;
  }
  try {
    state = await diaryStore.load();
    if (!location.hash && state.warmupOpened !== dateKey()) practice={stage:'intro'};
    render();
    ticker ??= setInterval(tick, 250);
  } catch {
    if (!authStore.getToken()) return;
    app.innerHTML = '<main class="shell"><section class="card empty-card"><h1>Дневник не загрузился</h1><p>Не удалось получить данные с сервера. Попробуй обновить страницу.</p></section></main>';
  }
}

authStore.onUnauthorized = () => showAuth();
start();
