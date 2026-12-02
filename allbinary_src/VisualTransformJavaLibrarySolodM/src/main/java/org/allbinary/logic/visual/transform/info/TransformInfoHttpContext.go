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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfoHttpContext extends TransformInfoHttp
// jfield TransformInfoHttpContext logUtil
var TransformInfoHttpContext__sinit int64 = 0
func TransformInfoHttpContext__clinit() int64 {
	if (TransformInfoHttpContext__sinit != 0) {
		return 0
	}
	TransformInfoHttpContext__sinit = 1
	TransformInfoHttp__clinit()
	return 0
	return 0
}
func TransformInfoHttpContext__initFields(this int64) int64 {
	TransformInfoHttpContext__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttpContext__init_3(this int64, p_databaseHashMap int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_databaseHashMap int64 = p_databaseHashMap
	_ = l_databaseHashMap
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfoHttp__init_3(this, l_databaseHashMap, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttpContext__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_76d3ff5ca3ec, "Database HashMap: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(l_databaseHashMap))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9080a2120135, "\x0aProperties HashMap: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(l_propertiesHashMap))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfoHttpContext__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_CONSTRUCTOR(TransformInfoHttpContext__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setStoreName_1__hS(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttpContext__new_3(p_databaseHashMap int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttpContext__clinit()
	var this int64 = jnew(jcid_TransformInfoHttpContext, jsize_TransformInfoHttpContext)
	_ = this
	TransformInfoHttpContext__init_3(this, p_databaseHashMap, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttpContext__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfoHttp__init_2(this, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttpContext__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttpContext__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jgetf_CONSTRUCTOR(TransformInfoHttpContext__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setStoreName_1__hS(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttpContext__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttpContext__clinit()
	var this int64 = jnew(jcid_TransformInfoHttpContext, jsize_TransformInfoHttpContext)
	_ = this
	TransformInfoHttpContext__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttpContext__m_getPath_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_INSTALLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getStoreName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func TransformInfoHttpContext__m_getTemplateFilePath_0(this int64) int64 {
	return AbPath__new_2(jm_getPath_0(this), jm_getTemplateFile_0(this))
	return 0
	return 0
}
func TransformInfoHttpContext__m_getObjectConfigFilePath_0(this int64) int64 {
	return AbPath__new_2(jm_getPath_0(this), jm_getObjectConfigFile_0(this))
	return 0
	return 0
}
func TransformInfoHttpContext__m_getDataFilePath_0(this int64) int64 {
	return AbPath__new_2(jm_getPath_0(this), jm_getDataFile_0(this))
	return 0
	return 0
}
var jls_76d3ff5ca3ec int64 = 0
var jls_9080a2120135 int64 = 0
var jls_ed07395e1250 int64 = 0

