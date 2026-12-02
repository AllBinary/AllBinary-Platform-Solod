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
// jclass DomDocumentHelper extends Object
var DomDocumentHelper__sinit int64 = 0
func DomDocumentHelper__clinit() int64 {
	if (DomDocumentHelper__sinit != 0) {
		return 0
	}
	DomDocumentHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DomDocumentHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func DomDocumentHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DomDocumentHelper__initFields(this)
	return 0
	return 0
}
func DomDocumentHelper__new_0() int64 {
	DomDocumentHelper__clinit()
	var this int64 = jnew(jcid_DomDocumentHelper, jsize_DomDocumentHelper)
	_ = this
	DomDocumentHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomDocumentHelper__s_init_0() int64 {
	DomDocumentHelper__clinit()
	var l_commonPhoneStrings int64 = CommonPhoneStrings__s_getInstance_0()
	_ = l_commonPhoneStrings
	if (jexc != 0) {
		return 0
	}
	System__s_setProperty_2__hSS(jr_literal(&jls_28f3a105d951, "jdk.xml.maxElementDepth"), jgetf_ZERO(l_commonPhoneStrings))
	if (jexc != 0) {
		return 0
	}
	System__s_setProperty_2__hSS(jr_literal(&jls_539f9d950262, "jdk.xml.xpathExprOpLimit"), jgetf_ZERO(l_commonPhoneStrings))
	if (jexc != 0) {
		return 0
	}
	System__s_setProperty_2__hSS(jr_literal(&jls_5f6a2f416b50, "jdk.xml.xpathTotalOpLimit"), jgetf_ZERO(l_commonPhoneStrings))
	if (jexc != 0) {
		return 0
	}
	var l_LIMIT int64 = jr_literal(&jls_a6b3656f2d45, "500000")
	_ = l_LIMIT
	System__s_setProperty_2__hSS(jr_literal(&jls_fd795eb6208c, "jdk.xml.maxGeneralEntitySizeLimit"), l_LIMIT)
	if (jexc != 0) {
		return 0
	}
	System__s_setProperty_2__hSS(jr_literal(&jls_0f56261ce415, "jdk.xml.totalEntitySizeLimit"), l_LIMIT)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomDocumentHelper__s_create_0() int64 {
	DomDocumentHelper__clinit()
	for {
		var l_factory int64 = DocumentBuilderFactory__s_newInstance_0()
		_ = l_factory
		if (jexc != 0) {
			break
		}
		var l_builder int64 = jm_newDocumentBuilder_0(l_factory)
		_ = l_builder
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_newDocument_0(l_builder)
		_ = l_document
		if (jexc != 0) {
			break
		}
		return l_document
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomDocumentHelper__s_create_1__pO(p_inputStream int64) int64 {
	DomDocumentHelper__clinit()
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	for {
		var l_factory int64 = DocumentBuilderFactory__s_newInstance_0()
		_ = l_factory
		if (jexc != 0) {
			break
		}
		var l_builder int64 = jm_newDocumentBuilder_0(l_factory)
		_ = l_builder
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_parse_1__hO(l_builder, l_inputStream)
		_ = l_document
		if (jexc != 0) {
			break
		}
		return l_document
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomDocumentHelper__s_create_1__pS(p_xmlString int64) int64 {
	DomDocumentHelper__clinit()
	var l_xmlString int64 = p_xmlString
	_ = l_xmlString
	for {
		var l_factory int64 = DocumentBuilderFactory__s_newInstance_0()
		_ = l_factory
		if (jexc != 0) {
			break
		}
		var l_builder int64 = jm_newDocumentBuilder_0(l_factory)
		_ = l_builder
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_parse_1__hO(l_builder, StringBufferInputStream__new_1(l_xmlString))
		_ = l_document
		if (jexc != 0) {
			break
		}
		return l_document
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_28f3a105d951 int64 = 0
var jls_539f9d950262 int64 = 0
var jls_5f6a2f416b50 int64 = 0
var jls_a6b3656f2d45 int64 = 0
var jls_fd795eb6208c int64 = 0
var jls_0f56261ce415 int64 = 0

