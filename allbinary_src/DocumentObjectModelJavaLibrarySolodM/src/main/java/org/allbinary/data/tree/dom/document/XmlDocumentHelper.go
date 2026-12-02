//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jclass XmlDocumentHelper extends Object
// jfield XmlDocumentHelper logUtil INDENT_NUMBER indent ignoreDeclaration
var XmlDocumentHelper__sinit int64 = 0
var XmlDocumentHelper__sv_instance int64 = 0
func XmlDocumentHelper__sget_instance() int64 {
	XmlDocumentHelper__clinit()
	return XmlDocumentHelper__sv_instance
	return 0
}
func XmlDocumentHelper__sset_instance(v int64) int64 {
	XmlDocumentHelper__clinit()
	XmlDocumentHelper__sv_instance = v
	return v
	return 0
}
func XmlDocumentHelper__clinit() int64 {
	if (XmlDocumentHelper__sinit != 0) {
		return 0
	}
	XmlDocumentHelper__sinit = 1
	Object__clinit()
	XmlDocumentHelper__sv_instance = XmlDocumentHelper__new_0()
	return 0
	return 0
}
func XmlDocumentHelper__initFields(this int64) int64 {
	XmlDocumentHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	XmlDocumentHelper__uset_INDENT_NUMBER(this, jr_literal(&jls_2237b1f18dcd, "indent-number"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlDocumentHelper__s_getInstance_0() int64 {
	XmlDocumentHelper__clinit()
	return XmlDocumentHelper__sget_instance()
	return 0
	return 0
}
func XmlDocumentHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XmlDocumentHelper__initFields(this)
	jm_init_2__hIZ(this, 4, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlDocumentHelper__new_0() int64 {
	XmlDocumentHelper__clinit()
	var this int64 = jnew(jcid_XmlDocumentHelper, jsize_XmlDocumentHelper)
	_ = this
	XmlDocumentHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlDocumentHelper__m_init_2__pIZ(this int64, p_indent int64, p_ignoreDeclaration int64) int64 {
	var l_indent int64 = p_indent
	_ = l_indent
	var l_ignoreDeclaration int64 = p_ignoreDeclaration
	_ = l_ignoreDeclaration
	XmlDocumentHelper__uset_indent(this, l_indent)
	XmlDocumentHelper__uset_ignoreDeclaration(this, l_ignoreDeclaration)
	return 0
	return 0
}
func XmlDocumentHelper__m_createTransformer_2__pIZ(this int64, p_indent int64, p_ignoreDeclaration int64) int64 {
	var l_indent int64 = p_indent
	_ = l_indent
	var l_ignoreDeclaration int64 = p_ignoreDeclaration
	_ = l_ignoreDeclaration
	var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
	_ = l_booleanFactory
	if (jexc != 0) {
		return 0
	}
	var l_transformerFactory int64 = TransformerFactory__s_newInstance_0()
	_ = l_transformerFactory
	if (jexc != 0) {
		return 0
	}
	jm_setAttribute_2__hSI(l_transformerFactory, XmlDocumentHelper__uget_INDENT_NUMBER(this), l_indent)
	if (jexc != 0) {
		return 0
	}
	var l_transformer int64 = jm_newTransformer_0(l_transformerFactory)
	_ = l_transformer
	if (jexc != 0) {
		return 0
	}
	jm_setOutputProperty_2__hUS(l_transformer, OutputKeys__sget_ENCODING(), jgetf_UTF_8(CharacterSetData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var jtmp3 int64 = OutputKeys__sget_OMIT_XML_DECLARATION()
	var jtmp2 int64 = l_transformer
	var jif1 int64 = 0
	if jt(l_ignoreDeclaration) {
		jif1 = jgetf_YES(l_booleanFactory)
	} else {
		jif1 = jgetf_NO(l_booleanFactory)
	}
	jm_setOutputProperty_2__hUU(jtmp2, jtmp3, jif1)
	if (jexc != 0) {
		return 0
	}
	jm_setOutputProperty_2__hSS(l_transformer, OutputKeys__sget_INDENT(), jgetf_YES(l_booleanFactory))
	if (jexc != 0) {
		return 0
	}
	return l_transformer
	return 0
	return 0
}
func XmlDocumentHelper__m_createTransformer_0(this int64) int64 {
	var l_currentIndent int64 = 0
	_ = l_currentIndent
	var l_currentIgnoreDeclaration int64 = 0
	_ = l_currentIgnoreDeclaration
	{
		l_currentIndent = XmlDocumentHelper__uget_indent(this)
		l_currentIgnoreDeclaration = XmlDocumentHelper__uget_ignoreDeclaration(this)
	}
	return jm_createTransformer_2__hIZ(this, l_currentIndent, l_currentIgnoreDeclaration)
	return 0
	return 0
}
func XmlDocumentHelper__m_format_1__pS(this int64, p_xmlString int64) int64 {
	var l_xmlString int64 = p_xmlString
	_ = l_xmlString
	return jm_formatWithTransformer_2__hSO(this, l_xmlString, jm_createTransformer_0(this))
	return 0
	return 0
}
func XmlDocumentHelper__m_formatWithTransformer_2__pSO(this int64, p_xmlString int64, p_transformer int64) int64 {
	var l_xmlString int64 = p_xmlString
	_ = l_xmlString
	var l_transformer int64 = p_transformer
	_ = l_transformer
	var l_src int64 = InputSource__new_1(StringReader__new_1(l_xmlString))
	_ = l_src
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = jm_parse_1__hO(jm_newDocumentBuilder_0(DocumentBuilderFactory__s_newInstance_0()), l_src)
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_out int64 = StringWriter__new_0()
	_ = l_out
	if (jexc != 0) {
		return 0
	}
	jm_transform_2__hOO(l_transformer, DOMSource__new_1(l_document), StreamResult__new_1(l_out))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_out)
	return 0
	return 0
}
func XmlDocumentHelper__s_toString_1__pO(p_document int64) int64 {
	XmlDocumentHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_domSource int64 = DOMSource__new_1(l_document)
		_ = l_domSource
		if (jexc != 0) {
			break
		}
		var l_byteArrayOutputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_byteArrayOutputStream
		if (jexc != 0) {
			break
		}
		var l_streamResult int64 = StreamResult__new_1(l_byteArrayOutputStream)
		_ = l_streamResult
		if (jexc != 0) {
			break
		}
		var l_copyTransformerFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_copyTransformerFactory
		if (jexc != 0) {
			break
		}
		var l_copyTransformer int64 = jm_newTransformer_0(l_copyTransformerFactory)
		_ = l_copyTransformer
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_copyTransformer, l_domSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_byteArrayOutputStream)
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
var jls_2237b1f18dcd int64 = 0

