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
// jpackage admin.taghelpers
// jclass ShippingHelper extends TagHelper
// jfield ShippingHelper logUtil weblisketSession storeFrontInterface propertiesHashMap pageContext request shippingType
var ShippingHelper__sinit int64 = 0
func ShippingHelper__clinit() int64 {
	if (ShippingHelper__sinit != 0) {
		return 0
	}
	ShippingHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func ShippingHelper__initFields(this int64) int64 {
	ShippingHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingHelper__initFields(this)
	ShippingHelper__uset_pageContext(this, l_pageContext)
	ShippingHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		ShippingHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
	}
	ShippingHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	ShippingHelper__clinit()
	var this int64 = jnew(jcid_ShippingHelper, jsize_ShippingHelper)
	_ = this
	ShippingHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingHelper__m_getFormData_0(this int64) int64 {
	ShippingHelper__uset_shippingType(this, jm_getParameter_1__hS(ShippingHelper__uget_request(this), ShippingMethodData__sget_NAME()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingHelper__m_setShippingType_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_bb13ff9e0699, "Successfully Set Shipping Type")
		_ = l_success
		var l_order int64 = jm_getOrder_0(ShippingHelper__uget_weblisketSession(this))
		_ = l_order
		if (jexc != 0) {
			break
		}
		jm_setShippingMethod_1__hS(l_order, ShippingHelper__uget_shippingType(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_6e84f2290d84, "setShippingType()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_7cae8589bd3e, "Failed to view Shipping Type")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingHelper__uget_commonStrings(this)), this, jr_literal(&jls_6e84f2290d84, "setShippingType()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_bb13ff9e0699 int64 = 0
var jls_6e84f2290d84 int64 = 0
var jls_7cae8589bd3e int64 = 0

