"""Throwaway helpers: hand-written OOXML parts mimicking what PowerPoint writes. stdlib only."""
import struct, zlib, zipfile, hashlib
from xml.sax.saxutils import escape

NS = ('xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" '
      'xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" '
      'xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"')
HDR = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>\n'
RT = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships/'
CT = 'application/vnd.openxmlformats-officedocument.'
GRP = ('<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>'
       '<a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>')


def rels(items):
    """items: (rid, type_suffix_or_full, target, external)"""
    out = [HDR, '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">']
    for rid, typ, tgt, ext in items:
        t = typ if typ.startswith('http') else RT + typ
        out.append(f'<Relationship Id="{rid}" Type="{t}" Target="{escape(tgt)}"' + (' TargetMode="External"' if ext else '') + '/>')
    out.append('</Relationships>')
    return ''.join(out)


def png(w=8, h=8, rgb=(200, 60, 60)):
    raw = b''.join(b'\x00' + bytes(rgb) * w for _ in range(h))
    def chunk(t, d):
        c = struct.pack('>I', len(d)) + t + d
        return c + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    return (b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0))
            + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b''))


def emf():
    """Minimal valid EMF: EMR_HEADER (88 bytes) + EMR_EOF (20 bytes)."""
    hdr = struct.pack('<II4i4iIIIIHHIII2i2i', 1, 88, 0, 0, 99, 99, 0, 0, 2646, 2646,
                      0x464D4520, 0x10000, 108, 2, 1, 0, 0, 0, 0, 1024, 768, 320, 240)
    assert len(hdr) == 88
    return hdr + struct.pack('<IIIII', 14, 20, 0, 16, 20)


# ---------- theme / master / layouts ----------
def theme(name='Office Theme'):
    clr = ''.join(f'<a:{n}><a:srgbClr val="{v}"/></a:{n}>' for n, v in [
        ('dk2', '44546A'), ('lt2', 'E7E6E6'), ('accent1', '4472C4'), ('accent2', 'ED7D31'), ('accent3', 'A5A5A5'),
        ('accent4', 'FFC000'), ('accent5', '5B9BD5'), ('accent6', '70AD47'), ('hlink', '0563C1'), ('folHlink', '954F72')])
    fill = '<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>'
    ln = '<a:ln w="9525" cap="flat" cmpd="sng" algn="ctr"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:prstDash val="solid"/></a:ln>'
    return (HDR + f'<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="{name}"><a:themeElements>'
            '<a:clrScheme name="Office"><a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1>'
            '<a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>' + clr + '</a:clrScheme>'
            '<a:fontScheme name="Office"><a:majorFont><a:latin typeface="Calibri Light"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>'
            '<a:minorFont><a:latin typeface="Calibri"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont></a:fontScheme>'
            '<a:fmtScheme name="Office"><a:fillStyleLst>' + fill * 3 + '</a:fillStyleLst><a:lnStyleLst>' + ln * 3 +
            '</a:lnStyleLst><a:effectStyleLst>' + '<a:effectStyle><a:effectLst/></a:effectStyle>' * 3 +
            '</a:effectStyleLst><a:bgFillStyleLst>' + fill * 3 + '</a:bgFillStyleLst></a:fmtScheme></a:themeElements></a:theme>')


def ph_sp(id_, name, ph, xfrm=None, body='', lst='', geom=True, cnv_extra=''):
    sppr = '<p:spPr/>' if not xfrm else (f'<p:spPr><a:xfrm><a:off x="{xfrm[0]}" y="{xfrm[1]}"/><a:ext cx="{xfrm[2]}" cy="{xfrm[3]}"/></a:xfrm>'
                                         + ('<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>' if geom else '') + '</p:spPr>')
    return (f'<p:sp><p:nvSpPr><p:cNvPr id="{id_}" name="{name}"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr>'
            f'<p:nvPr><p:ph {ph}/></p:nvPr></p:nvSpPr>{sppr}<p:txBody><a:bodyPr/><a:lstStyle>{lst}</a:lstStyle>{body}</p:txBody></p:sp>')


def lvl_style(n, marL, indent, sz, bullet=True):
    bu = '<a:buFont typeface="Arial"/><a:buChar char="&#8226;"/>' if bullet else '<a:buNone/>'
    return (f'<a:lvl{n}pPr marL="{marL}" indent="{indent}" algn="l" defTabSz="914400" rtl="0" eaLnBrk="1" latinLnBrk="0" hangingPunct="1">'
            f'<a:lnSpc><a:spcPct val="90000"/></a:lnSpc><a:spcBef><a:spcPts val="1000"/></a:spcBef>{bu}'
            f'<a:defRPr sz="{sz}" kern="1200"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:latin typeface="+mn-lt"/><a:ea typeface="+mn-ea"/><a:cs typeface="+mn-cs"/></a:defRPr></a:lvl{n}pPr>')


FOOT = lambda base: (
    ph_sp(base, 'Date Placeholder', 'type="dt" sz="half" idx="10"', (838200, 6356350, 2743200, 365125),
          '<a:p><a:endParaRPr lang="en-US"/></a:p>') +
    ph_sp(base + 1, 'Footer Placeholder', 'type="ftr" sz="quarter" idx="11"', (4038600, 6356350, 4114800, 365125),
          '<a:p><a:endParaRPr lang="en-US"/></a:p>') +
    ph_sp(base + 2, 'Slide Number Placeholder', 'type="sldNum" sz="quarter" idx="12"', (8610600, 6356350, 2743200, 365125),
          '<a:p><a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="slidenum"><a:rPr lang="en-US"/><a:t>&#8249;#&#8250;</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p>'))
EMPTYP = '<a:p><a:endParaRPr lang="en-US"/></a:p>'
CLICK = lambda t: f'<a:p><a:r><a:rPr lang="en-US"/><a:t>{t}</a:t></a:r><a:endParaRPr lang="en-US"/></a:p>'


def master(n_layouts):
    sp = (ph_sp(2, 'Title Placeholder 1', 'type="title"', (838200, 365125, 10515600, 1325563), CLICK('Click to edit Master title style')) +
          ph_sp(3, 'Text Placeholder 2', 'type="body" idx="1"', (838200, 1825625, 10515600, 4351338),
                CLICK('Click to edit Master text styles')) + FOOT(4))
    body = ''.join(lvl_style(i + 1, 228600 + 457200 * i, -228600, 2800 if i == 0 else 2400 - 200 * min(i, 3)) for i in range(9))
    ids = ''.join(f'<p:sldLayoutId id="{2147483649 + i}" r:id="rId{i + 1}"/>' for i in range(n_layouts))
    return (HDR + f'<p:sldMaster {NS}><p:cSld><p:bg><p:bgRef idx="1001"><a:schemeClr val="bg1"/></p:bgRef></p:bg><p:spTree>{GRP}{sp}</p:spTree></p:cSld>'
            '<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" '
            'accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>'
            f'<p:sldLayoutIdLst>{ids}</p:sldLayoutIdLst><p:txStyles>'
            '<p:titleStyle><a:lvl1pPr algn="l" defTabSz="914400" rtl="0" eaLnBrk="1" latinLnBrk="0" hangingPunct="1"><a:lnSpc><a:spcPct val="90000"/></a:lnSpc>'
            '<a:spcBef><a:spcPct val="0"/></a:spcBef><a:buNone/><a:defRPr sz="4400" kern="1200"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill>'
            '<a:latin typeface="+mj-lt"/><a:ea typeface="+mj-ea"/><a:cs typeface="+mj-cs"/></a:defRPr></a:lvl1pPr></p:titleStyle>'
            f'<p:bodyStyle>{body}</p:bodyStyle><p:otherStyle><a:defPPr><a:defRPr lang="en-US"/></a:defPPr>'
            '<a:lvl1pPr marL="0" algn="l" defTabSz="914400" rtl="0" eaLnBrk="1" latinLnBrk="0" hangingPunct="1"><a:defRPr sz="1800" kern="1200">'
            '<a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:latin typeface="+mn-lt"/><a:ea typeface="+mn-ea"/><a:cs typeface="+mn-cs"/></a:defRPr></a:lvl1pPr>'
            '</p:otherStyle></p:txStyles></p:sldMaster>')


def layout(kind):
    """kind: title | obj | secHead | twoObj | titleOnly. Title font size lives ONLY here (ctrTitle 60pt) or in the master (44pt)."""
    names = {'title': 'Title Slide', 'obj': 'Title and Content', 'secHead': 'Section Header', 'twoObj': 'Two Content', 'titleOnly': 'Title Only'}
    if kind == 'title':
        sp = (ph_sp(2, 'Title 1', 'type="ctrTitle"', (1524000, 1122363, 9144000, 2387600), CLICK('Click to edit Master title style'),
                    '<a:lvl1pPr algn="ctr"><a:defRPr sz="6000"/></a:lvl1pPr>') +
              ph_sp(3, 'Subtitle 2', 'type="subTitle" idx="1"', (1524000, 3602038, 9144000, 1655762), CLICK('Click to edit Master subtitle style'),
                    '<a:lvl1pPr marL="0" indent="0" algn="ctr"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>'))
    elif kind == 'obj':
        sp = (ph_sp(2, 'Title 1', 'type="title"', None, CLICK('Click to edit Master title style')) +
              ph_sp(3, 'Content Placeholder 2', 'idx="1"', None, CLICK('Click to edit Master text styles')))
    elif kind == 'secHead':
        sp = (ph_sp(2, 'Title 1', 'type="title"', (831850, 1709738, 10515600, 2852737), CLICK('Click to edit Master title style'),
                    '<a:lvl1pPr><a:defRPr sz="6000"/></a:lvl1pPr>') +
              ph_sp(3, 'Text Placeholder 2', 'type="body" sz="quarter" idx="1"', (831850, 4589463, 10515600, 1500187),
                    CLICK('Click to edit Master text styles'), '<a:lvl1pPr marL="0" indent="0"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>'))
    elif kind == 'twoObj':
        sp = (ph_sp(2, 'Title 1', 'type="title"', None, CLICK('Click to edit Master title style')) +
              ph_sp(3, 'Content Placeholder 2', 'sz="half" idx="1"', (838200, 1825625, 5181600, 4351338), CLICK('Click to edit Master text styles'),
                    '<a:lvl1pPr><a:defRPr sz="2800"/></a:lvl1pPr>') +
              ph_sp(4, 'Content Placeholder 3', 'sz="half" idx="2"', (6172200, 1825625, 5181600, 4351338), CLICK('Click to edit Master text styles'),
                    '<a:lvl1pPr><a:defRPr sz="2800"/></a:lvl1pPr>'))
    else:
        sp = ph_sp(2, 'Title 1', 'type="title"', None, CLICK('Click to edit Master title style'))
    sp += FOOT(10)
    return (HDR + f'<p:sldLayout {NS} type="{kind}" preserve="1"><p:cSld name="{names[kind]}"><p:spTree>{GRP}{sp}</p:spTree></p:cSld>'
            '<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>')


def notes_master():
    def sp(i, name, ph, xf, body):
        return ph_sp(i, name, ph, xf, body)
    s = (sp(2, 'Slide Image Placeholder 1', 'type="sldImg" idx="2"', (685800, 1143000, 5486400, 3086100), '').replace(
        '<p:txBody><a:bodyPr/><a:lstStyle></a:lstStyle></p:txBody>', '') +
         sp(3, 'Notes Placeholder 2', 'type="body" sz="quarter" idx="3"', (685800, 4400550, 5486400, 3600450), CLICK('Click to edit Master text styles')) +
         sp(4, 'Slide Number Placeholder 3', 'type="sldNum" sz="quarter" idx="5"', (3884613, 8685213, 2971800, 458787),
            '<a:p><a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="slidenum"><a:rPr lang="en-US"/><a:t>&#8249;#&#8250;</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p>'))
    return (HDR + f'<p:notesMaster {NS}><p:cSld><p:bg><p:bgRef idx="1001"><a:schemeClr val="bg1"/></p:bgRef></p:bg><p:spTree>{GRP}{s}</p:spTree></p:cSld>'
            '<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" '
            'accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>'
            '<p:notesStyle><a:lvl1pPr marL="0" algn="l" defTabSz="914400" rtl="0" eaLnBrk="1" latinLnBrk="0" hangingPunct="1"><a:defRPr sz="1200" kern="1200">'
            '<a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:latin typeface="+mn-lt"/><a:ea typeface="+mn-ea"/><a:cs typeface="+mn-cs"/></a:defRPr></a:lvl1pPr></p:notesStyle></p:notesMaster>')


def notes_slide(paras):
    body = ''.join(f'<a:p><a:r><a:rPr lang="en-US" dirty="0"/><a:t>{escape(t)}</a:t></a:r></a:p>' if t else '<a:p><a:endParaRPr lang="en-US"/></a:p>' for t in paras)
    s = ('<p:sp><p:nvSpPr><p:cNvPr id="2" name="Slide Image Placeholder 1"/><p:cNvSpPr><a:spLocks noGrp="1" noRot="1" noChangeAspect="1"/></p:cNvSpPr>'
         '<p:nvPr><p:ph type="sldImg"/></p:nvPr></p:nvSpPr><p:spPr/></p:sp>'
         '<p:sp><p:nvSpPr><p:cNvPr id="3" name="Notes Placeholder 2"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="body" idx="1"/></p:nvPr></p:nvSpPr>'
         f'<p:spPr/><p:txBody><a:bodyPr/><a:lstStyle/>{body}</p:txBody></p:sp>'
         '<p:sp><p:nvSpPr><p:cNvPr id="4" name="Slide Number Placeholder 3"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="sldNum" sz="quarter" idx="5"/></p:nvPr></p:nvSpPr>'
         '<p:spPr/><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="slidenum"><a:rPr lang="en-US"/><a:t>1</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p></p:txBody></p:sp>')
    return HDR + f'<p:notes {NS}><p:cSld><p:spTree>{GRP}{s}</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:notes>'


def slide_xml(shapes, show=None):
    sh = f' show="{show}"' if show is not None else ''
    return HDR + f'<p:sld {NS}{sh}><p:cSld><p:spTree>{GRP}{shapes}</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>'


LAYOUT_ORDER = ['title', 'obj', 'secHead', 'twoObj', 'titleOnly']


def build(path, slides, media=None, title='Fixture', creator='Jane Doe'):
    """slides: list in PRESENTATION order of dict(file=int, layout=kind, xml=str, rels=[(rid,type,target,ext)], notes=(int,[paras])|None, show=None).
    File numbers may be shuffled to prove the converter follows sldIdLst, not filenames. Deterministic output."""
    media = media or {}
    parts = {}
    ct = [('/ppt/presentation.xml', CT + 'presentationml.presentation.main+xml'),
          ('/ppt/slideMasters/slideMaster1.xml', CT + 'presentationml.slideMaster+xml'),
          ('/ppt/notesMasters/notesMaster1.xml', CT + 'presentationml.notesMaster+xml'),
          ('/ppt/theme/theme1.xml', CT + 'theme+xml'), ('/ppt/theme/theme2.xml', CT + 'theme+xml'),
          ('/ppt/tableStyles.xml', CT + 'presentationml.tableStyles+xml'),
          ('/docProps/core.xml', 'application/vnd.openxmlformats-package.core-properties+xml'),
          ('/docProps/app.xml', CT + 'extended-properties+xml')]
    parts['_rels/.rels'] = rels([('rId1', 'officeDocument', 'ppt/presentation.xml', False),
                                 ('rId2', 'http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties', 'docProps/core.xml', False),
                                 ('rId3', RT + 'extended-properties', 'docProps/app.xml', False)])
    parts['docProps/core.xml'] = (HDR + '<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" '
                                  'xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">'
                                  f'<dc:title>{escape(title)}</dc:title><dc:creator>{escape(creator)}</dc:creator>'
                                  '<dcterms:created xsi:type="dcterms:W3CDTF">2024-01-01T00:00:00Z</dcterms:created>'
                                  '<dcterms:modified xsi:type="dcterms:W3CDTF">2024-01-01T00:00:00Z</dcterms:modified></cp:coreProperties>')
    parts['docProps/app.xml'] = (HDR + '<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties">'
                                 f'<Application>Microsoft Office PowerPoint</Application><Slides>{len(slides)}</Slides></Properties>')
    parts['ppt/theme/theme1.xml'] = theme()
    parts['ppt/theme/theme2.xml'] = theme('Office Theme')
    parts['ppt/tableStyles.xml'] = HDR + '<a:tblStyleLst xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" def="{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}"/>'
    parts['ppt/slideMasters/slideMaster1.xml'] = master(len(LAYOUT_ORDER))
    parts['ppt/slideMasters/_rels/slideMaster1.xml.rels'] = rels(
        [(f'rId{i + 1}', 'slideLayout', f'../slideLayouts/slideLayout{i + 1}.xml', False) for i in range(len(LAYOUT_ORDER))]
        + [(f'rId{len(LAYOUT_ORDER) + 1}', 'theme', '../theme/theme1.xml', False)])
    for i, k in enumerate(LAYOUT_ORDER):
        parts[f'ppt/slideLayouts/slideLayout{i + 1}.xml'] = layout(k)
        parts[f'ppt/slideLayouts/_rels/slideLayout{i + 1}.xml.rels'] = rels([('rId1', 'slideMaster', '../slideMasters/slideMaster1.xml', False)])
        ct.append((f'/ppt/slideLayouts/slideLayout{i + 1}.xml', CT + 'presentationml.slideLayout+xml'))
    parts['ppt/notesMasters/notesMaster1.xml'] = notes_master()
    parts['ppt/notesMasters/_rels/notesMaster1.xml.rels'] = rels([('rId1', 'theme', '../theme/theme2.xml', False)])
    prel = [('rId1', 'slideMaster', 'slideMasters/slideMaster1.xml', False), ('rId2', 'notesMaster', 'notesMasters/notesMaster1.xml', False),
            ('rId3', 'theme', 'theme/theme1.xml', False), ('rId4', 'tableStyles', 'tableStyles.xml', False)]
    ids = []
    for pos, s in enumerate(slides):
        rid = f'rId{10 + pos * 3}'               # deliberately not sequential
        prel.append((rid, 'slide', f'slides/slide{s["file"]}.xml', False))
        ids.append(f'<p:sldId id="{300 + pos * 7}" r:id="{rid}"/>')
        parts[f'ppt/slides/slide{s["file"]}.xml'] = s['xml']
        li = LAYOUT_ORDER.index(s['layout']) + 1
        srels = [('rId1', 'slideLayout', f'../slideLayouts/slideLayout{li}.xml', False)] + s.get('rels', [])
        if s.get('notes'):
            nn, paras = s['notes']
            parts[f'ppt/notesSlides/notesSlide{nn}.xml'] = notes_slide(paras)
            parts[f'ppt/notesSlides/_rels/notesSlide{nn}.xml.rels'] = rels(
                [('rId1', 'notesMaster', '../notesMasters/notesMaster1.xml', False), ('rId2', 'slide', f'../slides/slide{s["file"]}.xml', False)])
            srels.append(('rId99', 'notesSlide', f'../notesSlides/notesSlide{nn}.xml', False))
            ct.append((f'/ppt/notesSlides/notesSlide{nn}.xml', CT + 'presentationml.notesSlide+xml'))
        parts[f'ppt/slides/_rels/slide{s["file"]}.xml.rels'] = rels(srels)
        ct.append((f'/ppt/slides/slide{s["file"]}.xml', CT + 'presentationml.slide+xml'))
    parts['ppt/_rels/presentation.xml.rels'] = rels(prel)
    parts['ppt/presentation.xml'] = (HDR + f'<p:presentation {NS} saveSubsetFonts="1"><p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>'
                                     '<p:notesMasterIdLst><p:notesMasterId r:id="rId2"/></p:notesMasterIdLst>'
                                     f'<p:sldIdLst>{"".join(ids)}</p:sldIdLst><p:sldSz cx="12192000" cy="6858000"/><p:notesSz cx="6858000" cy="9144000"/>'
                                     '<p:defaultTextStyle><a:defPPr><a:defRPr lang="en-US"/></a:defPPr><a:lvl1pPr marL="0" algn="l" defTabSz="914400" rtl="0" eaLnBrk="1" latinLnBrk="0" hangingPunct="1">'
                                     '<a:defRPr sz="1800" kern="1200"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:latin typeface="+mn-lt"/><a:ea typeface="+mn-ea"/><a:cs typeface="+mn-cs"/></a:defRPr></a:lvl1pPr></p:defaultTextStyle></p:presentation>')
    exts = {n.rsplit('.', 1)[1] for n in media}
    mt = {'png': 'image/png', 'emf': 'image/x-emf'}
    defaults = ''.join(f'<Default Extension="{e}" ContentType="{mt[e]}"/>' for e in sorted(exts))
    for n, b in media.items():
        parts['ppt/media/' + n] = b
    parts['[Content_Types].xml'] = (HDR + '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
                                    '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
                                    '<Default Extension="xml" ContentType="application/xml"/>' + defaults +
                                    ''.join(f'<Override PartName="{p}" ContentType="{c}"/>' for p, c in sorted(ct)) + '</Types>')
    with zipfile.ZipFile(path, 'w') as z:
        for name in sorted(parts):                 # sorted, fixed timestamp => byte-deterministic
            zi = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            zi.compress_type = zipfile.ZIP_DEFLATED
            zi.external_attr = 0o644 << 16
            z.writestr(zi, parts[name] if isinstance(parts[name], bytes) else parts[name].encode('utf-8'))
    return hashlib.sha256(open(path, 'rb').read()).hexdigest()
