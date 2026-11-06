from html.parser import HTMLParser
from pathlib import Path
import re
class N:
 def __init__(self,t='',a=(),p=None):self.t=t;self.a=dict(a);self.p=p;self.c=[]
 def text(self):return ' '.join(x if isinstance(x,str) else x.text() for x in self.c if isinstance(x,str) or x.t not in ['script','style','noscript','svg'])
class P(HTMLParser):
 def __init__(self,s):super().__init__();self.root=N();self.n=self.root;self.nodes=[];self.feed(s)
 def handle_starttag(self,t,a):
  x=N(t,a,self.n);self.n.c.append(x);self.nodes.append(x)
  if t not in ['meta','link','img','input','br','hr','source','wbr','area','base','embed','param','track','col']:self.n=x
 def handle_endtag(self,t):
  n=self.n
  while n.p is not None:
   if n.t==t:self.n=n.p;break
   n=n.p
 def handle_data(self,s):self.n.c.append(s)
def norm(t):return ' '.join(t.split())
