const assert = require('node:assert/strict');
const { copperParts, goldHTML, moneyHTML, moneyText } = require('./money');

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
