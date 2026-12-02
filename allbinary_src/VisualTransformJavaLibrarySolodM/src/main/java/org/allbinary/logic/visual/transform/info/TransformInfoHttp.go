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
// jclass TransformInfoHttp extends TransformInfo implements TransformInfoHttpInterface
// jfield TransformInfoHttp logUtil abContext
var TransformInfoHttp__sinit int64 = 0
func TransformInfoHttp__clinit() int64 {
	if (TransformInfoHttp__sinit != 0) {
		return 0
	}
	TransformInfoHttp__sinit = 1
	TransformInfo__clinit()
	return 0
	return 0
}
func TransformInfoHttp__initFields(this int64) int64 {
	TransformInfoHttp__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__init_3(this int64, p_propertiesHashMap int64, p_pageContext int64, p_crud int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_crud int64 = p_crud
	_ = l_crud
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttp__initFields(this)
	TransformInfoHttp__uset_abContext(this, AbContext__new_2(l_propertiesHashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttp__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jr_literal(&jls_863135844db7, "Constructor(HashMap, PageContext, boolean)"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_override_1__hO(this, l_propertiesHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__new_3(p_propertiesHashMap int64, p_pageContext int64, p_crud int64) int64 {
	TransformInfoHttp__clinit()
	var this int64 = jnew(jcid_TransformInfoHttp, jsize_TransformInfoHttp)
	_ = this
	TransformInfoHttp__init_3(this, p_propertiesHashMap, p_pageContext, p_crud)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttp__init_b_3(this int64, p_request int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttp__initFields(this)
	TransformInfoHttp__uset_abContext(this, AbContext__new_2(l_propertiesHashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttp__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jr_literal(&jls_96a6589eb067, "Constructor(HttpServletRequest, HashMap, PageContext)"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_set_1__hU(this, jm_toHashMap_0(RequestParams__new_1(l_request)))
	if (jexc != 0) {
		return 0
	}
	jm_override_1__hO(this, l_propertiesHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__new_b_3(p_request int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttp__clinit()
	var this int64 = jnew(jcid_TransformInfoHttp, jsize_TransformInfoHttp)
	_ = this
	TransformInfoHttp__init_b_3(this, p_request, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttp__init_c_3(this int64, p_databaseHashMap int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_databaseHashMap int64 = p_databaseHashMap
	_ = l_databaseHashMap
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttp__initFields(this)
	TransformInfoHttp__uset_abContext(this, AbContext__new_2(l_propertiesHashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttp__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jr_literal(&jls_12f23c9e22ed, "Constructor(HashMap, HashMap, PageContext)"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_set_1__hO(this, l_databaseHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__new_c_3(p_databaseHashMap int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttp__clinit()
	var this int64 = jnew(jcid_TransformInfoHttp, jsize_TransformInfoHttp)
	_ = this
	TransformInfoHttp__init_c_3(this, p_databaseHashMap, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttp__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttp__initFields(this)
	TransformInfoHttp__uset_abContext(this, AbContext__new_2(l_propertiesHashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttp__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jr_literal(&jls_ac409d6427d5, "Constructor(HashMap, PageContext)"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_set_1__hO(this, l_propertiesHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttp__clinit()
	var this int64 = jnew(jcid_TransformInfoHttp, jsize_TransformInfoHttp)
	_ = this
	TransformInfoHttp__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttp__init_1(this int64, p_parentViewOfThisTransformInfoInterface int64) int64 {
	var l_parentViewOfThisTransformInfoInterface int64 = p_parentViewOfThisTransformInfoInterface
	_ = l_parentViewOfThisTransformInfoInterface
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttp__initFields(this)
	TransformInfoHttp__uset_abContext(this, AbContext__new_2(jm_getPropertiesHashMap_0(l_parentViewOfThisTransformInfoInterface), jm_getPageContext_0(l_parentViewOfThisTransformInfoInterface)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttp__new_1(p_parentViewOfThisTransformInfoInterface int64) int64 {
	TransformInfoHttp__clinit()
	var this int64 = jnew(jcid_TransformInfoHttp, jsize_TransformInfoHttp)
	_ = this
	TransformInfoHttp__init_1(this, p_parentViewOfThisTransformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttp__m_set_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoHttp__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_e5bd456ecf58, "set()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_NAME(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	jm_setStoreName_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	jm_setObjectFile_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_OBJECTFILENAME(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	jm_setObject_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_OBJECT(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigString int64 = jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData))
	_ = l_objectConfigString
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isValidRequired_3__hSII(l_stringValidationUtil, l_objectConfigString, 10, AbSqlData__sget_MAXBLOB())) {
		jm_setObjectConfig_1__hS(this, l_objectConfigString)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setObjectConfig_1__hS(this, jm_toString_0(TransformInfoObjectConfig__new_1(this)))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isEmpty_1__hO(l_stringValidationUtil, jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIGFILENAME(l_transformInfoData))))) {
		jm_setObjectConfigFile_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIGFILENAME(l_transformInfoData)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setTemplateFile_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_TEMPLATEFILENAME(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	jm_setTemplate_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_TEMPLATE(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	jm_setDataFile_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_DATAFILENAME(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	jm_setData_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_DATA(l_transformInfoData)))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hUOS(TransformInfoHttp__uget_logUtil(this), jm_log_0(this), this, jr_literal(&jls_e5bd456ecf58, "set()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfoHttp__m_getWeblisketSession_0(this int64) int64 {
	return jm_getWeblisketSession_0(TransformInfoHttp__uget_abContext(this))
	return 0
	return 0
}
func TransformInfoHttp__m_getPageContext_0(this int64) int64 {
	return jm_getPageContext_0(TransformInfoHttp__uget_abContext(this))
	return 0
	return 0
}
func TransformInfoHttp__m_getPropertiesHashMap_0(this int64) int64 {
	return jm_getPropertiesHashMap_0(TransformInfoHttp__uget_abContext(this))
	return 0
	return 0
}
func TransformInfoHttp__m_getTemplateFilePath_0(this int64) int64 {
	return AbPath__new_2(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getTemplateFile_0(this))
	return 0
	return 0
}
func TransformInfoHttp__m_getObjectConfigFilePath_0(this int64) int64 {
	return AbPath__new_2(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getObjectConfigFile_0(this))
	return 0
	return 0
}
func TransformInfoHttp__m_getDataFilePath_0(this int64) int64 {
	return AbPath__new_2(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jm_getDataFile_0(this))
	return 0
	return 0
}
var jls_ed07395e1250 int64 = 0
var jls_863135844db7 int64 = 0
var jls_96a6589eb067 int64 = 0
var jls_12f23c9e22ed int64 = 0
var jls_ac409d6427d5 int64 = 0
var jls_e5bd456ecf58 int64 = 0

