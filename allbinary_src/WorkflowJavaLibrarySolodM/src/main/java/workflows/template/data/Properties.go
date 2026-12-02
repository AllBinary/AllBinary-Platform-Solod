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
// jpackage workflows.template.data
// jclass Properties extends Object
// jfield Properties logUtil commonStrings propertiesHashMap
var Properties__sinit int64 = 0
func Properties__clinit() int64 {
	if (Properties__sinit != 0) {
		return 0
	}
	Properties__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Properties__initFields(this int64) int64 {
	Properties__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Properties__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Properties__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Properties__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(Properties__uget_logUtil(this), jr_literal(&jls_7d53b7b39873, "Start/Tag"), this, jgetf_CONSTRUCTOR(Properties__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	Properties__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Properties__new_0() int64 {
	Properties__clinit()
	var this int64 = jnew(jcid_Properties, jsize_Properties)
	_ = this
	Properties__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Properties__m_getPropertiesHashMap_0(this int64) int64 {
	return Properties__uget_propertiesHashMap(this)
	return 0
	return 0
}
func Properties__m_doEndTag_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(Properties__uget_logUtil(this), jr_literal(&jls_de71e8889d54, "Tag Ended"), this, jr_literal(&jls_73b7a940ba26, "doEndTag"))
		if (jexc != 0) {
			return 0
		}
	}
	Properties__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return TagSupport__sget_EVAL_PAGE()
	return 0
	return 0
}
var jls_7d53b7b39873 int64 = 0
var jls_de71e8889d54 int64 = 0
var jls_73b7a940ba26 int64 = 0

