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
// jclass HelperTag extends PropertiesTag
// jfield HelperTag logUtil tagHelperFactoryInterface anyType
var HelperTag__sinit int64 = 0
func HelperTag__clinit() int64 {
	if (HelperTag__sinit != 0) {
		return 0
	}
	HelperTag__sinit = 1
	PropertiesTag__clinit()
	return 0
	return 0
}
func HelperTag__initFields(this int64) int64 {
	HelperTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HelperTag__init_1(this int64, p_tagHelperFactoryInterface int64) int64 {
	var l_tagHelperFactoryInterface int64 = p_tagHelperFactoryInterface
	_ = l_tagHelperFactoryInterface
	PropertiesTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HelperTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(HelperTag__uget_logUtil(this), jgetf_START(HelperTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(HelperTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	HelperTag__uset_tagHelperFactoryInterface(this, l_tagHelperFactoryInterface)
	return 0
	return 0
}
func HelperTag__new_1(p_tagHelperFactoryInterface int64) int64 {
	HelperTag__clinit()
	var this int64 = jnew(jcid_HelperTag, jsize_HelperTag)
	_ = this
	HelperTag__init_1(this, p_tagHelperFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HelperTag__m_setHelper_0(this int64) int64 {
	if jt(jb((HelperTag__uget_anyType(this) == 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(HelperTag__uget_logUtil(this), jr_concat(jr_literal(&jls_30f75f869262, "Creating TagHelper with: \x0a"), jm_toString_0(jm_getPropertiesHashMap_0(this))), this, jr_literal(&jls_daaa968240fb, "doStartTag"))
			if (jexc != 0) {
				return 0
			}
		}
		HelperTag__uset_anyType(this, jm_getInstance_2__hUU(HelperTag__uget_tagHelperFactoryInterface(this), jm_getPropertiesHashMap_0(this), HelperTag__uget_pageContext(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func HelperTag__m_getHelper_0(this int64) int64 {
	return HelperTag__uget_anyType(this)
	return 0
	return 0
}
func HelperTag__m_doEndTag_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(HelperTag__uget_logUtil(this), jr_literal(&jls_de71e8889d54, "Tag Ended"), this, jr_literal(&jls_73b7a940ba26, "doEndTag"))
		if (jexc != 0) {
			return 0
		}
	}
	HelperTag__uset_anyType(this, 0)
	return PropertiesTag__m_doEndTag_0(this)
	return 0
	return 0
}
var jls_30f75f869262 int64 = 0
var jls_daaa968240fb int64 = 0
var jls_de71e8889d54 int64 = 0
var jls_73b7a940ba26 int64 = 0

