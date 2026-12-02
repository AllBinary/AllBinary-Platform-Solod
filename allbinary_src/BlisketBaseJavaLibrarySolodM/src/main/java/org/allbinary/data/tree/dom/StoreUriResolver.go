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
// jclass StoreUriResolver extends Object implements URIResolver
// jfield StoreUriResolver logUtil uriResolverStrings basicURIResolver parentTransformInfoInterface
var StoreUriResolver__sinit int64 = 0
func StoreUriResolver__clinit() int64 {
	if (StoreUriResolver__sinit != 0) {
		return 0
	}
	StoreUriResolver__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreUriResolver__initFields(this int64) int64 {
	StoreUriResolver__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreUriResolver__uset_uriResolverStrings(this, URIResolverStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreUriResolver__init_2(this int64, p_parentTransformInfoInterface int64, p_basicURIResolver int64) int64 {
	var l_parentTransformInfoInterface int64 = p_parentTransformInfoInterface
	_ = l_parentTransformInfoInterface
	var l_basicURIResolver int64 = p_basicURIResolver
	_ = l_basicURIResolver
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreUriResolver__initFields(this)
	StoreUriResolver__uset_parentTransformInfoInterface(this, l_parentTransformInfoInterface)
	StoreUriResolver__uset_basicURIResolver(this, l_basicURIResolver)
	return 0
	return 0
}
func StoreUriResolver__new_2(p_parentTransformInfoInterface int64, p_basicURIResolver int64) int64 {
	StoreUriResolver__clinit()
	var this int64 = jnew(jcid_StoreUriResolver, jsize_StoreUriResolver)
	_ = this
	StoreUriResolver__init_2(this, p_parentTransformInfoInterface, p_basicURIResolver)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreUriResolver__m_resolve_2__pSS(this int64, p_href int64, p_base int64) int64 {
	var l_href int64 = p_href
	_ = l_href
	var l_base int64 = p_base
	_ = l_base
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_transformInfoHttpStoreInterface int64 = StoreUriResolver__uget_parentTransformInfoInterface(this)
		_ = l_transformInfoHttpStoreInterface
		jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0()), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getStoreName_0(l_transformInfoHttpStoreInterface)), jgetf_SEPARATOR(AbPathData__s_getInstance_0())), l_href)
		if (jexc != 0) {
			break
		}
		var l_fileAbPath int64 = AbFilePath__new_1(jm_toString_0(l_stringBuffer))
		_ = l_fileAbPath
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XMLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_ATTEMPT(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_href)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_BASE(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_base)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NEW_PATH(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fileAbPath))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NOTE(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_URL_GLOBAL(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_REQUIRED_EXTENSION(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getExtension_0(StoreUriResolver__uget_basicURIResolver(this)))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(StoreUriResolver__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_RESOLVE(StoreUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return StreamSource__new_1(jm_getInputStream_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0())), l_fileAbPath))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_TransformerException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(TransformerException__new_1(l_e))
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
func StoreUriResolver__m_toString_0(this int64) int64 {
	for {
		return jr_concat(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jr_literal(&jls_54b7584c8f94, "{Store Name if Any}/{import url}"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_literal(&jls_17b676774d67, "StoreUriResolver - Does not work without webapp path should be changed")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_54b7584c8f94 int64 = 0
var jls_17b676774d67 int64 = 0

