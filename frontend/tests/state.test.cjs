const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
function state(){const sandbox={setTimeout,clearTimeout,console};vm.createContext(sandbox);vm.runInContext(fs.readFileSync(require('node:path').join(__dirname,'../dist/app.js'),'utf8'),sandbox);return sandbox.NewsState}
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
