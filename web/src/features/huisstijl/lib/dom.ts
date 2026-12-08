export type Attrs = Record<string, string | boolean | undefined>;

/** Maakt een element met attributen (true = leeg attribuut, false/undefined = weglaten) en kinderen. */
export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attrs: Attrs = {},
  ...kids: (Node | string)[]
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === undefined || v === false) continue;
    node.setAttribute(k, v === true ? "" : v);
  }
  node.append(...kids);
  return node;
}

let counter = 0;
/** Unieke id voor aria-koppelingen. */
export function uid(prefix: string): string {
  counter += 1;
  return `${prefix}-${counter}`;
}
