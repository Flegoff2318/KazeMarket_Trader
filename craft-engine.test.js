const assert=require('node:assert/strict'),engine=require('./craft-engine');
const recipes=[{item:2,qty:3,r:[[1,2]],name:'intermediate'},{item:3,qty:1,r:[[2,4]],name:'final'},{item:1,qty:1,r:[[3,1]],name:'cycle'}];
let e=engine(recipes,new Map([[1,{ask:100}],[2,{ask:200}],[3,{ask:1000}]]),{}),x=e.evaluate(recipes[1]);assert.equal(x.cost,400);assert.equal(x.directCost,800);assert.equal(x.profit,550);assert.equal(e.evaluate(recipes[1],2).cost,600);assert.equal(engine(recipes,new Map([[3,{ask:1000}]]),{}).evaluate(recipes[1]).cost,4000);assert.equal(engine(recipes.slice(0,2),new Map([[3,{ask:1000}]]),{}).evaluate(recipes[1]),null);assert.equal(e.evaluate(recipes[1],0),null);console.log('craft tests OK');

const vendorRecipe = { item: 100, qty: 1, r: [[13511, 2], [248815, 3]], name: 'Final' };
const vendorOnly = { 13511: 150 };
const oreQuote = { name: '248815', ask: 100 };
const catalog = {
  13511: { id: 13511, name: 'Flask of Distilled Wisdom' },
  248815: { id: 248815, name: 'Heavy Thorium Ore' },
  248819: { id: 248815, name: 'Heavy Thorium Ore' }
};
const result = engine([vendorRecipe], new Map([[248815, oreQuote], [100, { ask: 1000 }]]), vendorOnly)
  .evaluate(vendorRecipe);
assert.equal(result.cost, 600);
assert.deepEqual(result.steps, [
  { action: 'vendor', id: 13511, quantity: 2 },
  { action: 'auction', id: 248815, quantity: 3 }
]);
assert.deepEqual(x.steps[0], { action: 'craft', id: 2, quantity: 6, recipeName: 'intermediate' });
assert.deepEqual(result.steps.map(step => engine.resolveCraftItemName(step.id, step.id === 248815 ? oreQuote : null, catalog)),
  ['Flask of Distilled Wisdom', 'Heavy Thorium Ore']);
assert.equal(engine.resolveCraftItemName(248819, null, catalog), null);
assert.equal(result.components, '13511 ×2 marchand → 248815 ×3 HV');

const mooncloth = { item: 14342, qty: 1, r: [[14256, 2]], name: 'Mooncloth' };
const moonclothRobe = { item: 18486, qty: 1, r: [[14342, 6]], name: 'Mooncloth Robe' };
const textileRecipes = [mooncloth, moonclothRobe];
const textileQuotes = new Map([[14256, { ask: 100 }], [14342, { ask: 750 }], [18486, { ask: 3500 }]]);
const made = engine(textileRecipes, textileQuotes, {}).evaluate(moonclothRobe, 2);
const purchased = engine(textileRecipes, textileQuotes, {}, 0).evaluate(moonclothRobe, 2);
assert.equal(made.cost, 2400);
assert.equal(made.profit, 4250);
assert.equal(purchased.cost, 9000);
assert.equal(purchased.profit, -2350);
assert.equal(purchased.directCost, purchased.cost);
assert.deepEqual(purchased.steps, [{ action: 'auction', id: 14342, quantity: 12 }]);
assert.equal(engine([vendorRecipe], new Map([[248815, oreQuote], [100, { ask: 1000 }]]), vendorOnly, 0)
  .evaluate(vendorRecipe).cost, 600);
textileQuotes.delete(14342);
assert.equal(engine(textileRecipes, textileQuotes, {}, 0).evaluate(moonclothRobe), null);
assert.equal(engine(textileRecipes, textileQuotes, {}).evaluate(moonclothRobe).cost, 1200);
