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
// jpackage tags
// jclass PropertiesTag extends CommandTag
// jfield PropertiesTag logUtil propertiesHashMap
var PropertiesTag__sinit int64 = 0
func PropertiesTag__clinit() int64 {
	if (PropertiesTag__sinit != 0) {
		return 0
	}
	PropertiesTag__sinit = 1
	CommandTag__clinit()
	return 0
	return 0
}
func PropertiesTag__initFields(this int64) int64 {
	PropertiesTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PropertiesTag__init_0(this int64) int64 {
	CommandTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PropertiesTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PropertiesTag__uget_logUtil(this), jgetf_START(PropertiesTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(PropertiesTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	PropertiesTag__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PropertiesTag__new_0() int64 {
	PropertiesTag__clinit()
	var this int64 = jnew(jcid_PropertiesTag, jsize_PropertiesTag)
	_ = this
	PropertiesTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PropertiesTag__m_getPropertiesHashMap_0(this int64) int64 {
	return PropertiesTag__uget_propertiesHashMap(this)
	return 0
	return 0
}
func PropertiesTag__m_doEndTag_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PropertiesTag__uget_logUtil(this), jr_literal(&jls_de71e8889d54, "Tag Ended"), this, jr_literal(&jls_73b7a940ba26, "doEndTag"))
		if (jexc != 0) {
			return 0
		}
	}
	PropertiesTag__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return PropertiesTag__uget_EVAL_PAGE(this)
	return 0
	return 0
}
var jls_de71e8889d54 int64 = 0
var jls_73b7a940ba26 int64 = 0

