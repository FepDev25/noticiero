const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
function state(){const sandbox={setTimeout,clearTimeout,console};vm.createContext(sandbox);vm.runInContext(fs.readFileSync(require('node:path').join(__dirname,'../dist/app.js'),'utf8'),sandbox);return sandbox.NewsState}
test('sourceFailureNamesTheAffectedPublisherAndExplainsRateLimits',()=>{
 const ns=state(),sources=[{id:'check',name:'Ecuador Chequea',enabled:true},{id:'off',name:'Desactivada',enabled:false}];
 assert.equal(ns.sourceFailuresLabel(sources,[{sourceId:'check',errorCode:'http_429'},{sourceId:'off',errorCode:'network'}]),'Ecuador Chequea: límite temporal (429)');
 assert.equal(ns.sourceFailuresLabel(sources,[{sourceId:'check',errorCode:''}]),'');
 assert.equal(ns.sourceFailuresLabel([...sources,{id:'bbc',name:'BBC',enabled:true}],[{sourceId:'check',errorCode:'http_429'},{sourceId:'bbc',errorCode:'network'}]),'2 fuentes con error');
});
test('ignoresLateArticleResponse',()=>{const ns=state();const c=new ns.Selection();const a=c.begin('a');const b=c.begin('b');assert.equal(c.apply(b,{id:'b',body:'B'}),true);assert.equal(c.apply(a,{id:'a',body:'A'}),false);assert.equal(c.current.id,'b')});
test('anOldFailureForTheSameArticleIsNotCurrent',()=>{const c=new (state().Selection)();const old=c.begin('a');const latest=c.begin('a');assert.equal(c.isCurrent(old),false);assert.equal(c.isCurrent(latest),true)});
test('keepsScrollAnchorWhenNewRowsAreInserted',()=>{assert.equal(state().scrollAfterInsert(400,30,150),520)});
test('backgroundRefreshCannotConsumeNavigationIntent',()=>{const intent=new (state().RefreshIntent)();const navigation=intent.begin(true);const background=intent.begin(false);assert.equal(intent.consumeSelection(navigation),false);assert.equal(intent.consumeSelection(background),true);assert.equal(intent.consumeSelection(background),false)});
test('restoresTheEquivalentFocusedControlAfterReplacement',()=>{const ns=state();let focused;const element=id=>({id:'',dataset:{action:'article',id},getAttribute:()=>'',focus(){focused=this}});const old=element('a');const root={elements:[old],contains(el){return this.elements.includes(el)},querySelectorAll(){return this.elements}};focused=old;const key=ns.captureFocus(root,old);const replacement=element('a');root.elements=[element('new'),replacement];assert.equal(ns.restoreFocus(root,key),true);assert.equal(focused,replacement)});
test('selectionFormPreservesAllEditableFilterFields',()=>{
 const data=new FormData();data.set('terms',' anime, manga, ');data.set('excludeTerms','quiz');data.set('topics','Anime, Manga');data.set('excludeTopics','Games');data.set('paths','/news/');data.set('excludePaths','/news/quizzes/');
 const rule=JSON.parse(JSON.stringify(state().selectionRule(data)));
 assert.deepEqual(rule,{terms:['anime','manga'],excludeTerms:['quiz'],topics:['Anime','Manga'],excludeTopics:['Games'],paths:['/news/'],excludePaths:['/news/quizzes/']});
});
test('followFiltersStayScopedAndSurviveRefresh',()=>{
 const ns=state(),roles={games:'g',mmos:'m'},f=[{id:'gw2',scope:'games',enabled:true},{id:'gw3',scope:'mmos',enabled:true}];
 assert.deepEqual(JSON.parse(JSON.stringify(ns.followFilters('g',false,roles,f,'gw2','all'))),{followId:'gw2',mmoView:''});
 assert.equal(ns.followFilters('m',false,roles,f,'gw2','discover').followId,'');
 assert.equal(ns.followFilters('g',true,roles,f,'gw2','all').followId,'');
 assert.equal(ns.followFilters('g',false,roles,[{...f[0],enabled:false}],'gw2','all').followId,'');
 assert.equal(ns.followFilters('m',false,roles,f,'gw3','discover').followId,'');
});
test('followEditorSerializesEveryMatcherAndAllRuleFields',()=>{
 const d=new FormData();d.set('name','My game');d.set('scope','games');d.set('enabled','on');d.set('officialUrl','https://example.com');d.set('platforms','PC, Android');d.set('source0','first');d.set('0-terms','game');d.set('0-excludeTopics','Streams');d.set('0-paths','/news/');d.set('0-excludePaths','/ads/');d.set('source1','second');d.set('1-topics','MMORPG');
 const f=JSON.parse(JSON.stringify(state().followValues(d,'id',2)));
 assert.equal(f.matchers.length,2);assert.deepEqual(f.platforms,['PC','Android']);assert.deepEqual(f.matchers[0].rule.excludePaths,['/ads/']);assert.deepEqual(f.matchers[0].rule.excludeTopics,['Streams']);assert.deepEqual(f.matchers[1].rule.topics,['MMORPG']);
});
test('publisherDayAndUpdatedDatesKeepTheirMeaning',()=>{
 const ns=state();assert.deepEqual(JSON.parse(JSON.stringify(ns.articleDate({publishedAt:null,modifiedAt:'2026-09-14T00:00:00Z',firstSeenAt:'2026-11-06T15:00:00Z',datePrecision:'day'}))),{prefix:'Actualizada: ',stamp:'2026-09-14T00:00:00Z',day:true});
 assert.equal(ns.articleDate({publishedAt:null,firstSeenAt:'seen'}).prefix,'Detectada: ');
});
test('defaultMMOViewUsesTheBackendUnfilteredValue',()=>{
 assert.equal(state().followFilters('m',false,{mmos:'m'},[],'','all').mmoView,'');
});
test('categoryTreeKeepsSubsectionsBelowTheirParent',()=>{
 const cats=[{id:'sports',name:'Deportes',rank:3},{id:'anime',name:'Anime',rank:4},{id:'games',name:'Juegos',rank:5},{id:'mmos',name:'MMOs',rank:6,parentId:'games'},{id:'chelsea',name:'Chelsea FC',rank:7,parentId:'sports'}];
 const tree=state().categoryTree(cats);assert.deepEqual(JSON.parse(JSON.stringify(tree.map(b=>[b.category.id,b.children.map(c=>c.id)]))),[['sports',['chelsea']],['anime',[]],['games',['mmos']]]);
 assert.equal(state().categoryLabel(cats,'chelsea'),'Deportes / Chelsea FC');
 assert.deepEqual(JSON.parse(JSON.stringify(state().categoryParents(cats,'games').map(c=>c.id))),['sports','anime']);
});
test('navigatingToChildOpensItsBranchWithoutChangingOtherCollapsedBranches',()=>{
 const cats=[{id:'games',name:'Juegos',rank:5},{id:'sports',name:'Deportes',rank:3},{id:'mmos',name:'MMOs',rank:6,parentId:'games'}];const closed=new Set(['games','sports']);
 state().expandCategory(cats,'mmos',closed);assert.equal(closed.has('games'),false);assert.equal(closed.has('sports'),true);
});
test('categoryIconsDistinguishSportsAndHonorMappedGameIdentities',()=>{
 const ns=state();assert.equal(ns.categoryIcon({id:'custom',name:'Chelsea FC',rank:7},{}),'football');assert.equal(ns.categoryIcon({id:'custom',name:'Denver Nuggets',rank:8},{}),'basketball');assert.equal(ns.categoryIcon({id:'custom',name:'Novak Djokovic',rank:9},{}),'tennis');assert.equal(ns.categoryIcon({id:'game-uuid',name:'Mi colección',rank:5},{games:'game-uuid'}),'gamepad');assert.equal(ns.categoryIcon({id:'ia',name:'Mis herramientas',rank:2},{}),'brain');assert.equal(ns.categoryIcon({id:'custom',name:'Otra cosa',rank:10},{}),'topic');
});
test('lateTranslationsCannotReplaceAnotherReaderOrItsPendingState',()=>{
 const ns=state(),s=new ns.TranslationState();const first=s.begin('live:a');s.reset();const second=s.begin('saved:a');assert.equal(s.apply(first,'saved:a',{title:'Wrong'}),false);assert.equal(s.pending,true);assert.equal(s.apply(second,'saved:a',{title:'Correct'}),true);assert.equal(s.showing,true);assert.equal(s.value.title,'Correct');s.showing=false;assert.equal(s.value.title,'Correct');
});
