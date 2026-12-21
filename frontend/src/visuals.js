import dogPhoto from './journal-dog.webp';

export { dogPhoto };

const paths = {
  stats: '<path d="M3 20h18M6 16v-5m6 5V4m6 12V8" stroke-width="2.5"/>',
  list: '<path d="M10 6h10M10 12h10M10 18h10M3 6l1 1 3-3M3 12l1 1 3-3M3 18l1 1 3-3"/>',
  words: '<path d="M4 4h16v12H9l-5 4zm4 5h8m-8 3h6"/>',
  idea: '<path d="M9 18h6m-5 3h4m-5-6c0-2-3-3-3-7a6 6 0 0 1 12 0c0 4-3 5-3 7"/>',
  heart: '<path d="M20 5c-3-3-7-1-8 2-1-3-5-5-8-2-5 5 5 12 8 15 3-3 13-10 8-15Z"/>',
  bag: '<path d="M5 8h14l2 13H3zm4 1V6a3 3 0 0 1 6 0v3"/>',
  play: '<path d="m8 5 11 7-11 7z"/>',
  pause: '<path d="M9 5v14m6-14v14"/>',
  stop: '<rect x="6" y="6" width="12" height="12" rx="2"/>',
  sound: '<path d="M3 9h4l5-4v14l-5-4H3zm13 1a3 3 0 0 1 0 4m2-7a7 7 0 0 1 0 10"/>',
  search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4 4"/>',
  moon: '<path d="M20 15.5A8.8 8.8 0 0 1 8.5 4 9 9 0 1 0 20 15.5Z"/>',
  drop: '<path d="M12 3c3 5 6 8 6 12a6 6 0 0 1-12 0c0-4 3-7 6-12Z"/>',
  calendar: '<rect x="3" y="5" width="18" height="16" rx="3"/><path d="M16 3v4M8 3v4M3 10h18m-13 5h2m4 0h2"/>',
  today: '<rect x="3" y="3" width="18" height="18" rx="5"/><path d="M8 12l3 3 5-6"/>',
  target: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1"/>',
  film: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 5v14m10-14v14M3 10h4m-4 4h4m10-4h4m-4 4h4"/>',
  mic: '<rect x="9" y="3" width="6" height="12" rx="3"/><path d="M5 11v1a7 7 0 0 0 14 0v-1m-7 8v3m-3 0h6"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M10 3h4l.7 2.5 2 .9 2.4-1.1 2.1 3.5-1.8 1.8v2.8l1.8 1.8-2.1 3.5-2.4-1.1-2 .9L14 21h-4l-.7-2.5-2-.9-2.4 1.1-2.1-3.5 1.8-1.8v-2.8L2.8 8.8l2.1-3.5 2.4 1.1 2-.9z"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  left: '<path d="m15 6-6 6 6 6"/>',
  right: '<path d="m9 6 6 6-6 6"/>',
  arrow: '<path d="M4 12h15m-6-6 6 6-6 6"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  sparkle: '<path d="M12 2c1 6 4 9 10 10-6 1-9 4-10 10-1-6-4-9-10-10 6-1 9-4 10-10Z"/>',
  edit: '<path d="m14 6 4 4m-13 5-1 5 5-1L20 8l-4-4L5 15Z"/>',
  check: '<path d="m5 12 4 4L19 6"/>',
  close: '<path d="m6 6 12 12M6 18 18 6"/>',
  more: '<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>',
  bolt: '<path d="m13 2-9 12h7l-1 8 10-12h-7z"/>',
  smile: '<circle cx="12" cy="12" r="9"/><path d="M8 14c2 3 6 3 8 0m-7-5h.02m6 0h.02"/>',
  note: '<path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Zm0 0v6h6M8 13h8m-8 4h6"/>',
  shuffle: '<path d="M3 6h3c5 0 7 12 12 12h3m-4-4 4 4-4 4M3 18h3c2 0 4-3 5-6m3-4c1-1 2-2 4-2h3m-4-4 4 4-4 4"/>',
  paw: '<ellipse cx="5" cy="9" rx="2" ry="3" transform="rotate(-25 5 9)"/><ellipse cx="10" cy="5" rx="2" ry="3"/><ellipse cx="15" cy="5" rx="2" ry="3"/><ellipse cx="20" cy="9" rx="2" ry="3" transform="rotate(25 20 9)"/><path d="M7 18c0-3 4-7 6-7s6 4 6 7c0 3-4 2-6 1-2 1-6 2-6-1Z"/>',
  inbox: '<path d="M4 4h16l2 11v4a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1v-4zM2 15h6l2 2h4l2-2h6"/>'
};

export const icon = (name, size = 20) => `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths[name] ?? ''}</svg>`;

export function dogTrail(percent) {
  return `<div class="dog-trail" aria-hidden="true" style="--journey-progress:${percent / 100}">
    <img class="trail-dog" src="${dogPhoto}" width="152" height="85" alt="">
    <span class="trail-treat">🦴</span>
  </div>`;
}
