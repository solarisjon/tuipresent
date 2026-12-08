import zipfile, re, sys, json
import xml.etree.ElementTree as ET
NS={'a':'http://schemas.openxmlformats.org/drawingml/2006/main','p':'http://schemas.openxmlformats.org/presentationml/2006/main','r':'http://schemas.openxmlformats.org/officeDocument/2006/relationships'}
A='{%s}'%NS['a']; P='{%s}'%NS['p']
EMU=12700.0
def q(t): return t.replace('a:',A).replace('p:',P)

def load(path):
    z=zipfile.ZipFile(path)
    pres=ET.fromstring(z.read('ppt/presentation.xml'))
    sz=pres.find('p:sldSz',NS); W=int(sz.get('cx'))/EMU; H=int(sz.get('cy'))/EMU
    rels=ET.fromstring(z.read('ppt/_rels/presentation.xml.rels'))
    rmap={r.get('Id'):r.get('Target') for r in rels}
    slides=[]
    for sid in pres.find('p:sldIdLst',NS):
        rid=sid.get('{%s}id'%NS['r']); tgt=rmap[rid]
        slides.append('ppt/'+tgt if not tgt.startswith('/') else tgt[1:])
    return z,W,H,slides

def para_text(p):
    """returns text, list of run texts (breaks marked), and first run props"""
    parts=[]; runs=[]
    for c in p:
        if c.tag==A+'r':
            t=c.find('a:t',NS); txt=(t.text or '') if t is not None else ''
            rpr=c.find('a:rPr',NS)
            runs.append(dict(text=txt, sz=int(rpr.get('sz'))/100 if rpr is not None and rpr.get('sz') else None,
                             b=(rpr.get('b')=='1') if rpr is not None else False,
                             color=color(rpr)))
            parts.append(txt)
        elif c.tag==A+'br':
            parts.append('\n'); runs.append(dict(text='\n',br=True,sz=None,b=False,color=None))
        elif c.tag==A+'fld':
            t=c.find('a:t',NS); parts.append((t.text or '') if t is not None else '')
    ppr=p.find('a:pPr',NS)
    bullet=None
    if ppr is not None:
        if ppr.find('a:buChar',NS) is not None: bullet=ppr.find('a:buChar',NS).get('char')
        elif ppr.find('a:buAutoNum',NS) is not None: bullet='#'
    end=p.find('a:endParaRPr',NS)
    return ''.join(parts), runs, bullet, (ppr.get('algn') if ppr is not None else None), (ppr.get('lvl') if ppr is not None else None)

def color(rpr):
    if rpr is None: return None
    sf=rpr.find('a:solidFill',NS)
    if sf is None: return None
    c=sf[0]
    return c.get('val')

def walk(node, xf, out, order):
    """xf=(sx,sy,tx,ty): child coords -> slide EMU : X = tx + sx*x"""
    for ch in node:
        if ch.tag==P+'sp' or ch.tag==P+'pic' or ch.tag==P+'graphicFrame' or ch.tag==P+'cxnSp':
            sppr=ch.find('p:spPr',NS)
            if ch.tag==P+'graphicFrame': x=ch.find('p:xfrm',NS)
            else: x=sppr.find('a:xfrm',NS) if sppr is not None else None
            if x is not None and x.find('a:off',NS) is not None:
                ox=int(x.find('a:off',NS).get('x')); oy=int(x.find('a:off',NS).get('y'))
                ex=int(x.find('a:ext',NS).get('cx')); ey=int(x.find('a:ext',NS).get('cy'))
                sx,sy,tx,ty=xf
                X=tx+sx*ox; Y=ty+sy*oy; Wd=sx*ex; Ht=sy*ey
            else: X=Y=Wd=Ht=None
            nv=ch.find('.//p:cNvPr',NS)
            ph=ch.find('.//p:nvPr/p:ph',NS)
            geom=sppr.find('a:prstGeom',NS) if sppr is not None else None
            fill='none'
            if sppr is not None:
                if sppr.find('a:solidFill',NS) is not None: fill='solid:'+str(sppr.find('a:solidFill',NS)[0].get('val'))
                elif sppr.find('a:gradFill',NS) is not None: fill='grad'
                elif sppr.find('a:blipFill',NS) is not None: fill='blip'
            d=dict(order=order[0], kind=ch.tag.split('}')[1], id=nv.get('id') if nv is not None else None, name=nv.get('name') if nv is not None else None,
                   x=X/EMU if X is not None else None, y=Y/EMU if Y is not None else None, w=Wd/EMU if Wd is not None else None, h=Ht/EMU if Ht is not None else None,
                   ph=ph.attrib if ph is not None else None, geom=geom.get('prst') if geom is not None else None, fill=fill, paras=[])
            order[0]+=1
            tb=ch.find('p:txBody',NS)
            if tb is not None:
                bp=tb.find('a:bodyPr',NS)
                d['anchor']=bp.get('anchor') if bp is not None else None
                for p in tb.findall('a:p',NS):
                    txt,runs,bul,algn,lvl=para_text(p)
                    szs=[r['sz'] for r in runs if r.get('sz') and r['text'].strip()]
                    end=p.find('a:endParaRPr',NS)
                    sz=max(szs) if szs else (int(end.get('sz'))/100 if end is not None and end.get('sz') else None)
                    d['paras'].append(dict(text=txt, runs=[r for r in runs], nruns=len([r for r in runs if not r.get('br')]), nbr=len([r for r in runs if r.get('br')]),
                                           sz=sz, bold=any(r['b'] for r in runs if r['text'].strip()), color=next((r['color'] for r in runs if r['text'].strip() and r['color']),None),
                                           bullet=bul, algn=algn, lvl=lvl))
            if d['kind']=='pic':
                pass
            out.append(d)
        elif ch.tag==P+'grpSp':
            gx=ch.find('p:grpSpPr/a:xfrm',NS)
            ox=int(gx.find('a:off',NS).get('x')); oy=int(gx.find('a:off',NS).get('y'))
            ex=int(gx.find('a:ext',NS).get('cx')); ey=int(gx.find('a:ext',NS).get('cy'))
            cox=int(gx.find('a:chOff',NS).get('x')); coy=int(gx.find('a:chOff',NS).get('y'))
            cex=int(gx.find('a:chExt',NS).get('cx')); cey=int(gx.find('a:chExt',NS).get('cy'))
            gsx=ex/cex if cex else 1; gsy=ey/cey if cey else 1
            psx,psy,ptx,pty=xf
            # child c -> group g: ox + gsx*(c-cox) ; then -> slide: ptx+psx*g
            nsx=psx*gsx; nsy=psy*gsy
            ntx=ptx+psx*(ox-gsx*cox); nty=pty+psy*(oy-gsy*coy)
            walk(ch,(nsx,nsy,ntx,nty),out,order)

def notes_for(z, slide_path):
    rp=slide_path.replace('slides/','slides/_rels/')+'.rels'
    try: rels=ET.fromstring(z.read(rp))
    except KeyError: return None
    for r in rels:
        if r.get('Type').endswith('/notesSlide'):
            tgt=r.get('Target'); import posixpath
            np_=posixpath.normpath(posixpath.join('ppt/slides',tgt))
            n=ET.fromstring(z.read(np_))
            texts=[]
            for sp in n.iter(P+'sp'):
                ph=sp.find('.//p:nvPr/p:ph',NS)
                if ph is not None and ph.get('type')=='body':
                    for p in sp.findall('.//a:p',NS):
                        texts.append(para_text(p)[0])
            return '\n'.join(texts)
    return None

def extract(path):
    z,W,H,slides=load(path)
    res=[]
    for sp in slides:
        root=ET.fromstring(z.read(sp))
        tree=root.find('p:cSld/p:spTree',NS)
        out=[]; walk(tree,(1,1,0,0),out,[0])
        bg=root.find('p:cSld/p:bg//a:srgbClr',NS)
        res.append(dict(path=sp, shapes=out, notes=notes_for(z,sp), bg=bg.get('val') if bg is not None else None))
    return W,H,res

if __name__=='__main__':
    W,H,res=extract(sys.argv[1] if len(sys.argv)>1 else '/tmp/pptx-validate/sample/keynote.pptx')
    print('slide size pt: %.0f x %.0f'%(W,H))
    for i,s in enumerate(res,1):
        print('\n=== slide %d bg=%s  (%d shapes) ==='%(i,s['bg'],len(s['shapes'])))
        for d in s['shapes']:
            if not d['paras'] or not any(p['text'].strip() for p in d['paras']):
                print('  [#%02d %-5s %-9s %-9s x=%7.1f y=%7.1f w=%7.1f h=%7.1f]'%(d['order'],d['kind'],d['geom'],d['fill'][:9],d['x'] or 0,d['y'] or 0,d['w'] or 0,d['h'] or 0)); continue
            print('  #%02d %s %s x=%.1f y=%.1f w=%.1f h=%.1f anchor=%s ph=%s'%(d['order'],d['kind'],d['name'],d['x'],d['y'],d['w'],d['h'],d.get('anchor'),d['ph']))
            for p in d['paras']:
                print('      sz=%s b=%s col=%s algn=%s bu=%s runs=%d br=%d | %r'%(p['sz'],p['bold'],p['color'],p['algn'],p['bullet'],p['nruns'],p['nbr'],p['text']))
        print('  NOTES:',repr(s['notes']))
