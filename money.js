const moneyUnits = [
  { metal: 'gold', label: 'or', short: 'po', place: 10000 },
  { metal: 'silver', label: 'argent', short: 'pa', place: 100 },
  { metal: 'copper', label: 'cuivre', short: 'pc', place: 1 }
];
const coinDigits = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 0 });

function portfolioPrice(denominations, quantity, total) {
  if (!Number.isSafeInteger(quantity) || quantity <= 0 ||
      denominations.length !== moneyUnits.length ||
      denominations.some(value => !Number.isSafeInteger(value) || value < 0)) return null;
  const copper = moneyUnits.reduce((sum, unit, index) => sum + denominations[index] * unit.place, 0);
  const totalCopper = total ? copper : copper * quantity;
  if (!Number.isSafeInteger(totalCopper) || totalCopper <= 0) return null;
  return { unitGold: total ? copper / 10000 / quantity : copper / 10000, totalCopper };
}

function copperParts(value, compact = false) {
  if (!Number.isFinite(value)) return null;
  const amount = Math.round(Math.abs(value));
  if (!Number.isSafeInteger(amount)) return null;
  const sign = value < 0 && amount > 0 ? '−' : '';
  let rest = amount;
  const units = moneyUnits.map(unit => {
    const count = Math.floor(rest / unit.place);
    rest %= unit.place;
    return { ...unit, count };
  });
  const start = compact ? units.findIndex(unit => unit.count !== 0 || unit.place === 1) : 0;
  return { sign, units: units.slice(start) };
}

function moneyText(copper, compact = false) {
  const amount = copperParts(copper, compact);
  if (!amount) return '—';
  return amount.sign + amount.units.map(unit => coinDigits.format(unit.count) + ' ' + unit.short).join(' ');
}

function coinPath(metal) {
  return '/assets/coins/' + metal + '.png';
}

function moneyHTML(copper, compact = false) {
  const amount = copperParts(copper, compact);
  if (!amount) return '—';
  const label = amount.sign + amount.units.map(unit => coinDigits.format(unit.count) + ' ' + unit.label).join(', ');
  const units = amount.units.map(unit =>
    `<span class="coin-unit">${coinDigits.format(unit.count)}<img src="${coinPath(unit.metal)}" alt="" width="12" height="12"></span>`);
  return `<span class="coin-amount" role="img" aria-label="${label}">${amount.sign}${units.join('')}</span>`;
}

function goldHTML(gold, compact = false) {
  return moneyHTML(Number.isFinite(gold) ? gold * 10000 : null, compact);
}

function goldText(gold, compact = false) {
  return moneyText(Number.isFinite(gold) ? gold * 10000 : null, compact);
}

const canvasCoins = new Map();
function loadCanvasCoins() {
  return Promise.all(moneyUnits.map(async ({ metal }) => {
    const icon = new Image();
    icon.src = coinPath(metal);
    try {
      await icon.decode();
      canvasCoins.set(metal, icon);
    } catch {
      // The canvas can use currency abbreviations if artwork is unavailable.
    }
  }));
}

function canvasMoney(context, gold, x, y, maxWidth) {
  const copper = Number.isFinite(gold) ? gold * 10000 : null;
  const amount = copperParts(copper, true);
  if (!amount || canvasCoins.size !== moneyUnits.length) {
    context.fillText(moneyText(copper, true), x, y, maxWidth);
    return;
  }
  const units = amount.units.map((unit, index) => {
    const text = (index === 0 ? amount.sign : '') + coinDigits.format(unit.count);
    return { ...unit, text, width: context.measureText(text).width };
  });
  const width = units.reduce((sum, unit) => sum + unit.width + 15, 0) - 3;
  context.save();
  context.translate(x, y);
  context.scale(Math.min(1, maxWidth / width), 1);
  let offset = 0;
  for (const unit of units) {
    context.fillText(unit.text, offset, 0);
    offset += unit.width + 2;
    context.drawImage(canvasCoins.get(unit.metal), offset, -10, 10, 10);
    offset += 13;
  }
  context.restore();
}

if (typeof module !== 'undefined') module.exports = { copperParts, moneyText, moneyHTML, goldHTML, portfolioPrice };
