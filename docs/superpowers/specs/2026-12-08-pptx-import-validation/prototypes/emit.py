import sys
sys.path.insert(0,'.')
from extract import extract
from classify import classify, DEF
W,H,sl=extract('/tmp/pptx-validate/sample/keynote.pptx')
out=['---\ntheme: dark\n---\n']
for k,s in enumerate(sl,1):
    r=classify(s,W,H,k,len(sl),DEF); L=[]
    if r['centred']: L.append('<!-- jump_to_middle -->\n')
    if r['title']: L.append(r['title']+'\n'+'='*max(3,len(r['title']))+'\n')
    if r['sub']: L.append('<!-- subtitle: %s -->\n'%r['sub'])
    if r['eyebrow']: L.append('**%s**\n'%r['eyebrow'])
    if r['quote']:
        q,a=r['quote']; L.append('> %s\n>\n> — %s\n'%(q,', '.join(a)))
    for kind,cols in r['groups']:
        if kind=='card':   # 2x2 grid -> 2 columns, cards in row-major order
            n=2; L.append('<!-- column_layout: [%s] -->\n'%', '.join(['1']*n))
            for c in range(n):
                L.append('<!-- column: %d -->\n'%c)
                for cd in cols[c::n]: L.append('**%s** %s\n\n%s\n'%(cd[0],cd[1],cd[2]))
        else:
            L.append('<!-- column_layout: [%s] -->\n'%', '.join(['1']*len(cols)))
            for c,cd in enumerate(cols):
                L.append('<!-- column: %d -->\n'%c); L.append('**%s**\n\n%s\n'%(cd[0],' '.join(cd[1:])))
    if r['bullets']: L.append('\n'.join('- '+b for b in r['bullets'])+'\n')
    for b in r['body']: L.append(b.replace(' | ',' · ')+'\n')
    if s['notes']: L.append('<!-- speaker_note: %s -->\n'%s['notes'].replace('\n',' '))
    out.append('\n'.join(L)); 
    if k<len(sl): out.append('<!-- end_slide -->\n')
open('out.md','w').write('\n'.join(out))
