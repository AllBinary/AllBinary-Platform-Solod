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
// jpackage org.allbinary.data.tree.dom
// jclass XslHelper extends Object
var XslHelper__sinit int64 = 0
var XslHelper__sv_instance int64 = 0
func XslHelper__sget_instance() int64 {
	XslHelper__clinit()
	return XslHelper__sv_instance
	return 0
}
func XslHelper__sset_instance(v int64) int64 {
	XslHelper__clinit()
	XslHelper__sv_instance = v
	return v
	return 0
}
func XslHelper__clinit() int64 {
	if (XslHelper__sinit != 0) {
		return 0
	}
	XslHelper__sinit = 1
	Object__clinit()
	XslHelper__sv_instance = XslHelper__new_0()
	return 0
	return 0
}
func XslHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func XslHelper__s_getInstance_0() int64 {
	XslHelper__clinit()
	return XslHelper__sget_instance()
	return 0
	return 0
}
func XslHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XslHelper__initFields(this)
	return 0
	return 0
}
func XslHelper__new_0() int64 {
	XslHelper__clinit()
	var this int64 = jnew(jcid_XslHelper, jsize_XslHelper)
	_ = this
	XslHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XslHelper__m_translate_3__pOOO(this int64, p_xsltStreamSource int64, p_xmlStreamSource int64, p_streamResult int64) int64 {
	var l_xsltStreamSource int64 = p_xsltStreamSource
	_ = l_xsltStreamSource
	var l_xmlStreamSource int64 = p_xmlStreamSource
	_ = l_xmlStreamSource
	var l_streamResult int64 = p_streamResult
	_ = l_streamResult
	for {
		var l_transformerFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_transformerFactory
		if (jexc != 0) {
			break
		}
		var l_transformer int64 = jm_newTransformer_1__hO(l_transformerFactory, l_xsltStreamSource)
		_ = l_transformer
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_transformer, l_xmlStreamSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		return jm_getOutputStream_0(l_streamResult)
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
func XslHelper__m_translate_4__pOOOO(this int64, p_resolver int64, p_xsltStreamSource int64, p_xmlStreamSource int64, p_streamResult int64) int64 {
	var l_resolver int64 = p_resolver
	_ = l_resolver
	var l_xsltStreamSource int64 = p_xsltStreamSource
	_ = l_xsltStreamSource
	var l_xmlStreamSource int64 = p_xmlStreamSource
	_ = l_xmlStreamSource
	var l_streamResult int64 = p_streamResult
	_ = l_streamResult
	for {
		var l_tFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_tFactory
		if (jexc != 0) {
			break
		}
		jm_setURIResolver_1__hO(l_tFactory, l_resolver)
		if (jexc != 0) {
			break
		}
		var l_transformer int64 = jm_newTransformer_1__hO(l_tFactory, l_xsltStreamSource)
		_ = l_transformer
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_transformer, l_xmlStreamSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		return jm_getOutputStream_0(l_streamResult)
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
func XslHelper__m_translateTemplate_2__pOO(this int64, p_templates int64, p_xmlStreamSource int64) int64 {
	var l_templates int64 = p_templates
	_ = l_templates
	var l_xmlStreamSource int64 = p_xmlStreamSource
	_ = l_xmlStreamSource
	for {
		var l_outputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		var l_streamResult int64 = StreamResult__new_1(l_outputStream)
		_ = l_streamResult
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(jm_newTransformer_0(l_templates), l_xmlStreamSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		return jm_toString_0(jm_getOutputStream_0(l_streamResult))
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
func XslHelper__m_translate_2__pOO(this int64, p_xsltStreamSource int64, p_xmlDocument int64) int64 {
	var l_xsltStreamSource int64 = p_xsltStreamSource
	_ = l_xsltStreamSource
	var l_xmlDocument int64 = p_xmlDocument
	_ = l_xmlDocument
	for {
		var l_outputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		return jm_toString_0(jm_translate_3__hOOO(this, l_xsltStreamSource, StreamSource__new_1(StringBufferInputStream__new_1(XmlDocumentHelper__s_toString_1__hO(l_xmlDocument))), StreamResult__new_1(l_outputStream)))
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
func XslHelper__m_translate_2__pOO(this int64, p_xsltStreamSource int64, p_xmlStreamSource int64) int64 {
	var l_xsltStreamSource int64 = p_xsltStreamSource
	_ = l_xsltStreamSource
	var l_xmlStreamSource int64 = p_xmlStreamSource
	_ = l_xmlStreamSource
	for {
		var l_outputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		return jm_toString_0(jm_translate_3__hOOO(this, l_xsltStreamSource, l_xmlStreamSource, StreamResult__new_1(l_outputStream)))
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
func XslHelper__m_translate_3__pOOO(this int64, p_resolver int64, p_xsltStreamSource int64, p_xmlStreamSource int64) int64 {
	var l_resolver int64 = p_resolver
	_ = l_resolver
	var l_xsltStreamSource int64 = p_xsltStreamSource
	_ = l_xsltStreamSource
	var l_xmlStreamSource int64 = p_xmlStreamSource
	_ = l_xmlStreamSource
	for {
		var l_outputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		return jm_toString_0(jm_translate_4__hOOOO(this, l_resolver, l_xsltStreamSource, l_xmlStreamSource, StreamResult__new_1(l_outputStream)))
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
func XslHelper__m_export_3__pOSO(this int64, p_outputFile int64, p_xsltFilePath int64, p_xmlDocument int64) int64 {
	var l_outputFile int64 = p_outputFile
	_ = l_outputFile
	var l_xsltFilePath int64 = p_xsltFilePath
	_ = l_xsltFilePath
	var l_xmlDocument int64 = p_xmlDocument
	_ = l_xmlDocument
	for {
		jm_createNewFile_0(l_outputFile)
		if (jexc != 0) {
			break
		}
		jm_translate_3__hOOO(this, StreamSource__new_1(l_xsltFilePath), StreamSource__new_1(StringBufferInputStream__new_1(XmlDocumentHelper__s_toString_1__hO(l_xmlDocument))), StreamResult__new_1(l_outputFile))
		if (jexc != 0) {
			break
		}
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

