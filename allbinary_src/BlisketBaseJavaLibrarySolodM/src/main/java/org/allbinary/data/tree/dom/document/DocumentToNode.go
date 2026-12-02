//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.data.tree.dom.document
// jclass DocumentToNode extends Object
var DocumentToNode__sinit int64 = 0
var DocumentToNode__sv_XMLROOT int64 = 0
func DocumentToNode__sget_XMLROOT() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLROOT
	return 0
}
func DocumentToNode__sset_XMLROOT(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLROOT = v
	return v
	return 0
}
var DocumentToNode__sv_XMLROOTSTART int64 = 0
func DocumentToNode__sget_XMLROOTSTART() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLROOTSTART
	return 0
}
func DocumentToNode__sset_XMLROOTSTART(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLROOTSTART = v
	return v
	return 0
}
var DocumentToNode__sv_XMLROOTEND int64 = 0
func DocumentToNode__sget_XMLROOTEND() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLROOTEND
	return 0
}
func DocumentToNode__sset_XMLROOTEND(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLROOTEND = v
	return v
	return 0
}
var DocumentToNode__sv_XMLJSPROOTSTART int64 = 0
func DocumentToNode__sget_XMLJSPROOTSTART() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLJSPROOTSTART
	return 0
}
func DocumentToNode__sset_XMLJSPROOTSTART(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLJSPROOTSTART = v
	return v
	return 0
}
var DocumentToNode__sv_XMLEND int64 = 0
func DocumentToNode__sget_XMLEND() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLEND
	return 0
}
func DocumentToNode__sset_XMLEND(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLEND = v
	return v
	return 0
}
var DocumentToNode__sv_XMLJSPROOTENDSTART int64 = 0
func DocumentToNode__sget_XMLJSPROOTENDSTART() int64 {
	DocumentToNode__clinit()
	return DocumentToNode__sv_XMLJSPROOTENDSTART
	return 0
}
func DocumentToNode__sset_XMLJSPROOTENDSTART(v int64) int64 {
	DocumentToNode__clinit()
	DocumentToNode__sv_XMLJSPROOTENDSTART = v
	return v
	return 0
}
func DocumentToNode__clinit() int64 {
	if (DocumentToNode__sinit != 0) {
		return 0
	}
	DocumentToNode__sinit = 1
	Object__clinit()
	DocumentToNode__sv_XMLROOT = jr_literal(&jls_8a67b586adea, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>")
	DocumentToNode__sv_XMLROOTSTART = jr_literal(&jls_c04634e2d181, "<?xml")
	DocumentToNode__sv_XMLROOTEND = jr_literal(&jls_f405307c03dc, "?>")
	DocumentToNode__sv_XMLJSPROOTSTART = jr_literal(&jls_9323ecce7795, "<jsp:root")
	DocumentToNode__sv_XMLEND = jr_literal(&jls_536e5a433e1e, ">")
	DocumentToNode__sv_XMLJSPROOTENDSTART = jr_literal(&jls_b810bb040ca2, "</jsp:root")
	return 0
	return 0
}
func DocumentToNode__initFields(this int64) int64 {
	return 0
	return 0
}
func DocumentToNode__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DocumentToNode__initFields(this)
	return 0
	return 0
}
func DocumentToNode__new_0() int64 {
	DocumentToNode__clinit()
	var this int64 = jnew(jcid_DocumentToNode, jsize_DocumentToNode)
	_ = this
	DocumentToNode__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DocumentToNode__s_convertDocumentToNodeString_1__pS(p_documentString int64) int64 {
	DocumentToNode__clinit()
	var l_documentString int64 = p_documentString
	_ = l_documentString
	l_documentString = DocumentToNode__s_remove_3__hSSS(l_documentString, DocumentToNode__sget_XMLJSPROOTSTART(), DocumentToNode__sget_XMLEND())
	if (jexc != 0) {
		return 0
	}
	l_documentString = DocumentToNode__s_remove_3__hSSS(l_documentString, DocumentToNode__sget_XMLJSPROOTENDSTART(), DocumentToNode__sget_XMLEND())
	if (jexc != 0) {
		return 0
	}
	var l_replaceXmlRoot int64 = Replace__new_2(DocumentToNode__uget_XMLROOT(0), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_replaceXmlRoot
	if (jexc != 0) {
		return 0
	}
	return jm_all_1__hS(l_replaceXmlRoot, l_documentString)
	return 0
	return 0
}
func DocumentToNode__s_removeXmlDefinitionFromDocumentString_1__pS(p_documentString int64) int64 {
	DocumentToNode__clinit()
	var l_documentString int64 = p_documentString
	_ = l_documentString
	return DocumentToNode__s_remove_3__hSSS(l_documentString, DocumentToNode__uget_XMLROOTSTART(0), DocumentToNode__uget_XMLROOTEND(0))
	return 0
	return 0
}
func DocumentToNode__s_remove_3__pSSS(p_documentString int64, p_start int64, p_end int64) int64 {
	DocumentToNode__clinit()
	var l_documentString int64 = p_documentString
	_ = l_documentString
	var l_start int64 = p_start
	_ = l_start
	var l_end int64 = p_end
	_ = l_end
	var l_startIndex int64 = 0
	_ = l_startIndex
	for jt(jb(((jasg(&l_startIndex, jm_indexOf_1__hS(l_documentString, l_start))) != ((-1))))) {
		if jt(jb((l_startIndex >= 0))) {
			var l_endIndex int64 = jm_indexOf_2__hSI(l_documentString, l_end, l_startIndex)
			_ = l_endIndex
			if (jexc != 0) {
				break
			}
			if jt(jb((l_endIndex >= 0))) {
				var l_startString int64 = jm_substring_2__hII(l_documentString, 0, l_startIndex)
				_ = l_startString
				if (jexc != 0) {
					break
				}
				var l_resultString int64 = jm_substring_1__hI(l_documentString, ji((l_endIndex + 1)))
				_ = l_resultString
				if (jexc != 0) {
					break
				}
				return jr_concat(l_startString, l_resultString)
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_documentString
	return 0
	return 0
}
var jls_8a67b586adea int64 = 0
var jls_c04634e2d181 int64 = 0
var jls_f405307c03dc int64 = 0
var jls_9323ecce7795 int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_b810bb040ca2 int64 = 0

