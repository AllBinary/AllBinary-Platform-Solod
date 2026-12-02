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
// jpackage org.allbinary.logic.visual.transform.data
// jclass TransformHttpRequestDocument extends Object implements TransformDocumentInterface
// jfield TransformHttpRequestDocument logUtil commonStrings baseNode document
var TransformHttpRequestDocument__sinit int64 = 0
var TransformHttpRequestDocument__sv_language int64 = 0
func TransformHttpRequestDocument__sget_language() int64 {
	TransformHttpRequestDocument__clinit()
	return TransformHttpRequestDocument__sv_language
	return 0
}
func TransformHttpRequestDocument__sset_language(v int64) int64 {
	TransformHttpRequestDocument__clinit()
	TransformHttpRequestDocument__sv_language = v
	return v
	return 0
}
var TransformHttpRequestDocument__sv_local int64 = 0
func TransformHttpRequestDocument__sget_local() int64 {
	TransformHttpRequestDocument__clinit()
	return TransformHttpRequestDocument__sv_local
	return 0
}
func TransformHttpRequestDocument__sset_local(v int64) int64 {
	TransformHttpRequestDocument__clinit()
	TransformHttpRequestDocument__sv_local = v
	return v
	return 0
}
func TransformHttpRequestDocument__clinit() int64 {
	if (TransformHttpRequestDocument__sinit != 0) {
		return 0
	}
	TransformHttpRequestDocument__sinit = 1
	Object__clinit()
	TransformHttpRequestDocument__sv_language = jr_literal(&jls_461d31b18ce2, "en")
	TransformHttpRequestDocument__sv_local = jr_literal(&jls_7a20c4af648f, "US")
	return 0
	return 0
}
func TransformHttpRequestDocument__initFields(this int64) int64 {
	TransformHttpRequestDocument__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformHttpRequestDocument__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformHttpRequestDocument__init_2(this int64, p_pageContext int64, p_weblisketSession int64) int64 {
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_weblisketSession int64 = p_weblisketSession
	_ = l_weblisketSession
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformHttpRequestDocument__initFields(this)
	for {
		var l_contentType int64 = jm_get_1__hO(AcceptableResponseGenerator__s_getInstance_0(), jm_getRequest_0(l_pageContext))
		_ = l_contentType
		if (jexc != 0) {
			break
		}
		TransformHttpRequestDocument__uset_document(this, DomDocumentHelper__s_create_0())
		if (jexc != 0) {
			break
		}
		var l_contentTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), l_contentType)
		_ = l_contentTypeNode
		if (jexc != 0) {
			break
		}
		var l_languageTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), TransformHttpRequestDocument__uget_language(this))
		_ = l_languageTypeNode
		if (jexc != 0) {
			break
		}
		var l_localTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), TransformHttpRequestDocument__uget_local(this))
		_ = l_localTypeNode
		if (jexc != 0) {
			break
		}
		TransformHttpRequestDocument__uset_baseNode(this, l_localTypeNode)
		jm_appendChild_1__hO(l_languageTypeNode, l_localTypeNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_contentTypeNode, l_languageTypeNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(TransformHttpRequestDocument__uget_document(this), l_contentTypeNode)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hOOS(TransformHttpRequestDocument__uget_logUtil(this), jm_log_0(this), this, jgetf_CONSTRUCTOR(TransformHttpRequestDocument__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformHttpRequestDocument__uget_logUtil(this), jgetf_EXCEPTION(TransformHttpRequestDocument__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TransformHttpRequestDocument__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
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
func TransformHttpRequestDocument__new_2(p_pageContext int64, p_weblisketSession int64) int64 {
	TransformHttpRequestDocument__clinit()
	var this int64 = jnew(jcid_TransformHttpRequestDocument, jsize_TransformHttpRequestDocument)
	_ = this
	TransformHttpRequestDocument__init_2(this, p_pageContext, p_weblisketSession)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformHttpRequestDocument__init_1(this int64, p_searchRequest int64) int64 {
	var l_searchRequest int64 = p_searchRequest
	_ = l_searchRequest
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformHttpRequestDocument__initFields(this)
	for {
		var l_contentType int64 = jm_getContentType_0(l_searchRequest)
		_ = l_contentType
		if (jexc != 0) {
			break
		}
		TransformHttpRequestDocument__uset_document(this, DomDocumentHelper__s_create_0())
		if (jexc != 0) {
			break
		}
		var l_contentTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), l_contentType)
		_ = l_contentTypeNode
		if (jexc != 0) {
			break
		}
		var l_languageTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), TransformHttpRequestDocument__uget_language(this))
		_ = l_languageTypeNode
		if (jexc != 0) {
			break
		}
		var l_localTypeNode int64 = jm_createElement_1__hS(TransformHttpRequestDocument__uget_document(this), TransformHttpRequestDocument__uget_local(this))
		_ = l_localTypeNode
		if (jexc != 0) {
			break
		}
		TransformHttpRequestDocument__uset_baseNode(this, l_localTypeNode)
		jm_appendChild_1__hO(l_languageTypeNode, l_localTypeNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_contentTypeNode, l_languageTypeNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(TransformHttpRequestDocument__uget_document(this), l_contentTypeNode)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformHttpRequestDocument__uget_logUtil(this), jgetf_EXCEPTION(TransformHttpRequestDocument__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TransformHttpRequestDocument__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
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
func TransformHttpRequestDocument__new_1(p_searchRequest int64) int64 {
	TransformHttpRequestDocument__clinit()
	var this int64 = jnew(jcid_TransformHttpRequestDocument, jsize_TransformHttpRequestDocument)
	_ = this
	TransformHttpRequestDocument__init_1(this, p_searchRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformHttpRequestDocument__m_getBaseNode_0(this int64) int64 {
	return TransformHttpRequestDocument__uget_baseNode(this)
	return 0
	return 0
}
func TransformHttpRequestDocument__m_getDoc_0(this int64) int64 {
	return TransformHttpRequestDocument__uget_document(this)
	return 0
	return 0
}
func TransformHttpRequestDocument__m_log_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((TransformHttpRequestDocument__uget_baseNode(this) != 0))) {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3aae0895971d, "BaseNode: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hU(l_stringBuffer, jm_getNodeName_0(TransformHttpRequestDocument__uget_baseNode(this)))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dec8059f7036, "Log-Error: BaseNode is Null"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f275ae60b314, "\x0aDocument: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, XmlDocumentHelper__s_toString_1__hO(TransformHttpRequestDocument__uget_document(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_461d31b18ce2 int64 = 0
var jls_7a20c4af648f int64 = 0
var jls_3aae0895971d int64 = 0
var jls_dec8059f7036 int64 = 0
var jls_f275ae60b314 int64 = 0

