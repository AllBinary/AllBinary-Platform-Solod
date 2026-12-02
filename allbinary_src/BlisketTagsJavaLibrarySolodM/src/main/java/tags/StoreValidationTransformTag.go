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
// jclass StoreValidationTransformTag extends ValidationTransformTag
// jfield StoreValidationTransformTag logUtil storeName
var StoreValidationTransformTag__sinit int64 = 0
func StoreValidationTransformTag__clinit() int64 {
	if (StoreValidationTransformTag__sinit != 0) {
		return 0
	}
	StoreValidationTransformTag__sinit = 1
	ValidationTransformTag__clinit()
	return 0
	return 0
}
func StoreValidationTransformTag__initFields(this int64) int64 {
	StoreValidationTransformTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreValidationTransformTag__init_0(this int64) int64 {
	ValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreValidationTransformTag__initFields(this)
	return 0
	return 0
}
func StoreValidationTransformTag__new_0() int64 {
	StoreValidationTransformTag__clinit()
	var this int64 = jnew(jcid_StoreValidationTransformTag, jsize_StoreValidationTransformTag)
	_ = this
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreValidationTransformTag__m_setStoreName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreValidationTransformTag__uset_storeName(this, l_value)
	jm_put_2__hSS(jm_getPropertiesHashMap_0(this), jgetf_NAME(StoreFrontData__s_getInstance_0()), StoreValidationTransformTag__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreValidationTransformTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreValidationTransformTag__uget_logUtil(this), jr_literal(&jls_f641c888dd3e, "Tag Start"), this, jgetf_DO_START_TAG(StoreValidationTransformTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return ValidationTransformTag__m_doStartTag_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(StoreValidationTransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StoreValidationTransformTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f641c888dd3e int64 = 0

