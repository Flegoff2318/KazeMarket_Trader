const assert = require('node:assert/strict');
const { copperParts, goldHTML, moneyHTML, moneyText, portfolioPrice } = require('./money');

assert.deepEqual(copperParts(101010).units.map(unit => unit.count), [10, 10, 10]);
assert.equal(moneyText(-101010), '−10 po 10 pa 10 pc');
assert.equal(moneyText(1579, true), '15 pa 79 pc');
assert.equal(moneyText(9999.6), '1 po 0 pa 0 pc');
assert.equal(moneyText(-0.2), '0 po 0 pa 0 pc');
assert.equal(moneyHTML(null), '—');
assert.equal(moneyHTML(Infinity), '—');
assert.match(goldHTML(1.49), /aria-label="1 or, 49 argent, 0 cuivre"/);
assert.deepEqual([...moneyHTML(101010).matchAll(/\/assets\/coins\/(\w+)\.png/g)].map(match => match[1]),
  ['gold', 'silver', 'copper']);

const lot = portfolioPrice([1, 23, 46], 3, true);
assert.equal(lot.totalCopper, 12346);
assert.equal(lot.unitGold, 1.2346 / 3);
assert.equal(Math.round(lot.unitGold * 3 * 10000), 12346);
assert.deepEqual(portfolioPrice([1, 23, 46], 3, false), { unitGold: 1.2346, totalCopper: 37038 });
assert.deepEqual(portfolioPrice([0, 100, 100], 1, false), { unitGold: 1.01, totalCopper: 10100 });
for (const [parts, quantity] of [
  [[0, 0, 0], 1], [[-1, 0, 5], 1], [[0, 0.5, 0], 1],
  [[0, NaN, 1], 1], [[1, 0, 0], 0], [[Number.MAX_SAFE_INTEGER, 0, 0], 1]
]) {
  assert.equal(portfolioPrice(parts, quantity, true), null);
}
