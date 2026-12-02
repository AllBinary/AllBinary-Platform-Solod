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
// jpackage admin.tags
// jclass ShippingAddressTag extends TableTag
// jfield ShippingAddressTag logUtil value
var ShippingAddressTag__sinit int64 = 0
func ShippingAddressTag__clinit() int64 {
	if (ShippingAddressTag__sinit != 0) {
		return 0
	}
	ShippingAddressTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func ShippingAddressTag__initFields(this int64) int64 {
	ShippingAddressTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingAddressTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, ShippingAddressHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, ShippingAddressHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressTag__new_0() int64 {
	ShippingAddressTag__clinit()
	var this int64 = jnew(jcid_ShippingAddressTag, jsize_ShippingAddressTag)
	_ = this
	ShippingAddressTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingAddressTag__m_setValue_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	ShippingAddressTag__uset_value(this, l_value)
	return 0
	return 0
}
func ShippingAddressTag__m_set_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(ShippingAddressHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), ShippingAddressTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_ab7f497aa8e3, "set"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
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
		var l_error int64 = jr_literal(&jls_dca19b29539f, "Failed to set Shipping Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressTag__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressTag__uget_commonStrings(this)), this, jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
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
func ShippingAddressTag__m_setToBillingAddress_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(ShippingAddressHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), ShippingAddressTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_3ac7fc98ed64, "setToBillingAddress"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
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
		var l_error int64 = jr_literal(&jls_599cf04bbb24, "Failed Setting Shipping address to Billing Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressTag__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressTag__uget_commonStrings(this)), this, jr_literal(&jls_a21f5a6ca2ae, "setShippingAddressToBillingAddress()"), l_e)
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
func ShippingAddressTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jm_getCommand_0(this) != 0))) {
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), ShippingAddressData__sget_SELECT()) == 0))) {
					jm_set_0(this)
					if (jexc != 0) {
						break
					}
					return ShippingAddressTag__uget_EVAL_BODY_INCLUDE(this)
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), ShippingAddressData__sget_SETTOBILLINGADDRESS()) == 0))) {
					jm_setToBillingAddress_0(this)
					if (jexc != 0) {
						break
					}
				} else {
					return TableTag__m_doStartTag_0(this)
				}
			}
		}
		return ShippingAddressTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(ShippingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingAddressTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ShippingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingAddressTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_ab7f497aa8e3 int64 = 0
var jls_dca19b29539f int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_3ac7fc98ed64 int64 = 0
var jls_599cf04bbb24 int64 = 0
var jls_a21f5a6ca2ae int64 = 0

