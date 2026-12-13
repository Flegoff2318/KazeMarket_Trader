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
