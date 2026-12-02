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
// jclass BasicUriResolver extends Object implements URIResolver
// jfield BasicUriResolver logUtil uriResolverStrings extension
var BasicUriResolver__sinit int64 = 0
func BasicUriResolver__clinit() int64 {
	if (BasicUriResolver__sinit != 0) {
		return 0
	}
	BasicUriResolver__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicUriResolver__initFields(this int64) int64 {
	BasicUriResolver__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicUriResolver__uset_uriResolverStrings(this, URIResolverStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicUriResolver__init_1(this int64, p_extension int64) int64 {
	var l_extension int64 = p_extension
	_ = l_extension
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicUriResolver__initFields(this)
	BasicUriResolver__uset_extension(this, l_extension)
	return 0
	return 0
}
func BasicUriResolver__new_1(p_extension int64) int64 {
	BasicUriResolver__clinit()
	var this int64 = jnew(jcid_BasicUriResolver, jsize_BasicUriResolver)
	_ = this
	BasicUriResolver__init_1(this, p_extension)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicUriResolver__m_getExtension_0(this int64) int64 {
	return BasicUriResolver__uget_extension(this)
	return 0
	return 0
}
func BasicUriResolver__m_resolve_2__pSS(this int64, p_href int64, p_base int64) int64 {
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
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_href)
		if (jexc != 0) {
			break
		}
		var l_abPath int64 = AbFilePath__new_1(jm_toString_0(l_stringBuffer))
		_ = l_abPath
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XMLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_ATTEMPT(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_href)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_BASE(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_base)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NEW_PATH(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_abPath))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NOTE(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_URL_GLOBAL(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_REQUIRED_EXTENSION(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, BasicUriResolver__uget_extension(this))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(BasicUriResolver__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_RESOLVE(BasicUriResolver__uget_uriResolverStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return StreamSource__new_1(jm_getInputStream_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0())), l_abPath))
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
func BasicUriResolver__m_toString_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_IMPORT_URL(BasicUriResolver__uget_uriResolverStrings(this)))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_literal(&jls_437532824c85, "BasicUriResolver - Does not work without webapp path should be changed")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_437532824c85 int64 = 0

