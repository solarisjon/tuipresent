package pptxtest

import (
	"fmt"
	"strings"
)

const (
	xmlHdr = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	nsDecl = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
		`xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`
	// slideNS adds markup compatibility (mc) and the p14 extension namespace a
	// slide's AlternateContent refers to.
	slideNS = nsDecl + ` xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"` +
		` xmlns:p14="http://schemas.microsoft.com/office/powerpoint/2010/main"`
	relBase = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	ctBase  = "application/vnd.openxmlformats-officedocument."
	rootGrp = `<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>` +
		`<a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>`
)

type rel struct {
	id, typ, target string
	external        bool
}

func relsXML(rs []rel) []byte {
	var b strings.Builder
	b.WriteString(xmlHdr)
	b.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, r := range rs {
		typ := r.typ
		if !strings.HasPrefix(typ, "http") {
			typ = relBase + typ
		}
		mode := ""
		if r.external {
			mode = ` TargetMode="External"`
		}
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%s" Target="%s"%s/>`, r.id, typ, esc(r.target), mode)
	}
	b.WriteString(`</Relationships>`)
	return []byte(b.String())
}

// parts returns every part of the package by name, [Content_Types].xml included.
func (d *Deck) parts() map[string][]byte {
	parts := map[string][]byte{}
	var ct [][2]string // part name, content type
	ct = append(ct,
		[2]string{"/ppt/presentation.xml", ctBase + "presentationml.presentation.main+xml"},
		[2]string{"/ppt/slideMasters/slideMaster1.xml", ctBase + "presentationml.slideMaster+xml"},
		[2]string{"/ppt/theme/theme1.xml", ctBase + "theme+xml"})

	parts["_rels/.rels"] = relsXML([]rel{{"rId1", "officeDocument", "ppt/presentation.xml", false}})
	parts["ppt/theme/theme1.xml"] = []byte(themeXML)
	parts["ppt/slideMasters/slideMaster1.xml"] = []byte(d.masterXML())
	masterRels := []rel{}
	for i, l := range d.layouts {
		n := i + 1
		masterRels = append(masterRels, rel{fmt.Sprintf("rId%d", n), "slideLayout", fmt.Sprintf("../slideLayouts/slideLayout%d.xml", n), false})
		parts[fmt.Sprintf("ppt/slideLayouts/slideLayout%d.xml", n)] = []byte(l.xml())
		parts[fmt.Sprintf("ppt/slideLayouts/_rels/slideLayout%d.xml.rels", n)] = relsXML([]rel{{"rId1", "slideMaster", "../slideMasters/slideMaster1.xml", false}})
		ct = append(ct, [2]string{fmt.Sprintf("/ppt/slideLayouts/slideLayout%d.xml", n), ctBase + "presentationml.slideLayout+xml"})
	}
	masterRels = append(masterRels, rel{fmt.Sprintf("rId%d", len(d.layouts)+1), "theme", "../theme/theme1.xml", false})
	parts["ppt/slideMasters/_rels/slideMaster1.xml.rels"] = relsXML(masterRels)

	for _, m := range d.media {
		parts["ppt/media/"+m.name] = m.data
	}
	presRels := []rel{{"rId1", "slideMaster", "slideMasters/slideMaster1.xml", false}, {"rId2", "theme", "theme/theme1.xml", false}}
	var ids strings.Builder
	hasNotes := false
	for i, s := range d.slides {
		rid := fmt.Sprintf("rId%d", 10+i*3) // deliberately not sequential
		target := fmt.Sprintf("slides/slide%d.xml", s.file)
		if s.target != "" {
			target = s.target
		}
		presRels = append(presRels, rel{rid, "slide", target, false})
		fmt.Fprintf(&ids, `<p:sldId id="%d" r:id="%s"/>`, 256+i, rid)
		body, srels := s.xml(d)
		if s.hasNotes {
			nn := fmt.Sprintf("ppt/notesSlides/notesSlide%d.xml", s.notesFile)
			srels = append(srels, rel{"rId99", "notesSlide", fmt.Sprintf("../notesSlides/notesSlide%d.xml", s.notesFile), false})
			parts[nn] = []byte(s.notesXML())
			parts[fmt.Sprintf("ppt/notesSlides/_rels/notesSlide%d.xml.rels", s.notesFile)] = relsXML([]rel{
				{"rId1", "notesMaster", "../notesMasters/notesMaster1.xml", false},
				{"rId2", "slide", fmt.Sprintf("../slides/slide%d.xml", s.file), false}})
			ct = append(ct, [2]string{"/" + nn, ctBase + "presentationml.notesSlide+xml"})
			hasNotes = true
		}
		name := fmt.Sprintf("slide%d.xml", s.file)
		parts["ppt/slides/"+name] = []byte(body)
		parts["ppt/slides/_rels/"+name+".rels"] = relsXML(srels)
		ct = append(ct, [2]string{"/ppt/slides/" + name, ctBase + "presentationml.slide+xml"})
	}
	notesMasterIDs := ""
	if hasNotes {
		presRels = append(presRels, rel{"rId3", "notesMaster", "notesMasters/notesMaster1.xml", false})
		notesMasterIDs = `<p:notesMasterIdLst><p:notesMasterId r:id="rId3"/></p:notesMasterIdLst>`
		parts["ppt/notesMasters/notesMaster1.xml"] = []byte(notesMasterXML)
		parts["ppt/notesMasters/_rels/notesMaster1.xml.rels"] = relsXML([]rel{{"rId1", "theme", "../theme/theme2.xml", false}})
		parts["ppt/theme/theme2.xml"] = []byte(themeXML)
		ct = append(ct,
			[2]string{"/ppt/notesMasters/notesMaster1.xml", ctBase + "presentationml.notesMaster+xml"},
			[2]string{"/ppt/theme/theme2.xml", ctBase + "theme+xml"})
	}
	parts["ppt/_rels/presentation.xml.rels"] = relsXML(presRels)
	parts["ppt/presentation.xml"] = []byte(fmt.Sprintf(xmlHdr+`<p:presentation %s><p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>`+
		`%s<p:sldIdLst>%s</p:sldIdLst><p:sldSz cx="%d" cy="%d"/><p:notesSz cx="6858000" cy="9144000"/>%s</p:presentation>`,
		nsDecl, notesMasterIDs, ids.String(), d.Width, d.Height, d.defaultTextStyleXML()))

	var cts strings.Builder
	cts.WriteString(xmlHdr + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>`)
	for _, c := range ct {
		fmt.Fprintf(&cts, `<Override PartName="%s" ContentType="%s"/>`, c[0], c[1])
	}
	cts.WriteString(`</Types>`)
	parts["[Content_Types].xml"] = []byte(cts.String())
	return parts
}

// xml returns the slide part and its relationships.
func (s *Slide) xml(d *Deck) (string, []rel) {
	c := &slideCtx{id: 1}
	li := 0
	for i, l := range d.layouts {
		if l == s.layout {
			li = i + 1
		}
	}
	rels := []rel{{"rId1", "slideLayout", fmt.Sprintf("../slideLayouts/slideLayout%d.xml", li), false}}
	var sh strings.Builder
	for _, x := range s.shapes {
		sh.WriteString(x.xml(c))
	}
	rels = append(rels, c.rels...)
	show := ""
	if s.hidden {
		show = ` show="0"`
	}
	return xmlHdr + fmt.Sprintf(`<p:sld %s%s><p:cSld><p:spTree>%s%s</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`,
		slideNS, show, rootGrp, sh.String()), rels
}

// ---------- master and layouts ----------

func lvlStyle(n int, marL, indent, sz int, bullet bool) string {
	bu := `<a:buNone/>`
	if bullet {
		bu = `<a:buFont typeface="Arial"/><a:buChar char="&#8226;"/>`
	}
	return fmt.Sprintf(`<a:lvl%dpPr marL="%d" indent="%d" algn="l"><a:spcBef><a:spcPts val="1000"/></a:spcBef>%s<a:defRPr sz="%d"/></a:lvl%dpPr>`,
		n, marL, indent, bu, sz, n)
}

func defaultMaster() Master {
	var body strings.Builder
	for i := 0; i < 9; i++ {
		sz := 2800
		if i > 0 {
			sz = 2400 - 200*min(i, 3)
		}
		body.WriteString(lvlStyle(i+1, 228600+457200*i, -228600, sz, true))
	}
	return Master{
		TitleStyle: `<a:lvl1pPr algn="l"><a:spcBef><a:spcPct val="0"/></a:spcBef><a:buNone/><a:defRPr sz="4400"/></a:lvl1pPr>`,
		BodyStyle:  body.String(),
	}
}

func (d *Deck) masterXML() string {
	var ids strings.Builder
	for i := range d.layouts {
		fmt.Fprintf(&ids, `<p:sldLayoutId id="%d" r:id="rId%d"/>`, 2147483649+i, i+1)
	}
	return xmlHdr + fmt.Sprintf(`<p:sldMaster %s><p:cSld><p:spTree>%s`+
		`<p:sp><p:nvSpPr><p:cNvPr id="2" name="Title Placeholder 1"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="838200" y="365125"/><a:ext cx="10515600" cy="1325563"/></a:xfrm></p:spPr><p:txBody><a:bodyPr/><a:lstStyle>%s</a:lstStyle>%s</p:txBody></p:sp>`+
		`<p:sp><p:nvSpPr><p:cNvPr id="3" name="Text Placeholder 2"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="body" idx="1"/></p:nvPr></p:nvSpPr>`+
		`<p:spPr><a:xfrm><a:off x="838200" y="1825625"/><a:ext cx="10515600" cy="4351338"/></a:xfrm></p:spPr><p:txBody><a:bodyPr/><a:lstStyle>%s</a:lstStyle>%s</p:txBody></p:sp>`+
		`</p:spTree></p:cSld>`+
		`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>`+
		`<p:sldLayoutIdLst>%s</p:sldLayoutIdLst><p:txStyles><p:titleStyle>%s</p:titleStyle><p:bodyStyle>%s</p:bodyStyle></p:txStyles></p:sldMaster>`,
		nsDecl, rootGrp, d.Master.TitleLstStyle, paras(nil, []Paragraph{P("Click to edit Master title style")}),
		d.Master.BodyLstStyle, paras(nil, []Paragraph{P("Click to edit Master text styles")}),
		ids.String(), d.Master.TitleStyle, d.Master.BodyStyle)
}

func defaultLayouts() []*Layout {
	title := func(lst string) *LayoutPlaceholder { return &LayoutPlaceholder{PH: PH{Type: "title"}, LstStyle: lst} }
	content := func(idx int, sz string, f *Frame, lst string) *LayoutPlaceholder {
		return &LayoutPlaceholder{PH: PH{Idx: idx, Sz: sz}, Frame: f, LstStyle: lst}
	}
	return []*Layout{
		{Type: "title", Name: "Title Slide", Placeholders: []*LayoutPlaceholder{
			{PH: PH{Type: "ctrTitle"}, Frame: &Frame{1524000, 1122363, 9144000, 2387600}, LstStyle: `<a:lvl1pPr algn="ctr"><a:defRPr sz="6000"/></a:lvl1pPr>`},
			{PH: PH{Type: "subTitle", Idx: 1}, Frame: &Frame{1524000, 3602038, 9144000, 1655762},
				LstStyle: `<a:lvl1pPr marL="0" indent="0" algn="ctr"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>`}}},
		{Type: "obj", Name: "Title and Content", Placeholders: []*LayoutPlaceholder{title(""), content(1, "", nil, "")}},
		{Type: "secHead", Name: "Section Header", Placeholders: []*LayoutPlaceholder{
			{PH: PH{Type: "title"}, Frame: &Frame{831850, 1709738, 10515600, 2852737}, LstStyle: `<a:lvl1pPr><a:defRPr sz="6000"/></a:lvl1pPr>`},
			{PH: PH{Type: "body", Sz: "quarter", Idx: 1}, Frame: &Frame{831850, 4589463, 10515600, 1500187},
				LstStyle: `<a:lvl1pPr marL="0" indent="0"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>`}}},
		{Type: "twoObj", Name: "Two Content", Placeholders: []*LayoutPlaceholder{
			title(""),
			content(1, "half", &Frame{838200, 1825625, 5181600, 4351338}, `<a:lvl1pPr><a:defRPr sz="2800"/></a:lvl1pPr>`),
			content(2, "half", &Frame{6172200, 1825625, 5181600, 4351338}, `<a:lvl1pPr><a:defRPr sz="2800"/></a:lvl1pPr>`)}},
		{Type: "twoTxTwoObj", Name: "Comparison", Placeholders: []*LayoutPlaceholder{
			title(""),
			{PH: PH{Type: "body", Sz: "quarter", Idx: 1}, Frame: &Frame{839788, 1681163, 5157787, 823912}, LstStyle: `<a:lvl1pPr marL="0" indent="0"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>`},
			content(2, "half", &Frame{839788, 2505075, 5157787, 3684588}, ""),
			{PH: PH{Type: "body", Sz: "quarter", Idx: 3}, Frame: &Frame{6172200, 1681163, 5183188, 823912}, LstStyle: `<a:lvl1pPr marL="0" indent="0"><a:buNone/><a:defRPr sz="2400"/></a:lvl1pPr>`},
			content(4, "quarter", &Frame{6172200, 2505075, 5183188, 3684588}, "")}},
		{Type: "titleOnly", Name: "Title Only", Placeholders: []*LayoutPlaceholder{title("")}},
	}
}

func (l *Layout) xml() string {
	var sp strings.Builder
	for i, p := range l.Placeholders {
		id := i + 2
		spPr := `<p:spPr/>`
		if p.Frame != nil {
			spPr = fmt.Sprintf(`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`,
				p.Frame.X, p.Frame.Y, p.Frame.W, p.Frame.H)
		}
		fmt.Fprintf(&sp, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Placeholder %d"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph%s/></p:nvPr></p:nvSpPr>%s`+
			`<p:txBody><a:bodyPr/><a:lstStyle>%s</a:lstStyle><a:p><a:r><a:rPr lang="en-US"/><a:t>Click to edit Master text styles</a:t></a:r></a:p></p:txBody></p:sp>`,
			id, id, p.PH.attrs(), spPr, p.LstStyle)
	}
	return xmlHdr + fmt.Sprintf(`<p:sldLayout %s type="%s" preserve="1"><p:cSld name="%s"><p:spTree>%s%s</p:spTree></p:cSld>`+
		`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`, nsDecl, l.Type, esc(l.Name), rootGrp, sp.String())
}

const themeXML = xmlHdr + `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Office Theme"><a:themeElements>` +
	`<a:clrScheme name="Office"><a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>` +
	`<a:dk2><a:srgbClr val="44546A"/></a:dk2><a:lt2><a:srgbClr val="E7E6E6"/></a:lt2><a:accent1><a:srgbClr val="4472C4"/></a:accent1>` +
	`<a:accent2><a:srgbClr val="ED7D31"/></a:accent2><a:accent3><a:srgbClr val="A5A5A5"/></a:accent3><a:accent4><a:srgbClr val="FFC000"/></a:accent4>` +
	`<a:accent5><a:srgbClr val="5B9BD5"/></a:accent5><a:accent6><a:srgbClr val="70AD47"/></a:accent6><a:hlink><a:srgbClr val="0563C1"/></a:hlink>` +
	`<a:folHlink><a:srgbClr val="954F72"/></a:folHlink></a:clrScheme>` +
	`<a:fontScheme name="Office"><a:majorFont><a:latin typeface="Calibri Light"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>` +
	`<a:minorFont><a:latin typeface="Calibri"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont></a:fontScheme>` +
	`<a:fmtScheme name="Office"><a:fillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:fillStyleLst>` +
	`<a:lnStyleLst><a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln><a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln><a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln></a:lnStyleLst>` +
	`<a:effectStyleLst><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle></a:effectStyleLst>` +
	`<a:bgFillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:bgFillStyleLst></a:fmtScheme></a:themeElements></a:theme>`

func (s *Slide) notesXML() string {
	c := &slideCtx{id: 1}
	return xmlHdr + fmt.Sprintf(`<p:notes %s><p:cSld><p:spTree>%s`+
		`<p:sp><p:nvSpPr><p:cNvPr id="2" name="Slide Image Placeholder 1"/><p:cNvSpPr><a:spLocks noGrp="1" noRot="1" noChangeAspect="1"/></p:cNvSpPr><p:nvPr><p:ph type="sldImg"/></p:nvPr></p:nvSpPr><p:spPr/></p:sp>`+
		`<p:sp><p:nvSpPr><p:cNvPr id="3" name="Notes Placeholder 2"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="body" idx="1"/></p:nvPr></p:nvSpPr><p:spPr/>`+
		`<p:txBody><a:bodyPr/><a:lstStyle/>%s</p:txBody></p:sp>`+
		`<p:sp><p:nvSpPr><p:cNvPr id="4" name="Slide Number Placeholder 3"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="sldNum" sz="quarter" idx="5"/></p:nvPr></p:nvSpPr><p:spPr/>`+
		`<p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:fld id="{B6F15528-21DE-4FAA-801E-634DDDAF4B2B}" type="slidenum"><a:rPr lang="en-US"/><a:t>%d</a:t></a:fld><a:endParaRPr lang="en-US"/></a:p></p:txBody></p:sp>`+
		`</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:notes>`,
		nsDecl, rootGrp, paras(c, s.notes), s.file)
}

const notesMasterXML = xmlHdr + `<p:notesMaster ` + nsDecl + `><p:cSld><p:spTree>` + rootGrp +
	`<p:sp><p:nvSpPr><p:cNvPr id="2" name="Slide Image Placeholder 1"/><p:cNvSpPr><a:spLocks noGrp="1" noRot="1" noChangeAspect="1"/></p:cNvSpPr><p:nvPr><p:ph type="sldImg" idx="2"/></p:nvPr></p:nvSpPr>` +
	`<p:spPr><a:xfrm><a:off x="685800" y="1143000"/><a:ext cx="5486400" cy="3086100"/></a:xfrm></p:spPr></p:sp>` +
	`<p:sp><p:nvSpPr><p:cNvPr id="3" name="Notes Placeholder 2"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="body" sz="quarter" idx="3"/></p:nvPr></p:nvSpPr>` +
	`<p:spPr><a:xfrm><a:off x="685800" y="4400550"/><a:ext cx="5486400" cy="3600450"/></a:xfrm></p:spPr>` +
	`<p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="en-US"/><a:t>Click to edit Master text styles</a:t></a:r></a:p></p:txBody></p:sp>` +
	`</p:spTree></p:cSld><p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>` +
	`<p:notesStyle><a:lvl1pPr marL="0" algn="l"><a:defRPr sz="1200"/></a:lvl1pPr></p:notesStyle></p:notesMaster>`

func (d *Deck) defaultTextStyleXML() string {
	if d.NoDefaultTextStyle {
		return ""
	}
	inner := d.DefaultTextStyle
	if inner == "" {
		var b strings.Builder
		for i := 1; i <= 9; i++ {
			fmt.Fprintf(&b, `<a:lvl%dpPr marL="%d" algn="l"><a:defRPr sz="1800"/></a:lvl%dpPr>`, i, (i-1)*457200, i)
		}
		inner = b.String()
	}
	return `<p:defaultTextStyle>` + inner + `</p:defaultTextStyle>`
}
