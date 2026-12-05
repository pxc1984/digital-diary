import { asDate, dateKey } from './dates.js';
import { galleryAssets, projectSections, safeLink } from './journal-data.js';
import { authStore } from './auth.js';

export const legacyStorageKey = 'moy-ritm:v1';
export const migrationStorageKey = 'moy-ritm:server-migration:v1';
const storageKey = legacyStorageKey;
export const newId = () => globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`;
const categories = ['study', 'work', 'creative', 'voice', 'training', 'home', 'other'];
const string = value => typeof value === 'string';
const text = value => string(value) && value.trim().length > 0;
const date = value => string(value) && /^\d{4}-\d{2}-\d{2}$/.test(value) && dateKey(asDate(value)) === value;
const time = value => string(value) && /^(?:[01]\d|2[0-3]):[0-5]\d$/.test(value);
const optionalTime = value => value === '' || time(value);
const record = value => value && typeof value === 'object' && !Array.isArray(value);
const score = value => Number.isInteger(value) && value >= 1 && value <= 5;

function emptyState() {
  return { version: 1, tasks: [], ideas: [], goals: [], journal: {}, vocal: null };
}

function starterState(today) {
  const year = asDate(today).getFullYear();
  const nextYear = year + 1;
  const task = (title, category, values = {}) => ({
    id: newId(), title, category, date: today, time: '', end: '', kind: 'flex', done: false, note: '', ...values
  });
  const goal = (title, category, deadline, steps, start = '') => ({
    id: newId(), title, category, deadline, start,
    steps: steps.map(title => ({ id: newId(), title, done: false }))
  });

  return {
    ...emptyState(),
    tasks: [
      task('Домашнее задание', 'study'),
      task('Подготовиться к контрольной', 'study'),
      task('Выделить время на вечерний креатив', 'creative')
    ],
    goals: [
      goal('Закончить большой видеопроект', 'creative', `${year}-12-31`, [
        'Собрать материалы и уточнить идею', 'Собрать черновой монтаж', 'Доработать звук и цвет', 'Посмотреть финальную версию и экспортировать'
      ]),
      goal('Сдать зачёты до конца года', 'study', `${year}-12-31`, [
        'Составить список зачётов и требований', 'Выделить время на подготовку', 'Отметить сданные зачёты'
      ]),
      goal('Подготовиться к сессии', 'study', `${nextYear}-01-11`, [
        'Собрать темы по предметам', 'Разбить темы на короткие блоки', 'Повторить сложные вопросы'
      ], `${nextYear}-01-01`)
    ]
  };
}

export function validateData(value) {
  const task = item => record(item) && text(item.id) && text(item.title) && categories.includes(item.category)
    && date(item.date) && optionalTime(item.time) && optionalTime(item.end)
    && ['flex', 'fixed'].includes(item.kind) && typeof item.done === 'boolean' && string(item.note)
    && (item.externalId === undefined || text(item.externalId))
    && (item.kind === 'fixed' || (!item.time && !item.end))
    && (!item.end || (item.time && item.end > item.time))
    && (item.duration === undefined || (Number.isInteger(item.duration) && item.duration >= 0 && item.duration <= 1440))
    && (item.platform === undefined || ['', 'YouTube', 'Instagram', 'Telegram', 'TikTok'].includes(item.platform));
  const idea = item => record(item) && text(item.id) && text(item.title) && text(item.tag) && string(item.note);
  const step = item => record(item) && text(item.id) && text(item.title) && typeof item.done === 'boolean'
    && (item.taskId === undefined || text(item.taskId));
  const uniqueList = (items, validate) => Array.isArray(items) && items.every(validate)
    && new Set(items.map(item => item.id)).size === items.length;
  const goal = item => record(item) && text(item.id) && text(item.title) && categories.includes(item.category)
    && (item.deadline === '' || date(item.deadline)) && (item.start === '' || date(item.start))
    && (!item.start || !item.deadline || item.start <= item.deadline) && uniqueList(item.steps, step);
  const journal = item => record(item) && [item.energy, item.mood].every(value => value === null || score(value))
    && string(item.focus) && string(item.reflection)
    && (item.water === undefined || (Number.isInteger(item.water) && item.water >= 0 && item.water <= 8))
    && (item.meals === undefined || (record(item.meals) && Object.entries(item.meals).every(([key, meal]) => ['breakfast','lunch','dinner','snack'].includes(key) && string(meal))))
    && (item.rest === undefined || typeof item.rest === 'boolean')
    && (item.cycleStart === undefined || typeof item.cycleStart === 'boolean')
    && (item.symptoms === undefined || (Array.isArray(item.symptoms) && item.symptoms.every(text)));
  const vocal = item => record(item) && Number.isInteger(item.weekday) && item.weekday >= 0 && item.weekday <= 6
    && time(item.time) && optionalTime(item.end) && (!item.end || item.end > item.time);

  const reward = item => record(item) && text(item.title) && Number.isSafeInteger(item.price) && item.price > 0;

  const nat = value => Number.isSafeInteger(value) && value >= 0;
  const opt = (value, check) => value === undefined || check(value);
  const image = value => value === '' || (string(value) && value.length <= 550000 && /^data:image\/(?:jpeg|png|webp|avif);base64,[A-Za-z0-9+/=]+$/.test(value));
  const habit = item => record(item) && text(item.id) && text(item.title) && record(item.marks)
    && Object.entries(item.marks).every(([day, mark]) => date(day) && ['done','missed','rest'].includes(mark));
  const rewardEntry = item => reward(item) && text(item.id) && nat(item.saved) && item.saved <= item.price
    && typeof item.redeemed === 'boolean' && ['item','treat'].includes(item.kind) && image(item.image) && opt(item.asset,key=>galleryAssets.includes(key));
  const focus = item => record(item) && date(item.day) && categories.includes(item.category) && nat(item.seconds);
  const session = item => focus(item) && text(item.id) && string(item.title);
  const word = item => record(item) && text(item.id) && text(item.word) && text(item.meaning) && string(item.topic) && typeof item.known === 'boolean';
  const writing = item => record(item) && text(item.id) && ['fr','en'].includes(item.lang) && text(item.title) && text(item.note);
  // Archived projects from the former knitting page are still valid in existing backups.
  const projectTabs = page => page === 'knitting' ? ['projects','plans','materials','calculator']
    : Object.hasOwn(projectSections,page) ? projectSections[page].lists.map(([,key])=>key) : [];
  const project = item => record(item) && text(item.id) && text(item.title) && string(item.note) && string(item.link)
    && (!item.link || safeLink(item.link)) && typeof item.done === 'boolean' && nat(item.count)
    && projectTabs(item.page).includes(item.tab)
    && opt(item.image,image) && opt(item.tags,string) && opt(item.asset,key=>galleryAssets.includes(key));
  const book = item => record(item) && text(item.id) && text(item.title) && string(item.author) && string(item.note) && image(item.image)
    && nat(item.pages) && ['reading','want','done','abandoned','recommend'].includes(item.status)
    && (item.finished === '' || date(item.finished));
  const newFields = value => opt(value.habits, list=>uniqueList(list,habit)) && opt(value.rewards,list=>uniqueList(list,rewardEntry))
    && opt(value.focusClock,item=>focus(item) && nat(item.started)) && opt(value.focusSessions,list=>uniqueList(list,session))
    && opt(value.focusCategory,category=>categories.includes(category))
    && opt(value.words,words=>record(words) && Object.entries(words).every(([lang,list])=>['fr','en'].includes(lang) && uniqueList(list,word)))
    && opt(value.writing,list=>uniqueList(list,writing)) && opt(value.projectEntries,list=>uniqueList(list,project))
    && opt(value.books,list=>uniqueList(list,book)) && opt(value.bookGoal,value=>nat(value)&&value>=1&&value<=500)
    && opt(value.speechDays,list=>Array.isArray(list)&&list.every(date))
    && opt(value.warmupOpened,date)
    && opt(value.warmups,list=>Array.isArray(list) && list.every(run=>record(run) && date(run.day) && nat(run.errors) && nat(run.tenths) && run.tenths > 0));

  if (!record(value) || value.version !== 1 || !uniqueList(value.tasks, task)
      || !uniqueList(value.ideas, idea) || !uniqueList(value.goals, goal)
      || !record(value.journal) || !Object.entries(value.journal).every(([key, item]) => date(key) && journal(item))
      || (value.vocal !== null && !vocal(value.vocal))
      || (value.reward !== undefined && !reward(value.reward)) || !newFields(value)) {
    throw new Error('В файле нет корректных данных дневника.');
  }
  return value;
}

export function createHttpDiaryAdapter({
  auth = authStore,
  storage = globalThis.localStorage,
  request = (...args) => globalThis.fetch(...args),
  today = dateKey
} = {}) {
  function checkAuthorized(response) {
    if (response.status === 401) {
      auth.expire();
      throw new Error('Сессия истекла. Войди снова.');
    }
    return response;
  }

  return {
    async load() {
      if (!auth.getToken()) {
        auth.expire();
        throw new Error('Требуется вход.');
      }
      const response = checkAuthorized(await request('/api/v1/state', {
        method: 'GET',
        headers: { Authorization: `Bearer ${auth.getToken()}` }
      }));
      if (response.status === 404) {
        const saved = storage.getItem(legacyStorageKey);
        let legacy;
        if (saved !== null) {
          try {
            legacy = validateData(JSON.parse(saved));
          } catch {
            legacy = undefined;
          }
        }
        if (legacy && !storage.getItem(migrationStorageKey)) {
          await this.save(legacy);
          storage.removeItem(legacyStorageKey);
          storage.setItem(migrationStorageKey, 'done');
          return legacy;
        }
        const initial = starterState(today());
        await this.save(initial);
        storage.setItem(migrationStorageKey, 'done');
        return initial;
      }
      if (!response.ok) throw new Error('Не удалось загрузить данные.');
      const state = validateData(await response.json());
      storage.setItem(migrationStorageKey, 'done');
      return state;
    },
    async save(state) {
      if (!auth.getToken()) {
        auth.expire();
        throw new Error('Требуется вход.');
      }
      const response = checkAuthorized(await request('/api/v1/state', {
        method: 'PUT',
        headers: {
          Authorization: `Bearer ${auth.getToken()}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(state)
      }));
      if (!response.ok) throw new Error('Не удалось сохранить данные.');
    }
  };
}

export const localDiaryAdapter = {
  async load() {
    const saved = localStorage.getItem(storageKey);
    if (saved !== null) return validateData(JSON.parse(saved));

    const state = starterState(dateKey());
    await this.save(state);
    return state;
  },

  async save(state) {
    localStorage.setItem(storageKey, JSON.stringify(state));
  }
};

export const httpDiaryAdapter = createHttpDiaryAdapter();
export const diaryStore = httpDiaryAdapter;
