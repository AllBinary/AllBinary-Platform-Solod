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
// jclass BasketRequestHelper extends TagHelper
// jfield BasketRequestHelper logUtil basicItemData weblisketSession storeFrontInterface propertiesHashMap pageContext request id num MAX
var BasketRequestHelper__sinit int64 = 0
func BasketRequestHelper__clinit() int64 {
	if (BasketRequestHelper__sinit != 0) {
		return 0
	}
	BasketRequestHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func BasketRequestHelper__initFields(this int64) int64 {
	BasketRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasketRequestHelper__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasketRequestHelper__uset_MAX(this, 200)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketRequestHelper__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasketRequestHelper__initFields(this)
	BasketRequestHelper__uset_propertiesHashMap(this, l_propertiesHashMap)
	BasketRequestHelper__uset_pageContext(this, l_pageContext)
	BasketRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		BasketRequestHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
	} else {
		BasketRequestHelper__uset_storeFrontInterface(this, StoreFront__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	BasketRequestHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_propertiesHashMap, l_pageContext))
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
func BasketRequestHelper__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	BasketRequestHelper__clinit()
	var this int64 = jnew(jcid_BasketRequestHelper, jsize_BasketRequestHelper)
	_ = this
	BasketRequestHelper__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasketRequestHelper__m_getFormData_0(this int64) int64 {
	BasketRequestHelper__uset_id(this, jm_getParameter_1__hS(BasketRequestHelper__uget_request(this), jgetf_ID(BasketRequestHelper__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	BasketRequestHelper__uset_num(this, jm_getParameter_1__hS(BasketRequestHelper__uget_request(this), BasketData__sget_ITEMTOTALINBASKET()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasketRequestHelper__m_addItemToBasket_0(this int64) int64 {
	for {
		if jt(jb((jt(jb((BasketRequestHelper__uget_id(this) != 0))) && jt(jb((BasketRequestHelper__uget_num(this) != 0)))))) {
			var l_basket int64 = jm_getBasket_0(jm_getOrder_0(BasketRequestHelper__uget_weblisketSession(this)))
			_ = l_basket
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getItem_1__hS(jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0()), BasketRequestHelper__uget_id(this)) == 0))) {
				return 0
			}
			jm_addItem_2__hSS(l_basket, BasketRequestHelper__uget_id(this), BasketRequestHelper__uget_num(this))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasketRequestHelper__uget_logUtil(this), jr_literal(&jls_cb6dfd6768ea, "Successfully added item to Basket"), this, jr_literal(&jls_ba2cd161f381, "addItemToBasket()"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(BasketRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_ba2cd161f381, "addItemToBasket()"), l_e)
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
func BasketRequestHelper__m_removeItemFromBasket_0(this int64) int64 {
	for {
		if jt(jb((BasketRequestHelper__uget_id(this) != 0))) {
			var l_basket int64 = jm_getBasket_0(jm_getOrder_0(BasketRequestHelper__uget_weblisketSession(this)))
			_ = l_basket
			if (jexc != 0) {
				break
			}
			jm_removeItem_1__hS(l_basket, BasketRequestHelper__uget_id(this))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasketRequestHelper__uget_logUtil(this), jr_literal(&jls_b01a8638582f, "Successfully removed item from Basket"), this, jr_literal(&jls_0fec8f79d7b1, "removeItemFromBasket()"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(BasketRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_0fec8f79d7b1, "removeItemFromBasket()"), l_e)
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
func BasketRequestHelper__m_adjustBasket_0(this int64) int64 {
	for {
		var l_basket int64 = jm_getBasket_0(jm_getOrder_0(BasketRequestHelper__uget_weblisketSession(this)))
		_ = l_basket
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((BasketRequestHelper__uget_id(this) != 0))) && jt(jb((BasketRequestHelper__uget_num(this) != 0)))))) {
			jm_adjustItem_2__hSS(l_basket, BasketRequestHelper__uget_id(this), BasketRequestHelper__uget_num(this))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasketRequestHelper__uget_logUtil(this), jr_literal(&jls_3dbba5021c13, "Successfull Adjusted Basket"), this, jr_literal(&jls_bc15036a78ee, "adjustBasket()"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasketRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(BasketRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_bc15036a78ee, "adjustBasket()"), l_e)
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
var jls_cb6dfd6768ea int64 = 0
var jls_ba2cd161f381 int64 = 0
var jls_b01a8638582f int64 = 0
var jls_0fec8f79d7b1 int64 = 0
var jls_3dbba5021c13 int64 = 0
var jls_bc15036a78ee int64 = 0

