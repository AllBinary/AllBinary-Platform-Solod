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
// jclass ShippingTag extends CustomTagSupport
// jfield ShippingTag logUtil command storeName propertiesHashMap
var ShippingTag__sinit int64 = 0
func ShippingTag__clinit() int64 {
	if (ShippingTag__sinit != 0) {
		return 0
	}
	ShippingTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func ShippingTag__initFields(this int64) int64 {
	ShippingTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingTag__initFields(this)
	return 0
	return 0
}
func ShippingTag__new_0() int64 {
	ShippingTag__clinit()
	var this int64 = jnew(jcid_ShippingTag, jsize_ShippingTag)
	_ = this
	ShippingTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingTag__m_setCommand_1__pS(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	ShippingTag__uset_command(this, l_command)
	return 0
	return 0
}
func ShippingTag__m_setStoreName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	ShippingTag__uset_storeName(this, l_value)
	return 0
	return 0
}
func ShippingTag__m_setShippingType_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(ShippingHelperFactory__new_0(), ShippingTag__uget_propertiesHashMap(this), ShippingTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_e16d1592cd93, "setShippingType"), 0)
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
		var l_error int64 = jr_literal(&jls_7cae8589bd3e, "Failed to view Shipping Type")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingTag__uget_logUtil(this), jgetf_EXCEPTION(ShippingTag__uget_commonStrings(this)), this, jr_literal(&jls_6e84f2290d84, "setShippingType()"), l_e)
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
func ShippingTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((ShippingTag__uget_command(this) != 0))) {
			ShippingTag__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(ShippingTag__uget_propertiesHashMap(this), jgetf_NAME(StoreFrontData__s_getInstance_0()), ShippingTag__uget_storeName(this))
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(ShippingTag__uget_command(this), GLOBALS2__sget_SETSHIPPINGTYPE()) == 0))) {
				jm_setShippingType_0(this)
				if (jexc != 0) {
					break
				}
			}
		}
		return ShippingTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(ShippingTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ShippingTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e16d1592cd93 int64 = 0
var jls_7cae8589bd3e int64 = 0
var jls_6e84f2290d84 int64 = 0

