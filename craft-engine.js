function resolveCraftItemName(id, quote, catalog) {
  id = Number(id);
  if (!Number.isSafeInteger(id) || id < 1) return null;
  const entry = catalog?.[id];
  const catalogName = entry?.id == null || Number(entry.id) === id ? entry?.name : null;
  for (const candidate of [quote?.name, catalogName]) {
    if (typeof candidate !== 'string') continue;
    const name = candidate.trim();
    if (name && name !== String(id)) return name;
  }
  return null;
}

// Prices are in copper. Intermediate recipes use whole batches and give no
// credit for unused output.
function craftEngine(recipes, prices, vendor, maxDepth = 5) {
  const positiveInteger = value => Number.isSafeInteger(Number(value)) && Number(value) > 0;
  const valid = recipes.filter(recipe => recipe && positiveInteger(recipe.item) && positiveInteger(recipe.qty) &&
    Array.isArray(recipe.r) && recipe.r.length > 0 && recipe.r.every(reagent => Array.isArray(reagent) &&
      positiveInteger(reagent[0]) && positiveInteger(reagent[1])));
  const byItem = new Map();
  for (const recipe of valid) {
    const id = Number(recipe.item);
    if (!byItem.has(id)) byItem.set(id, []);
    byItem.get(id).push(recipe);
  }
  const validSet = new Set(valid);
  const positive = value => Number.isFinite(Number(value)) && Number(value) > 0;
  const buyAll = { autoCraft: false };

  function direct(id, quantity) {
    const ask = prices.get(id)?.ask;
    const vendorPrice = vendor?.[id];
    if (positive(ask) && (!positive(vendorPrice) || Number(ask) <= Number(vendorPrice))) {
      return { cost: Number(ask) * quantity, steps: [{ action: 'auction', id, quantity }] };
    }
    if (positive(vendorPrice)) {
      return { cost: Number(vendorPrice) * quantity, steps: [{ action: 'vendor', id, quantity }] };
    }
    return null;
  }

  function plan(id, quantity, path, depth, budget, options) {
    const choice = options.choices?.get(id);
    let best = choice === 'craft' ? null : direct(id, quantity);
    const allowCraft = choice === 'craft' || (options.autoCraft && choice !== 'buy');
    if (!allowCraft || depth <= 0 || path.has(id) || --budget.left < 0) return best;
    const next = new Set(path).add(id);
    for (const recipe of byItem.get(id) || []) {
      const batches = Math.ceil(quantity / Number(recipe.qty));
      const ingredients = batch(recipe, batches, next, depth - 1, budget, options);
      if (ingredients && (!best || ingredients.cost < best.cost)) {
        best = {
          cost: ingredients.cost,
          steps: [{ action: 'craft', id, quantity: batches * Number(recipe.qty), recipeName: recipe.name }, ...ingredients.steps]
        };
      }
    }
    return best;
  }

  function batch(recipe, lots, path, depth, budget, options) {
    const needs = new Map();
    for (const [item, quantity] of recipe.r) {
      const id = Number(item);
      needs.set(id, (needs.get(id) || 0) + Number(quantity) * lots);
    }
    let cost = 0;
    const steps = [];
    for (const [id, quantity] of needs) {
      const ingredient = plan(id, quantity, path, depth, budget, options);
      if (!ingredient) return null;
      cost += ingredient.cost;
      steps.push(...ingredient.steps);
    }
    return Number.isFinite(cost) ? { cost, steps } : null;
  }

  function evaluate(recipe, lots = 1, choices) {
    if (!validSet.has(recipe) || !Number.isSafeInteger(lots) || lots < 1 || lots > 1000) return null;
    const id = Number(recipe.item);
    const quantity = Number(recipe.qty) * lots;
    const quote = prices.get(id);
    if (!positive(quote?.ask)) return null;
    const path = new Set([id]);
    const budget = { left: 3000 };
    const directPlan = batch(recipe, lots, path, 0, budget, buyAll);
    const route = maxDepth > 0 || choices?.size
      ? batch(recipe, lots, path, maxDepth || 5, budget, { autoCraft: maxDepth > 0, choices })
      : directPlan;
    if (!route || route.cost <= 0) return null;
    const revenue = Number(quote.ask) * quantity * .95;
    return {
      r: recipe, qty: quantity, cost: route.cost,
      directCost: directPlan?.cost ?? null, buyCost: direct(id, quantity)?.cost ?? null,
      profit: revenue - route.cost, roi: (revenue / route.cost - 1) * 100,
      breakeven: route.cost / (quantity * .95), vol: quote.vol24,
      steps: route.steps,
      components: route.steps.map(step => step.action === 'craft'
        ? `Fabriquer ${step.recipeName || step.id} ×${step.quantity}`
        : `${step.id} ×${step.quantity} ${step.action === 'auction' ? 'HV' : 'marchand'}`).join(' → '),
      limited: budget.left < 0
    };
  }

  function canChoose(id) {
    return byItem.has(id) && direct(id, 1) !== null;
  }

  return { evaluate, valid, canChoose };
}

if (typeof module !== 'undefined') {
  module.exports = craftEngine;
  module.exports.resolveCraftItemName = resolveCraftItemName;
}
