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
// jclass BasketTag extends CustomTagSupport
// jfield BasketTag logUtil command storeName propertiesHashMap
var BasketTag__sinit int64 = 0
func BasketTag__clinit() int64 {
	if (BasketTag__sinit != 0) {
		return 0
	}
	BasketTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func BasketTag__initFields(this int64) int64 {
	BasketTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasketTag__initFields(this)
	return 0
	return 0
}
func BasketTag__new_0() int64 {
	BasketTag__clinit()
	var this int64 = jnew(jcid_BasketTag, jsize_BasketTag)
	_ = this
	BasketTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasketTag__m_setCommand_1__pS(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	BasketTag__uset_command(this, l_command)
	return 0
	return 0
}
func BasketTag__m_setStoreName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	BasketTag__uset_storeName(this, l_value)
	return 0
	return 0
}
func BasketTag__m_isBasketEmpty_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(BasketHelperFactory__new_0(), BasketTag__uget_propertiesHashMap(this), BasketTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_395c0c2f5411, "isBasketEmpty"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_emptyBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_emptyBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_emptyBoolean)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketTag__uget_logUtil(this), jgetf_EXCEPTION(BasketTag__uget_commonStrings(this)), this, jr_literal(&jls_c2142b975f38, "isBasketEmpty()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 1
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketTag__m_addItemToBasket_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(BasketRequestHelperFactory__new_0(), BasketTag__uget_propertiesHashMap(this), BasketTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_cd9f68990998, "addItemToBasket"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_emptyBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_emptyBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_emptyBoolean)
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
		var l_error int64 = jr_literal(&jls_4939f3bed5d5, "Failed to add item from Basket")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketTag__uget_logUtil(this), jgetf_EXCEPTION(BasketTag__uget_commonStrings(this)), this, jr_literal(&jls_ba2cd161f381, "addItemToBasket()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketTag__m_removeItemFromBasket_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(BasketRequestHelperFactory__new_0(), BasketTag__uget_propertiesHashMap(this), BasketTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_0e0237bb6274, "removeItemFromBasket"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_emptyBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_emptyBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_emptyBoolean)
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
		var l_error int64 = jr_literal(&jls_e7a452da9d68, "Failed to remove item from Basket")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketTag__uget_logUtil(this), jgetf_EXCEPTION(BasketTag__uget_commonStrings(this)), this, jr_literal(&jls_0fec8f79d7b1, "removeItemFromBasket()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketTag__m_adjustBasket_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(BasketRequestHelperFactory__new_0(), BasketTag__uget_propertiesHashMap(this), BasketTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_e923c13e1509, "adjustBasket"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_emptyBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_emptyBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_emptyBoolean)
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
		var l_error int64 = jr_literal(&jls_2fc6de753728, "Failed to Adjust Basket")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketTag__uget_logUtil(this), jgetf_EXCEPTION(BasketTag__uget_commonStrings(this)), this, jr_literal(&jls_bc15036a78ee, "adjustBasket()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((BasketTag__uget_command(this) != 0))) {
			BasketTag__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(BasketTag__uget_propertiesHashMap(this), jgetf_NAME(StoreFrontData__s_getInstance_0()), BasketTag__uget_storeName(this))
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(BasketTag__uget_command(this), BasketData__sget_INSERT()) == 0))) {
				if jt(jnot(jm_addItemToBasket_0(this))) {
					jm_println_1__hS(jm_getOut_0(BasketTag__uget_pageContext(this)), jr_literal(&jls_95bdf6a8ed00, "Item is not currently being sold.<p/>"))
					if (jexc != 0) {
						break
					}
				}
			} else if jt(jb((jm_compareTo_1__hS(BasketTag__uget_command(this), BasketData__sget_DELETE()) == 0))) {
				jm_removeItemFromBasket_0(this)
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(BasketTag__uget_command(this), BasketData__sget_ADJUST()) == 0))) {
				jm_adjustBasket_0(this)
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(BasketTag__uget_command(this), BasketData__sget_ISEMPTY()) == 0))) {
				if jt(jm_isBasketEmpty_0(this)) {
					return BasketTag__uget_EVAL_BODY_INCLUDE(this)
				} else {
					return BasketTag__uget_SKIP_BODY(this)
				}
			}
		}
		return BasketTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(BasketTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return BasketTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(BasketTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return BasketTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_395c0c2f5411 int64 = 0
var jls_c2142b975f38 int64 = 0
var jls_cd9f68990998 int64 = 0
var jls_4939f3bed5d5 int64 = 0
var jls_ba2cd161f381 int64 = 0
var jls_0e0237bb6274 int64 = 0
var jls_e7a452da9d68 int64 = 0
var jls_0fec8f79d7b1 int64 = 0
var jls_e923c13e1509 int64 = 0
var jls_2fc6de753728 int64 = 0
var jls_bc15036a78ee int64 = 0
var jls_95bdf6a8ed00 int64 = 0

