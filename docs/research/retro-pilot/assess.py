from dom import *
import sys
import json,unicodedata,hashlib
from urllib.parse import urljoin,urlsplit,parse_qs
root=Path(sys.argv[1] if len(sys.argv)>1 else '/tmp/mi-noticiero-retro-pilot');manifest=json.load(open(root/'manifest.json'));readability={i['id']:i for i in json.load(open(root/'readability-results.json'))}
def words(s):return ''.join(re.findall(r'\w+',unicodedata.normalize('NFKC',s).casefold()))
def inside(n,fn):
 while n:
  if fn(n):return True
  n=n.p
 return False
def descendants(n):
 yield n
 for c in n.c:
  if not isinstance(c,str):yield from descendants(c)
def best_src(img,base):
 src=img.a.get('src','');ss=img.a.get('srcset','');choices=[]
 for entry in ss.split(','):
  bits=entry.strip().split()
  if bits and bits[-1].endswith('w'):
   try: choices.append((int(bits[-1][:-1]),bits[0]))
   except ValueError:pass
 if choices:
  adequate=[x for x in choices if x[0]>=900 and x[0]<=1600]
  src=min(adequate)[1] if adequate else max(choices)[1]
 if not src or src.startswith('data:'):src=img.a.get('data-src') or img.a.get('data-lazy-src','')
 return urljoin(base,src) if src and not src.startswith('data:') else ''
report=[]
for i in manifest:
 p=P((root/(i['id']+'.html')).read_text());r=readability[i['id']];readtext=(root/(i['id']+'.readable.txt')).read_text();feed=P(i['feedBody']);feedtext=norm(feed.root.text());main=None;blocks=[]
 if i['group']=='comercio':
  main=next((n for n in p.nodes if 'noscript__content' in n.a.get('class','').split()),None)
  if main:blocks=[norm(n.text()) for n in descendants(main) if n.t in ['p','h2','h3','li'] and len(norm(n.text()))>=30]
 elif i['group']=='bbc':
  main=next((n for n in p.nodes if n.t=='main'),None)
  if main:blocks=[norm(n.text()) for n in descendants(main) if n.t in ['p','h2','h3','li'] and (n.a.get('data-sticky-nav-anchor')=='true' or n.t in ['h2','h3'] and not inside(n,lambda x:x.t in ['nav','aside','footer'])) and len(norm(n.text()))>=30]
 else:
  main=next((n for n in p.nodes if 'article-body-commercial-selector' in n.a.get('class','').split()),None)
  if not main:main=next((n for n in p.nodes if n.a.get('data-gu-name')=='body'),None)
  if main:blocks=[norm(n.text()) for n in descendants(main) if n.t in ['p','h2','h3','li'] and len(norm(n.text()))>=30 and not inside(n,lambda x:('RichLink' in x.a.get('data-spacefinder-type','') or 'Newsletter' in x.a.get('data-spacefinder-type','') or x.a.get('data-component')=='rich-link'))]
 # A direct DOM match corroborates visible static article content, not hidden paywalled text.
 blocks=list(dict.fromkeys(b for b in blocks if not (b.startswith('También puedes seguirnos en') or b.startswith('Y no olvides suscribirte aquí a nuestro newsletter'))));rn,fn=words(readtext),words(feedtext)
 def matches(text):return [b for b in blocks if words(b) in text]
 rm,fm=matches(rn),matches(fn)
 selected='rss' if blocks and len(fm)>=len(rm) else 'html-readability';chosen=feedtext if selected=='rss' else readtext
 adapted=P((root/(i['id']+'.adapted.html')).read_text());adaptedText=norm(adapted.root.text());am=matches(words(adaptedText))
 if blocks and len(matches(words(chosen)))<len(blocks) and len(am)>len(matches(words(chosen))):selected='html-site-adapter';chosen=adaptedText
 cn=words(chosen);matched=matches(cn)
 media=None
 if i['group']=='bbc':media=next((n for n in p.nodes if n.t=='figure' and inside(n,lambda x:x.t=='main')),None)
 if i['group']=='chelsea':media=next((n for n in p.nodes if n.a.get('data-gu-name')=='media'),None)
 img=next((n for n in descendants(media) if n.t=='img' and best_src(n,i['finalUrl'])),None) if media else None
 image=best_src(img,i['finalUrl']) if img else r.get('image','')
 if media:
  choices=[]
  for n in descendants(media):
   if n.t not in ['img','source']:continue
   src=n.a.get('srcset') or n.a.get('src','')
   for entry in src.split(', '):
    bits=entry.split()
    if not bits:continue
    u=urljoin(i['finalUrl'],bits[0]);q=parse_qs(urlsplit(u).query);w=int(q.get('width',['0'])[0])*float(q.get('dpr',['1'])[0]);m=re.search(r'/(?:ws|standard)/(\d+)/',u)
    if m and not w:w=int(m.group(1))
    if bits[-1].endswith('w'):
     try:w=int(bits[-1][:-1])
     except ValueError:pass
    if u.startswith('https://'):choices.append((w,u))
  adequate=[x for x in choices if x[0]>=900 and x[0]<=1800]
  if adequate:image=min(adequate)[1]
  elif choices:image=max(choices)[1]
 caption='';credit=''
 if media:
  captions=[norm(n.text()) for n in descendants(media) if n.t=='figcaption'];caption=captions[0] if captions else ''
  if i['group']=='bbc':credit=next((norm(n.p.text()) for n in descendants(media) if n.t=='span' and norm(n.text()).startswith('Fuente de la imagen') and n.p and len(norm(n.p.text()))<250), '')
  if i['group']=='chelsea':credit=caption.split('Photograph:',1)[-1].strip() if 'Photograph:' in caption else caption.split('Composite:',1)[-1].strip() if 'Composite:' in caption else ''
 if i['group']=='comercio':
  candidates=[n for n in p.nodes if n.t=='img' and r.get('image','').split('?')[0] in best_src(n,i['finalUrl']).split('?')[0] and r.get('image','')]
  if candidates:
   n=candidates[0];img=n
   if n.p:caption=norm(n.p.text())
  credit=next((norm(n.text()) for n in p.nodes if 'caption' in n.a.get('class','').lower() and ('Foto' in n.text() or 'Crédito' in n.text())), '')
 live=('/live/' in urlsplit(i['finalUrl']).path)
 missing=[b for b in blocks if words(b) not in cn]
 item={k:i[k] for k in ['id','group','title','url','finalUrl','httpStatus','published','downloadSHA256','downloadedAt']}
 item.update({'readabilityChars':len(readtext),'feedChars':len(feedtext),'referenceBlocks':len(blocks),'readabilityMatchedBlocks':len(rm),'rssMatchedBlocks':len(fm),'adapterMatchedBlocks':len(am),'selectedMethod':selected,'selectedMatchedBlocks':len(matched),'selectedChars':len(chosen),'firstBlockMatches':bool(blocks and words(blocks[0]) in cn),'lastBlockMatches':bool(blocks and words(blocks[-1]) in cn),'missingBlocksCount':len(missing),'isLive':live,'imageUrl':image,'imageOrigin':'article-figure' if img and media else 'metadata-og','caption':caption,'credit':credit,'imageAlt':img.a.get('alt','') if img else '', 'extractorError':r.get('error','')})
 (root/(i['id']+'.selected.txt')).write_text(chosen)
 (root/(i['id']+'.missing.txt')).write_text('\n\n'.join(missing))
 report.append(item)
 print(i['id'],selected,'blocks',str(len(matched))+'/'+str(len(blocks)),'rss',len(fm),'readability',len(rm),'live',live,'image',bool(image),'caption',bool(caption),'credit',bool(credit))
json.dump(report,open(root/'assessment.json','w'),indent=2,ensure_ascii=False)
