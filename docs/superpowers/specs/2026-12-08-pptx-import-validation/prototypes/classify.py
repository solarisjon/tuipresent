import re, sys, copy
sys.path.insert(0,'/tmp/pptx-validate/heuristics')
from extract import extract

# ---- thresholds (all RELATIVE: W,H = slide size; T = title font size; fractions) ----
DEF=dict(
 eyebrow_max_ratio=0.5,   # eyebrow sz <= 0.5*T
 eyebrow_gap=1.0,         # title.top - eyebrow.bottom in [-0.1T, 1.0T]
 eyebrow_dx=0.10,         # |eyebrow.left - title.left| <= 0.10W
 sub_max_ratio=0.75,      # subtitle sz <= 0.75 T
 sub_gap=0.6,             # sub.top - title.bottom in [-0.1T, 0.6T]
 xtol=0.01,               # same column if |d key-x| <= 0.01W
 same_sz=0.05,            # font sizes equal within 5%
 glyph_min=0.10,          # quote glyph sz >= 0.10 H
 marker_max=0.045,        # bullet marker side <= 0.045 H
 marker_gap=0.03,         # marker->text gap <= 0.03 W
 centred_top=0.20,        # first text top >= 0.20H -> vertically centred slide
 card_max_area=0.35,      # card rect area <= 0.35 slide area
 row_dy=0.25,             # same row if |d top| <= 0.25*sz
)
NUMRE=re.compile(r'^[\s$€£+\-–~≈]*\d[\d.,]*\s*(%|x|×|k|m|b|hrs?|h|min|days?|weeks?)?\s*\+?$',re.I)
GLYPHS='“"‘«„'
def letters(s): return [c for c in s if c.isalpha()]
def is_caps(s):
    l=letters(s); return len(l)>=3 and all(c.isupper() for c in l)
def is_num(s): return bool(NUMRE.match(s.strip()))
def sim(a,b,tol): return abs(a-b)<=tol*max(a,b)

def items_of(slide, W, H):
    its=[]
    for sh in slide['shapes']:
        if not sh['paras']: continue
        for pi,p in enumerate(sh['paras']):
            t=p['text'].strip()
            if not t: continue
            if sh['x'] is None: continue
            cx=sh['x']+sh['w']/2; cy=sh['y']+sh['h']/2
            if not(0<=cx<=W and 0<=cy<=H): continue          # R0: off-slide
            its.append(dict(text=t,sz=p['sz'] or 18,algn=p['algn'] or 'l',x=sh['x'],y=sh['y'],w=sh['w'],h=sh['h'],order=sh['order'],pi=pi,
                            key=(sh['x']+sh['w']/2) if (p['algn']=='ctr') else sh['x'], role=None, runs=p['nruns'],br=p['nbr']))
    return its

def samecol(a,b,th,W):
    t=th['xtol']*W
    return abs(a['x']-b['x'])<=t or abs((a['x']+a['w']/2)-(b['x']+b['w']/2))<=t

def classify(slide, W, H, idx, n, th=DEF):
    its=items_of(slide,W,H); res=dict(quote=None,title=None,eyebrow=None,sub=None,groups=[],bullets=[],body=[],rows=[],centred=False,warn=[])
    unclaimed=lambda: [i for i in its if i['role'] is None]
    # R7 quote: single opening-quote glyph, huge
    for g in its:
        if g['text'] in GLYPHS and g['sz']>=th['glyph_min']*H:
            below=[i for i in its if i is not g and i['y']>=g['y'] and letters(i['text']) and i['x']<=g['x']+0.05*W+ (g['w']) ]
            below.sort(key=lambda i:(i['y'],i['x']))
            if below:
                q=max(below[:1],key=lambda i:i['sz']); g['role']='glyph'; q['role']='quote'
                attr=[i for i in below if i is not q and i['y']>q['y']]
                for a in attr: a['role']='attr'
                res['quote']=(q['text'],[a['text'] for a in attr])
    # R1 title: largest letter-containing, non-numeric item; ties -> topmost; unique size class guard
    c=[i for i in unclaimed() if letters(i['text']) and not is_num(i['text'])]
    title=None
    if c:
        m=max(i['sz'] for i in c)
        top=[i for i in c if sim(i['sz'],m,th['same_sz'])]
        if len(top)==1 or all(i['order']==top[0]['order'] for i in top): title=min(top,key=lambda i:(i['y'],i['x']))
        else: res['warn'].append('title tie: %d items at %.1fpt'%(len(top),m))
    if title:
        title['role']='title'; T=title['sz']; res['title']=title['text']
        # R2 eyebrow
        e=[i for i in unclaimed() if is_caps(i['text']) and i['sz']<=th['eyebrow_max_ratio']*T and ((-0.1*T<=title['y']-(i['y']+i['h'])<=th['eyebrow_gap']*T) if not th.get('tt') else (0<title['y']-i['y']<=th.get('tt_eb',1.5)*T)) and abs(i['x']-title['x'])<=th['eyebrow_dx']*W]
        if e:
            e=max(e,key=lambda i:i['y']); e['role']='eyebrow'; res['eyebrow']=e['text']
        # R3 subtitle: nearest item under title, small, and NOT part of a stack of >=2 same-size items at same key-x
        s=[i for i in unclaimed() if i['sz']<=th['sub_max_ratio']*T and -0.1*T<=i['y']-(title['y']+title['h'])<=th['sub_gap']*T
           and (abs(i['x']-title['x'])<=th['eyebrow_dx']*W or abs(i['key']-(title['x']+title['w']/2))<=0.03*W)]
        if s:
            s=min(s,key=lambda i:i['y'])
            stack=[i for i in unclaimed() if i is not s and sim(i['sz'],s['sz'],th['same_sz']) and samecol(i,s,th,W)]
            if not stack: s['role']='sub'; res['sub']=s['text']
    # centred slide
    allt=[i for i in its]
    if allt: res['centred']=min(i['y'] for i in allt)>=th['centred_top']*H
    rest=sorted(unclaimed(),key=lambda i:(i['order']))
    # R4 cards: filled rect (no text) containing >=2 unclaimed text items' centres
    rects=[sh for sh in slide['shapes'] if not sh['paras'] and sh['geom'] in('rect','roundRect') and sh['fill'].startswith('solid') and sh['w']*sh['h']<=th['card_max_area']*W*H and sh['w']>0.04*W and sh['h']>0.04*H]
    cards=[]
    for r in rects:
        inside=[i for i in rest if r['x']<=i['x']+i['w']/2<=r['x']+r['w'] and r['y']<=i['y']+i['h']/2<=r['y']+r['h']]
        if len(inside)>=2: cards.append(inside)
    if len(cards)>=2:
        res['groups']=[('card',[[i['text'] for i in sorted(cd,key=lambda i:(round(i['y']/ (0.25*i['sz'])),i['x']))] for cd in cards])]
        for cd in cards:
            for i in cd: i['role']='card'
    else:
        # R5 column groups: cluster by key-x; all clusters must share a size-template
        cl=[]
        for i in sorted(rest,key=lambda i:i['x']+i['w']/2):
            for c_ in cl:
                if samecol(c_[0],i,th,W): c_.append(i); break
            else: cl.append([i])
        cl=[sorted(c_,key=lambda i:i['y']) for c_ in cl]
        tmpl=lambda c_:[round(i['sz']) for i in c_]
        if len(cl)>=2 and len(cl)<=5 and all(tmpl(c_)==tmpl(cl[0]) for c_ in cl) and len(set(i['y'] for i in rest))<len(rest)+0:
            kind='stat' if is_num(cl[0][0]['text']) else 'columns'
            res['groups']=[(kind,[[i['text'] for i in c_] for c_ in cl])]
            for c_ in cl:
                for i in c_: i['role']='col'
    # R6 bullets: >=2 same-size stacked items each with a small filled marker immediately left
    marks=[sh for sh in slide['shapes'] if not sh['paras'] and sh['w'] and sh['w']<=th['marker_max']*H and sh['h']<=th['marker_max']*H and sh['fill']!='none']
    cand=[]
    for i in unclaimed():
        for m in marks:
            if 0<=i['x']-(m['x']+m['w'])<=th['marker_gap']*W and m['y']-0.5*i['sz']<=i['y']+0.5*i['sz']<=m['y']+m['h']+1.0*i['sz']:
                cand.append(i); break
    if len(cand)>=2 and len(set(round(i['sz']) for i in cand))==1:
        for i in cand: i['role']='bullet'; res['bullets'].append(i['text'])
    # R9 rows & leftover body (reading order = spTree order)
    left=sorted(unclaimed(),key=lambda i:i['order'])
    lines=[]
    for i in left:
        if lines and abs(lines[-1][-1]['y']-i['y'])<=th['row_dy']*i['sz'] and i['x']>lines[-1][-1]['x']: lines[-1].append(i)
        else: lines.append([i])
    res['body']=[' | '.join(i['text'] for i in l) for l in lines]
    return res

if __name__=='__main__':
    W,H,slides=extract('/tmp/pptx-validate/sample/keynote.pptx')
    for k,s in enumerate(slides,1):
        r=classify(s,W,H,k,len(slides))
        print('--- slide',k); 
        for key,v in r.items(): 
            if v not in (None,[],False): print('  %-8s %s'%(key,v))
