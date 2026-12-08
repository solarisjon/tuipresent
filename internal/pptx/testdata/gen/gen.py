"""Generate 3 tiny deterministic .pptx fixtures (stdlib only)."""
import os
from xml.sax.saxutils import escape
from ooxml import *

OUT = os.path.dirname(os.path.abspath(__file__))


def run(t, b=False, i=False, link=None, extra=''):
    at = ' lang="en-US"' + (' b="1"' if b else '') + (' i="1"' if i else '') + ' dirty="0"'
    inner = f'<a:hlinkClick r:id="{link}"' + ('' if not extra else ' ' + extra) + '/>' if link else ''
    return f'<a:r><a:rPr{at}>{inner}</a:rPr><a:t>{escape(t)}</a:t></a:r>'


BR = '<a:br><a:rPr lang="en-US" dirty="0"/></a:br>'


def para(*runs, lvl=None, ppr='', pattrs=''):
    a = (f' lvl="{lvl}"' if lvl else '') + pattrs
    p = f'<a:pPr{a}>{ppr}</a:pPr>' if (a or ppr) else ''
    return f'<a:p>{p}{"".join(runs)}<a:endParaRPr lang="en-US" dirty="0"/></a:p>'


def ph(id_, name, attrs, *paras):          # placeholder on a SLIDE: empty spPr, NO font size, NO xfrm (inherit)
    return ph_sp(id_, name, attrs, None, ''.join(paras))


def textbox(id_, name, xfrm, *paras):
    return (f'<p:sp><p:nvSpPr><p:cNvPr id="{id_}" name="{name}"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="{xfrm[0]}" y="{xfrm[1]}"/>'
            f'<a:ext cx="{xfrm[2]}" cy="{xfrm[3]}"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/></p:spPr>'
            f'<p:txBody><a:bodyPr wrap="square" rtlCol="0"><a:spAutoFit/></a:bodyPr><a:lstStyle/>{"".join(paras)}</p:txBody></p:sp>')


def pic(id_, name, descr, rid, xfrm=None, ph_attrs=None):
    d = f' descr="{escape(descr)}"' if descr is not None else ''
    lock = '<a:picLocks noGrp="1" noChangeAspect="1"/>' if ph_attrs else '<a:picLocks noChangeAspect="1"/>'
    nvpr = f'<p:nvPr><p:ph {ph_attrs}/></p:nvPr>' if ph_attrs else '<p:nvPr/>'
    sppr = '<p:spPr/>' if not xfrm else (f'<p:spPr><a:xfrm><a:off x="{xfrm[0]}" y="{xfrm[1]}"/><a:ext cx="{xfrm[2]}" cy="{xfrm[3]}"/></a:xfrm>'
                                         '<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>')
    return (f'<p:pic><p:nvPicPr><p:cNvPr id="{id_}" name="{name}"{d}/><p:cNvPicPr>{lock}</p:cNvPicPr>{nvpr}</p:nvPicPr>'
            f'<p:blipFill><a:blip r:embed="{rid}"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>{sppr}</p:pic>')


def table(id_, rows, widths=(2000000,) * 3):
    def cell(paras):
        ps = ''.join(f'<a:p><a:r><a:rPr lang="en-US" dirty="0"/><a:t>{escape(t)}</a:t></a:r></a:p>' if t else '<a:p><a:endParaRPr lang="en-US"/></a:p>'
                     for t in (paras if isinstance(paras, list) else [paras]))
        return f'<a:tc><a:txBody><a:bodyPr/><a:lstStyle/>{ps}</a:txBody><a:tcPr/></a:tc>'
    trs = ''.join(f'<a:tr h="370840">{"".join(cell(c) for c in r)}</a:tr>' for r in rows)
    grid = ''.join(f'<a:gridCol w="{w}"/>' for w in widths)
    return (f'<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="{id_}" name="Table {id_}"/><p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>'
            f'<p:xfrm><a:off x="838200" y="1825625"/><a:ext cx="{sum(widths)}" cy="{370840 * len(rows)}"/></p:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">'
            f'<a:tbl><a:tblPr firstRow="1" bandRow="1"><a:tableStyleId>{{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}}</a:tableStyleId></a:tblPr><a:tblGrid>{grid}</a:tblGrid>{trs}</a:tbl></a:graphicData></a:graphic></p:graphicFrame>')


def group(id_, name, *children):
    return (f'<p:grpSp><p:nvGrpSpPr><p:cNvPr id="{id_}" name="{name}"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm><a:off x="838200" y="4300000"/><a:ext cx="6000000" cy="1500000"/>'
            f'<a:chOff x="838200" y="4300000"/><a:chExt cx="6000000" cy="1500000"/></a:xfrm></p:grpSpPr>{"".join(children)}</p:grpSp>')


NUM = lambda t, start=None: f'<a:buFont typeface="+mj-lt"/><a:buAutoNum type="{t}"' + (f' startAt="{start}"' if start else '') + '/>'
H = lambda ref: ('rId2', 'hyperlink', ref, True)

# ---------------- Fixture A: title slide + section header ----------------
a_slides = [
    dict(file=1, layout='title', notes=(1, ['Welcome everyone.', 'Start with the headline number.']), xml=slide_xml(
        ph(2, 'Title 1', 'type="ctrTitle"', para(run('Quarterly'), BR, run('Review'))) +
        ph(3, 'Subtitle 2', 'type="subTitle" idx="1"', para(run('Engineering \u00b7 Q3')), para(run('Jane Doe'))))),
    dict(file=2, layout='secHead', xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Part One'))) +
        ph(3, 'Text Placeholder 2', 'type="body" sz="quarter" idx="1"', para(run('Where we are today'))))),
]

# ---------------- Fixture B: bullets / numbering / links / emphasis ----------------
b_slides = [
    dict(file=1, layout='obj', rels=[H('https://example.com/spec?a=1&b=2'), ('rId3', 'slide', 'slide2.xml', False)],
         notes=(1, ['Mention the --> arrow literally.', '', 'Second paragraph of notes.']), xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Roadmap & Risks'))) +
        ph(3, 'Content Placeholder 2', 'idx="1"',
           para(run('Plan', b=True), run(' the '), run('work', i=True)),
           para(run('Design: '), run('the spec', link='rId2'), lvl=1),
           para(run('line one'), BR, run('line two'), lvl=2),
           para(run('snake_case_name and 2*3*4 and [x] and <b> and a==b'), lvl=2),
           para(run('Ship', b=True), run('ping', b=True), run(' '), run('faster ', b=True), run('now')),
           para(run('see '), run('next slide', link='rId3', extra='action="ppaction://hlinksldjump"'), lvl=1)) +
        ph(4, 'Date Placeholder 3', 'type="dt" sz="half" idx="10"', '<a:p><a:fld id="{11111111-2222-3333-4444-555555555555}" type="datetime1"><a:rPr lang="en-US"/><a:t>1/1/2024</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p>') +
        ph(5, 'Footer Placeholder 4', 'type="ftr" sz="quarter" idx="11"', para(run('Confidential'))) +
        ph(6, 'Slide Number Placeholder 5', 'type="sldNum" sz="quarter" idx="12"', '<a:p><a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="slidenum"><a:rPr lang="en-US"/><a:t>1</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p>'))),
    dict(file=2, layout='obj', xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Steps'))) +
        ph(3, 'Content Placeholder 2', 'idx="1"',
           para(run('First'), ppr=NUM('arabicPeriod'), pattrs=' marL="514350" indent="-514350"'),
           para(run('Second'), ppr=NUM('arabicPeriod'), pattrs=' marL="514350" indent="-514350"'),
           para(run('Sub a'), lvl=1, ppr=NUM('alphaLcParenR'), pattrs=' marL="857250" indent="-400050"'),
           para(run('Sub b'), lvl=1, ppr=NUM('alphaLcParenR'), pattrs=' marL="857250" indent="-400050"'),
           para(run('Third (continues)'), ppr=NUM('arabicPeriod'), pattrs=' marL="514350" indent="-514350"'),
           para(run('Unnumbered remark'), ppr='<a:buNone/>', pattrs=' marL="0" indent="0"'),
           para(run('Restarted at five'), ppr=NUM('arabicPeriod', 5), pattrs=' marL="514350" indent="-514350"'),
           para(run('Six'), ppr=NUM('arabicPeriod', 5), pattrs=' marL="514350" indent="-514350"'),
           para(run('Explicit dash bullet'), ppr='<a:buFont typeface="Arial"/><a:buChar char="&#8211;"/>')))),
    dict(file=3, layout='twoObj', xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Pros and Cons'))) +
        ph(3, 'Content Placeholder 2', 'sz="half" idx="1"', para(run('Left A')), para(run('Left deep (skips level 1)'), lvl=2)) +
        ph(4, 'Content Placeholder 3', 'sz="half" idx="2"', para(run('Right A')), para(run('Right B'))))),
]

# ---------------- Fixture C: table / pictures / group / hidden / empty title / shuffled files ----------------
LOGO, DIAG, SHOT = 'rId2', 'rId3', 'rId4'
c_slides = [
    dict(file=4, layout='titleOnly', notes=(7, ['Table notes.']), xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Results'))) +
        table(3, [['Region', 'Q2', 'Q3'], ['EMEA', '10', '12'], ['APAC | ANZ', ['multi', 'line'], '']]) +
        textbox(4, 'TextBox 3', (838200, 3500000, 6000000, 400000), para(run('Source: finance')))),
         ),
    dict(file=2, layout='obj', rels=[('rId2', 'image', '../media/image1.png', False), ('rId3', 'image', '../media/image2.emf', False), ('rId4', 'image', '../media/image3.png', False)],
         notes=(3, ['Diagram notes.']), xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Architecture'))) +
        pic(3, 'Content Placeholder 2', 'Architecture diagram: A -> B', DIAG, ph_attrs='idx="1"') +
        pic(4, 'Picture 3', 'Company logo', LOGO, (9800000, 365125, 1500000, 1000000)) +
        pic(5, 'Picture 7', None, SHOT, (9800000, 1500000, 1500000, 1000000)))),
    dict(file=7, layout='obj', show='0', notes=(1, ['Hidden slide notes.']), xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Backup slide'))) +
        ph(3, 'Content Placeholder 2', 'idx="1"', para(run('Only for Q&A'))), show='0')),
    dict(file=1, layout='obj', rels=[('rId2', 'image', '../media/image1.png', False)], notes=(5, ['Empty-title slide notes.']), xml=slide_xml(
        textbox(7, 'TextBox 6', (838200, 5900000, 6000000, 400000), para(run('Footnote before body in z-order'))) +
        ph(2, 'Title 1', 'type="title"', '<a:p><a:endParaRPr lang="en-US" dirty="0"/></a:p>') +
        ph(3, 'Content Placeholder 2', 'idx="1"', para(run('Orphaned content'))) +
        group(8, 'Group 7',
              textbox(9, 'TextBox 8', (838200, 4300000, 3000000, 400000), para(run('Grouped one'))),
              textbox(10, 'TextBox 9', (4000000, 4300000, 3000000, 400000), para(run('Grouped two'))),
              pic(11, 'Picture 10', 'Grouped icon', 'rId2', (6200000, 4300000, 600000, 600000))))),
    dict(file=3, layout='titleOnly', xml=slide_xml(
        ph(2, 'Title 1', 'type="title"', para(run('Wrap up'))) +
        textbox(3, 'TextBox 2', (838200, 1825625, 6000000, 1200000),
                para(run('Plain text box line')),
                para(run('Explicit bullet in text box'), ppr='<a:buFont typeface="Arial"/><a:buChar char="&#8226;"/>', pattrs=' marL="285750" indent="-285750"'),
                para(run('Nested explicit'), lvl=1, ppr='<a:buFont typeface="Arial"/><a:buChar char="&#8226;"/>', pattrs=' marL="742950" indent="-285750"')))),
]
c_media = {'image1.png': png(8, 8, (200, 60, 60)), 'image2.emf': emf(), 'image3.png': png(12, 6, (40, 90, 200))}

if __name__ == '__main__':
    for name, sl, med in [('fixture-a-title', a_slides, None), ('fixture-b-bullets', b_slides, None), ('fixture-c-mixed', c_slides, c_media)]:
        p = os.path.join(OUT, name + '.pptx')
        print(name, build(p, sl, med, title=name))
