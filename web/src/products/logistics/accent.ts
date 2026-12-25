// The main colour of a garage. Every tint in theme.css is mixed from it; here is only what a mix cannot decide: whether something can be read.
/** Main colours to choose from: all of them read well with white on them, and none is close to the red of warnings. */
export const ACCENTS: [hex: string, name: string][] = [['#1d5fb8', 'Xanh biển'], ['#0b7285', 'Xanh cổ vịt'], ['#24406e', 'Xanh đêm'], ['#1f7a4d', 'Xanh lá'], ['#6b4fa8', 'Tím'], ['#7b5536', 'Nâu'], ['#a8560f', 'Cam đất'], ['#3f4a52', 'Xám than']];

type Rgb = [r: number, g: number, b: number];
const parse = (hex: string): Rgb => [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16)) as Rgb;
function light(rgb: Rgb) { const [r, g, b] = rgb.map((v) => { const x = v / 255; return x <= .04045 ? x / 12.92 : ((x + .055) / 1.055) ** 2.4; }) as Rgb; return .2126 * r + .7152 * g + .0722 * b; }
/** The same colour, dark enough for words on white and on its own tint. */
function readable(rgb: Rgb): Rgb { let out = rgb.map((v) => v * .88) as Rgb; while (light(out) > .115) out = out.map((v) => v * .94) as Rgb; return out; }

export function setAccent(hex: string) {
  const rgb = parse(hex); const root = document.documentElement.style;
  root.setProperty('--accent', hex); root.setProperty('--on-accent', light(rgb) > .18 ? '#1f1f1f' : '#ffffff'); root.setProperty('--deep', `rgb(${readable(rgb).map(Math.round).join(' ')})`);
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', hex); // the bar around the page on a phone
}
