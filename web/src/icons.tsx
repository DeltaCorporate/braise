// Icons: Lucide (ISC). Logo and project marks: docs/design. See public/licenses.txt.
import { NAME } from "./brand";

export type IconName = "panel-left" | "layout-grid" | "radio" | "boxes" | "scroll-text" | "clock-3" | "settings-2" | "sliders-horizontal" | "settings" | "chevrons-up-down" | "chevron-down" | "check" | "eye" | "zap" | "rotate-cw" | "circle-check" | "circle-x" | "loader-circle" | "ellipsis" | "list-filter" | "arrow-down" | "plus" | "search" | "upload" | "sun" | "moon" | "copy" | "keyboard" | "chevron-right" | "x" | "info" | "arrow-up" | "folder" | "circle-alert" | "unplug" | "minus" | "chevron-up" | "check-check" | "trash";

export const Icon = ({ n }: { n: IconName }) => (
  <svg class="icon" aria-hidden="true">
    <use href={`#i-${n}`} />
  </svg>
);

/** Every icon once, at the top of the page. */
export const Sprite = () => (
  <svg width="0" height="0" class="sprite" aria-hidden="true">
    <symbol id="i-panel-left" viewBox="0 0 24 24">
      <rect width="18" height="18" x="3" y="3" rx="2" />
      <path d="M9 3v18" />
    </symbol>
    <symbol id="i-layout-grid" viewBox="0 0 24 24">
      <rect width="7" height="7" x="3" y="3" rx="1" />
      <rect width="7" height="7" x="14" y="3" rx="1" />
      <rect width="7" height="7" x="14" y="14" rx="1" />
      <rect width="7" height="7" x="3" y="14" rx="1" />
    </symbol>
    <symbol id="i-radio" viewBox="0 0 24 24">
      <path d="M16.247 7.761a6 6 0 0 1 0 8.478" />
      <path d="M19.075 4.933a10 10 0 0 1 0 14.134" />
      <path d="M4.925 19.067a10 10 0 0 1 0-14.134" />
      <path d="M7.753 16.239a6 6 0 0 1 0-8.478" />
      <circle cx="12" cy="12" r="2" />
    </symbol>
    <symbol id="i-boxes" viewBox="0 0 24 24">
      <path d="M2.97 12.92A2 2 0 0 0 2 14.63v3.24a2 2 0 0 0 .97 1.71l3 1.8a2 2 0 0 0 2.06 0L12 19v-5.5l-5-3z" />
      <path d="m7 16.5-4.74-2.85" />
      <path d="m7 16.5 5-3" />
      <path d="M7 16.5v5.17" />
      <path d="M12 13.5V19l3.97 2.38a2 2 0 0 0 2.06 0l3-1.8a2 2 0 0 0 .97-1.71v-3.24a2 2 0 0 0-.97-1.71L17 10.5z" />
      <path d="m17 16.5-5-3" />
      <path d="m17 16.5 4.74-2.85" />
      <path d="M17 16.5v5.17" />
      <path d="M7.97 4.42A2 2 0 0 0 7 6.13v4.37l5 3 5-3V6.13a2 2 0 0 0-.97-1.71l-3-1.8a2 2 0 0 0-2.06 0z" />
      <path d="M12 8 7.26 5.15" />
      <path d="m12 8 4.74-2.85" />
      <path d="M12 13.5V8" />
    </symbol>
    <symbol id="i-scroll-text" viewBox="0 0 24 24">
      <path d="M15 12h-5" />
      <path d="M15 8h-5" />
      <path d="M19 17V5a2 2 0 0 0-2-2H4" />
      <path d="M8 21h12a2 2 0 0 0 2-2v-1a1 1 0 0 0-1-1H11a1 1 0 0 0-1 1v1a2 2 0 1 1-4 0V5a2 2 0 1 0-4 0v2a1 1 0 0 0 1 1h3" />
    </symbol>
    <symbol id="i-clock-3" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="10" />
      <path d="M12 6v6h4" />
    </symbol>
    <symbol id="i-settings-2" viewBox="0 0 24 24">
      <path d="M14 17H5" />
      <path d="M19 7h-9" />
      <circle cx="17" cy="17" r="3" />
      <circle cx="7" cy="7" r="3" />
    </symbol>
    <symbol id="i-sliders-horizontal" viewBox="0 0 24 24">
      <path d="M10 5H3" />
      <path d="M12 19H3" />
      <path d="M14 3v4" />
      <path d="M16 17v4" />
      <path d="M21 12h-9" />
      <path d="M21 19h-5" />
      <path d="M21 5h-7" />
      <path d="M8 10v4" />
      <path d="M8 12H3" />
    </symbol>
    <symbol id="i-settings" viewBox="0 0 24 24">
      <path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915" />
      <circle cx="12" cy="12" r="3" />
    </symbol>
    <symbol id="i-chevrons-up-down" viewBox="0 0 24 24">
      <path d="m7 15 5 5 5-5" />
      <path d="m7 9 5-5 5 5" />
    </symbol>
    <symbol id="i-chevron-down" viewBox="0 0 24 24">
      <path d="m6 9 6 6 6-6" />
    </symbol>
    <symbol id="i-check" viewBox="0 0 24 24">
      <path d="M20 6 9 17l-5-5" />
    </symbol>
    <symbol id="i-eye" viewBox="0 0 24 24">
      <path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0" />
      <circle cx="12" cy="12" r="3" />
    </symbol>
    <symbol id="i-zap" viewBox="0 0 24 24">
      <path d="M15.914 4a1.5 1.5 0 0 0-2.474-1.561l-9 9A1.5 1.5 0 0 0 5.5 14h4.002a.5.5 0 0 1 .471.666L8.086 20a1.5 1.5 0 0 0 2.475 1.56l9-9A1.5 1.5 0 0 0 18.5 10h-3.997a.5.5 0 0 1-.472-.667z" />
    </symbol>
    <symbol id="i-rotate-cw" viewBox="0 0 24 24">
      <path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8" />
      <path d="M21 3v5h-5" />
    </symbol>
    <symbol id="i-circle-check" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="10" />
      <path d="m16 9-5.5 5.5L8 12" />
    </symbol>
    <symbol id="i-circle-x" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="10" />
      <path d="m15 9-6 6" />
      <path d="m9 9 6 6" />
    </symbol>
    <symbol id="i-loader-circle" viewBox="0 0 24 24">
      <path d="M21 12a9 9 0 1 1-6.219-8.56" />
    </symbol>
    <symbol id="i-ellipsis" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="1" />
      <circle cx="19" cy="12" r="1" />
      <circle cx="5" cy="12" r="1" />
    </symbol>
    <symbol id="i-list-filter" viewBox="0 0 24 24">
      <path d="M2 5h20" />
      <path d="M6 12h12" />
      <path d="M9 19h6" />
    </symbol>
    <symbol id="i-arrow-down" viewBox="0 0 24 24">
      <path d="M12 5v14" />
      <path d="m19 12-7 7-7-7" />
    </symbol>
    <symbol id="i-plus" viewBox="0 0 24 24">
      <path d="M5 12h14" />
      <path d="M12 5v14" />
    </symbol>
    <symbol id="i-search" viewBox="0 0 24 24">
      <path d="m21 21-4.34-4.34" />
      <circle cx="11" cy="11" r="8" />
    </symbol>
    <symbol id="i-upload" viewBox="0 0 24 24">
      <path d="M12 3v12" />
      <path d="m17 8-5-5-5 5" />
      <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
    </symbol>
    <symbol id="i-sun" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2" />
      <path d="M12 20v2" />
      <path d="m4.93 4.93 1.41 1.41" />
      <path d="m17.66 17.66 1.41 1.41" />
      <path d="M2 12h2" />
      <path d="M20 12h2" />
      <path d="m6.34 17.66-1.41 1.41" />
      <path d="m19.07 4.93-1.41 1.41" />
    </symbol>
    <symbol id="i-moon" viewBox="0 0 24 24">
      <path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401" />
    </symbol>
    <symbol id="i-copy" viewBox="0 0 24 24">
      <rect width="14" height="14" x="8" y="8" rx="2" ry="2" />
      <path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2" />
    </symbol>
    <symbol id="i-keyboard" viewBox="0 0 24 24">
      <path d="M10 8h.01" />
      <path d="M12 12h.01" />
      <path d="M14 8h.01" />
      <path d="M16 12h.01" />
      <path d="M18 8h.01" />
      <path d="M6 8h.01" />
      <path d="M7 16h10" />
      <path d="M8 12h.01" />
      <rect width="20" height="16" x="2" y="4" rx="2" />
    </symbol>
    <symbol id="i-chevron-right" viewBox="0 0 24 24">
      <path d="m9 18 6-6-6-6" />
    </symbol>
    <symbol id="i-x" viewBox="0 0 24 24">
      <path d="M18 6 6 18" />
      <path d="m6 6 12 12" />
    </symbol>
    <symbol id="i-info" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="10" />
      <path d="M12 16v-4" />
      <path d="M12 8h.01" />
    </symbol>
    <symbol id="i-arrow-up" viewBox="0 0 24 24">
      <path d="m5 12 7-7 7 7" />
      <path d="M12 19V5" />
    </symbol>
    <symbol id="i-folder" viewBox="0 0 24 24">
      <path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z" />
    </symbol>
    <symbol id="i-circle-alert" viewBox="0 0 24 24">
      <circle cx="12" cy="12" r="10" />
      <line x1="12" x2="12" y1="8" y2="12" />
      <line x1="12" x2="12.01" y1="16" y2="16" />
    </symbol>
    <symbol id="i-unplug" viewBox="0 0 24 24">
      <path d="m19 5 3-3" />
      <path d="m2 22 3-3" />
      <path d="M6.3 20.3a2.4 2.4 0 0 0 3.4 0L12 18l-6-6-2.3 2.3a2.4 2.4 0 0 0 0 3.4Z" />
      <path d="M7.5 13.5 10 11" />
      <path d="M10.5 16.5 13 14" />
      <path d="m12 6 6 6 2.3-2.3a2.4 2.4 0 0 0 0-3.4l-2.6-2.6a2.4 2.4 0 0 0-3.4 0Z" />
    </symbol>
    <symbol id="i-minus" viewBox="0 0 24 24">
      <path d="M5 12h14" />
    </symbol>
    <symbol id="i-chevron-up" viewBox="0 0 24 24">
      <path d="m18 15-6-6-6 6" />
    </symbol>
    <symbol id="i-check-check" viewBox="0 0 24 24">
      <path d="M18 6 7 17l-5-5" />
      <path d="m22 10-7.5 7.5L13 16" />
    </symbol>
    <symbol id="i-trash" viewBox="0 0 24 24">
      <path d="M3 6h18" />
      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
      <path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
    </symbol>
  </svg>
);

const marks = [
  <><path d="M1 20 11 3h3L4.2 20zm5.4 0 8.6-15 8.5 15h-4L15 12l-4.5 8z"/></>,
  <><path d="M2 7c6 0 8-7 14-4l6 3c-6-2-10 8-20 1m0 5c7 3 12-7 20-2-9-1-12 10-20 2m0 5c8 4 12-7 20-2-5 0-8 7-14 6z"/></>,
  <><g stroke="currentColor" fill="none" stroke-width="2.1"><circle cx="12" cy="12" r="7.5"/><ellipse cx="12" cy="12" rx="12" ry="3.5" transform="rotate(-34 12 12)"/></g></>,
  <><path d="M3 3h18v5H8v13H3zm7 7h8v4h-8zm0 6h4v5h-4z"/></>,
  <><path d="M2 5h4l12 14h-5zm0 3 4 5v6H2zm20 11h-2L8 5h5l5 6V5h4z"/></>,
  <><path d="M12 1 1 12l11 11 11-11Zm0 6 5 5-5 5-5-5Z" fill-rule="evenodd"/></>,
  <><circle cx="7" cy="7" r="5"/><circle cx="17" cy="17" r="5"/><circle cx="17" cy="7" r="4"/><circle cx="7" cy="17" r="4"/></>,
  <><path d="M2 5h12v5H2zm4 7h16v6H6z"/></>,
  <><path d="M2 18 12 2l10 16H2Z"/></>,
];

/** The drawing that tells projects apart. */
export const Mark = ({ id }: { id: number }) => (
  <svg class="mark" viewBox="0 0 24 24" aria-hidden="true">
    {marks[id % marks.length]}
  </svg>
);

export const Logo = () => (
  <svg viewBox="-1 0 578 174" fill="currentColor" class="logotype" role="img" aria-label={NAME}>
    <path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 61C93 75 102 83 116 88C102 92 94 100 89 113C84 100 76 92 62 88C76 83 85 75 89 61Z"/><g transform="translate(200 25)" fill-rule="evenodd">
<path d="M0 4H46C76 4 87 12 87 26C87 40 76 47 58 49C81 51 92 61 92 76C92 97 73 105 48 105H0V102C11 101 13 99 13 91V18C13 10 11 8 0 7ZM32 7V48H44C61 48 68 39 68 26C68 12 60 7 47 7ZM32 51V102H47C65 102 72 94 72 76C72 60 64 51 46 51Z"/>
<path d="M94 105V102Q103 101 103 94V49Q103 42 94 41V39L119 33V52C123 40 132 32 141 32C152 32 155 43 149 48C142 54 138 43 132 44C125 45 119 55 119 68V94Q119 102 132 102V105Z"/>
<path d="M194 94Q186 107 169 107C156 107 150 100 150 90C150 76 164 71 179 66L194 61V51C194 40 190 35 181 35C172 35 169 42 168 48C167 57 164 58 159 56C151 53 157 41 166 37C176 31 190 30 200 35C208 39 210 45 210 55V92Q210 104 218 96L220 98C212 112 194 108 194 94ZM194 64L182 68C172 72 167 78 167 88C167 103 185 106 194 90Z"/>
<circle cx="235" cy="11" r="9.5"/><path d="M218 105V102Q228 101 228 94V49Q228 42 218 41V39L244 33V94Q244 101 254 102V105Z"/>
<path d="M303 36V55H300C295 42 288 35 279 35C269 35 264 40 264 47C264 55 275 58 285 62C298 67 306 72 306 84C306 99 293 107 278 107C267 107 261 103 255 102V81H258C262 94 269 104 280 104C290 104 295 98 295 91C295 83 288 80 273 74C260 69 254 64 254 53C254 39 266 32 280 32Q291 32 303 36Z"/>
<path d="M375 61H326C325 83 333 97 349 97C359 97 367 92 373 81L376 82C371 98 360 107 344 107C323 107 309 92 309 70C309 48 324 32 344 32C364 32 375 44 375 61ZM326 58H358C358 44 354 35 343 35C334 35 328 43 326 58Z"/>
</g>
  </svg>
);

export const Symbol = () => (
  <svg viewBox="-3 0 174 174" fill="currentColor" width="26" height="26" aria-hidden="true">
    <path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 56Q98 79 120 88Q97 97 89 119Q80 97 58 88Q80 79 89 56Z"/>
  </svg>
);
