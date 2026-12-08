// Eigen SVG's (Apache-2.0). Kleuren komen uit CSS-klassen, dus uit de tokens.
const MARK = "M22 0H74A22 22 0 0 1 96 22V74A22 22 0 0 1 74 96H22A22 22 0 0 1 0 74V22A22 22 0 0 1 22 0Z M30 22H68V36H44V42H58V54H44V74H30Z";

/** Het Fosyx-logo (beeldmerk + woordmerk), themabaar. */
export function logoSvg(): string {
  return '<svg class="fx-logo" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 96" role="img" aria-label="Fosyx">' +
    '<g fill="none" stroke-width="10" stroke-linecap="round" stroke-linejoin="round">' +
    '<g class="fx-logo-mark"><rect x="5" y="5" width="86" height="86" rx="22"/><path d="M34 70V28H66M34 48H58"/></g>' +
    '<g class="fx-logo-word"><path d="M120 70V24H150M120 46H144"/><ellipse cx="181" cy="55" rx="14" ry="15"/>' +
    '<path d="M226 45C219 38 209 41 209 48C209 56 227 54 227 62C227 70 216 72 208 65"/>' +
    '<path d="M236 40L251 68M264 40L244 84"/><path d="M272 40L298 70M298 40L272 70"/></g></g></svg>';
}

/** App-icoon: tegel in primaire kleur met het beeldmerk (decoratief; de naam staat ernaast). */
export function appIconSvg(): string {
  return '<svg class="fx-appicon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" aria-hidden="true" focusable="false">' +
    '<rect class="fx-appicon-bg" width="128" height="128" rx="28"/>' +
    `<path class="fx-appicon-mark" transform="translate(16 16)" fill-rule="evenodd" d="${MARK}"/></svg>`;
}

/** Klein pijltje voor menuknoppen. */
export function caretSvg(): string {
  return '<svg class="fx-caret" viewBox="0 0 12 12" width="12" height="12" aria-hidden="true" focusable="false"><path d="M2 4l4 4 4-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>';
}

export function svgNode(markup: string): Element {
  const wrap = document.createElement("span");
  wrap.innerHTML = markup; // alleen vaste, eigen SVG-teksten
  return wrap.firstElementChild as Element;
}
