// Copper prices; whole recipe batches, no credit for unused output.
function craftEngine(recipes, prices, vendor, maxDepth=5){
 const by=new Map(); const valid=recipes.filter(r=>Number.isSafeInteger(Number(r.item))&&Number.isSafeInteger(Number(r.qty))&&r.qty>0&&Array.isArray(r.r)&&r.r.length&&r.r.every(a=>Array.isArray(a)&&Number.isSafeInteger(Number(a[0]))&&Number.isSafeInteger(Number(a[1]))&&a[1]>0));
 for(const r of valid){let id=Number(r.item);if(!by.has(id))by.set(id,[]);by.get(id).push(r)}
 const positive=x=>Number.isFinite(Number(x))&&Number(x)>0;
 function direct(id,n){let a=prices.get(id)?.ask,v=vendor?.[id],opts=[];if(positive(a))opts.push({cost:Number(a)*n,lines:[`${id} ×${n} HV`]});if(positive(v))opts.push({cost:Number(v)*n,lines:[`${id} ×${n} marchand`]});return opts.sort((a,b)=>a.cost-b.cost)[0]||null}
 function plan(id,n,path,depth,budget){let best=direct(id,n);if(depth<=0||path.has(id)||--budget.left<0)return best;let next=new Set(path);next.add(id);for(const r of by.get(id)||[]){let p=batch(r,Math.ceil(n/Number(r.qty)),next,depth-1,budget);if(p&&(!best||p.cost<best.cost))best={cost:p.cost,lines:[`Fabriquer ${r.name||id} ×${Math.ceil(n/Number(r.qty))*Number(r.qty)}`,...p.lines]}}return best}
 function batch(r,n,path,depth,budget,recursive=true){let cost=0,lines=[],needs=new Map();for(let [id,q] of r.r){id=Number(id);needs.set(id,(needs.get(id)||0)+Number(q)*n)}for(let [id,q] of needs){let p=recursive?plan(id,q,path,depth,budget):direct(id,q);if(!p)return null;cost+=p.cost;lines.push(...p.lines)}return Number.isFinite(cost)?{cost,lines}:null}
 function evaluate(r,n=1){if(!valid.includes(r)||!Number.isSafeInteger(n)||n<1||n>1000)return null;let id=Number(r.item),qty=Number(r.qty)*n,ask=prices.get(id)?.ask,raw=batch(r,n,new Set([id]),0,{left:0},false),budget={left:3000},p=batch(r,n,new Set([id]),maxDepth,budget),buy=direct(id,qty);if(!p||!positive(ask)||p.cost<=0)return null;let revenue=Number(ask)*qty*.95;return {r,qty,cost:p.cost,directCost:raw?.cost??null,buyCost:buy?.cost??null,profit:revenue-p.cost,roi:(revenue/p.cost-1)*100,breakeven:p.cost/(qty*.95),vol:prices.get(id)?.vol24,components:p.lines.join(' → '),limited:budget.left<0}}
 return {evaluate,valid};
}
if(typeof module!=='undefined')module.exports=craftEngine;
