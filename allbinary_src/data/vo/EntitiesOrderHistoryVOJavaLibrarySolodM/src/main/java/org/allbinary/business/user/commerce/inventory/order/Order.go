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
// jpackage org.allbinary.business.user.commerce.inventory.order
// jclass Order extends Object implements OrderInterface Serializable
// jfield Order basket paymentMethod shippingType storeName special id userComment userCancelComment storeComment storeCancelComment
var Order__sinit int64 = 0
func Order__clinit() int64 {
	if (Order__sinit != 0) {
		return 0
	}
	Order__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Order__initFields(this int64) int64 {
	return 0
	return 0
}
func Order__init_1(this int64, p_basket int64) int64 {
	var l_basket int64 = p_basket
	_ = l_basket
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Order__initFields(this)
	Order__uset_basket(this, l_basket)
	Order__uset_id(this, 0)
	Order__uset_shippingType(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Order__new_1(p_basket int64) int64 {
	Order__clinit()
	var this int64 = jnew(jcid_Order, jsize_Order)
	_ = this
	Order__init_1(this, p_basket)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Order__init_6(this int64, p_storeName int64, p_basket int64, p_id int64, p_shippingType int64, p_special int64, p_paymentMethod int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_basket int64 = p_basket
	_ = l_basket
	var l_id int64 = p_id
	_ = l_id
	var l_shippingType int64 = p_shippingType
	_ = l_shippingType
	var l_special int64 = p_special
	_ = l_special
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Order__initFields(this)
	Order__uset_storeName(this, l_storeName)
	Order__uset_basket(this, l_basket)
	Order__uset_id(this, l_id)
	Order__uset_shippingType(this, l_shippingType)
	Order__uset_special(this, l_special)
	Order__uset_paymentMethod(this, l_paymentMethod)
	return 0
	return 0
}
func Order__new_6(p_storeName int64, p_basket int64, p_id int64, p_shippingType int64, p_special int64, p_paymentMethod int64) int64 {
	Order__clinit()
	var this int64 = jnew(jcid_Order, jsize_Order)
	_ = this
	Order__init_6(this, p_storeName, p_basket, p_id, p_shippingType, p_special, p_paymentMethod)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Order__m_isIdValid_0(this int64) int64 {
	if jt(jb((jt(jb((jt(jb((jt(jb((jm_getId_0(this) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getId_0(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) == 0)))))) || jt(jb((jm_length_0(jm_getId_0(this)) > OrderHistoryData__sget_MAXIDLEN())))))) || jt(jnot(jm_isNumber_1__hO(StringValidationUtil__s_getInstance_0(), jm_getId_0(this))))))) {
		return 0
	}
	return 1
	return 0
	return 0
}
func Order__m_isValid_0(this int64) int64 {
	return 1
	return 0
	return 0
}
func Order__m_getIdValidationInfo_0(this int64) int64 {
	var l_EMPTY_STRING int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	_ = l_EMPTY_STRING
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((jt(jb((jt(jb((jm_getId_0(this) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getId_0(this), l_EMPTY_STRING) == 0)))))) || jt(jb((jm_length_0(jm_getId_0(this)) > OrderHistoryData__sget_MAXIDLEN())))))) || jt(jnot(jm_isNumber_1__hO(StringValidationUtil__s_getInstance_0(), jm_getId_0(this))))))) {
		return jr_concat(jr_concat(jr_literal(&jls_3c5cb8142884, "Please enter a valid order Id < "), jr_strOfLong(OrderHistoryData__sget_MAXIDLEN())), jr_literal(&jls_5329b833c19a, " digits in length.<br>"))
	}
	return l_EMPTY_STRING
	return 0
	return 0
}
func Order__m_setShippingMethod_1__pS(this int64, p_shippingType int64) int64 {
	var l_shippingType int64 = p_shippingType
	_ = l_shippingType
	Order__uset_shippingType(this, l_shippingType)
	return 0
	return 0
}
func Order__m_setPaymentMethod_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_paymentMethod(this, l_value)
	return 0
	return 0
}
func Order__m_setSpecial_1__pS(this int64, p_special int64) int64 {
	var l_special int64 = p_special
	_ = l_special
	Order__uset_special(this, l_special)
	return 0
	return 0
}
func Order__m_setId_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_id(this, l_value)
	return 0
	return 0
}
func Order__m_setStoreName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_storeName(this, l_value)
	return 0
	return 0
}
func Order__m_setUserComments_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_userComment(this, l_value)
	return 0
	return 0
}
func Order__m_setUserCancelComments_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_userCancelComment(this, l_value)
	return 0
	return 0
}
func Order__m_setStoreComments_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_storeComment(this, l_value)
	return 0
	return 0
}
func Order__m_setStoreCancelComments_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	Order__uset_storeCancelComment(this, l_value)
	return 0
	return 0
}
func Order__m_getBasket_0(this int64) int64 {
	return Order__uget_basket(this)
	return 0
	return 0
}
func Order__m_getShippingMethod_0(this int64) int64 {
	return Order__uget_shippingType(this)
	return 0
	return 0
}
func Order__m_getPaymentMethod_0(this int64) int64 {
	return Order__uget_paymentMethod(this)
	return 0
	return 0
}
func Order__m_getSpecial_0(this int64) int64 {
	return Order__uget_special(this)
	return 0
	return 0
}
func Order__m_getId_0(this int64) int64 {
	return Order__uget_id(this)
	return 0
	return 0
}
func Order__m_getStoreName_0(this int64) int64 {
	return Order__uget_storeName(this)
	return 0
	return 0
}
func Order__m_getUserComments_0(this int64) int64 {
	return Order__uget_userComment(this)
	return 0
	return 0
}
func Order__m_getUserCancelComments_0(this int64) int64 {
	return Order__uget_userCancelComment(this)
	return 0
	return 0
}
func Order__m_getStoreComments_0(this int64) int64 {
	return Order__uget_storeComment(this)
	return 0
	return 0
}
func Order__m_getStoreCancelComments_0(this int64) int64 {
	return Order__uget_storeCancelComment(this)
	return 0
	return 0
}
func Order__m_reviewOrder_1__pS(this int64, p_paymentMethod int64) int64 {
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	return jr_literal(&jls_eef23dcf801c, "Create your own Order.reviewOrder")
	return 0
	return 0
}
func Order__m_viewOrder_1__pS(this int64, p_paymentMethod int64) int64 {
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	return jr_literal(&jls_ec009685f160, "Create your own Order.viewOrder")
	return 0
	return 0
}
func Order__m_emailOrder_3__pSSO(this int64, p_userName int64, p_paymentMethod int64, p_storeFrontInterface int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	return jr_literal(&jls_cb72421bd0fe, "Create your own Order.emailOrder")
	return 0
	return 0
}
func Order__m_toHashMapOrder_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, PaymentData__sget_METHOD(), Order__uget_paymentMethod(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, ShippingMethodData__sget_NAME(), Order__uget_shippingType(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()), Order__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_SPECIAL(EntryData__s_getInstance_0()), Order__uget_special(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, OrderData__sget_ID(), Order__uget_id(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, OrderData__sget_CUSTOMERCOMMENT(), Order__uget_userComment(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, OrderData__sget_CUSTOMERCANCELCOMMENT(), Order__uget_userCancelComment(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, OrderData__sget_STORECOMMENT(), Order__uget_storeComment(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, OrderData__sget_STORECANCELCOMMENT(), Order__uget_storeCancelComment(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func Order__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMapOrder_0(this)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keySet)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	var l_node int64 = jm_createElement_1__hS(l_document, OrderData__sget_ORDER())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N73811 bool = true
		_ = jfirst_N73811
		for {
			if (!jfirst_N73811) {
				l_i = ji((l_i + 1))
			}
			jfirst_N73811 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_name int64 = jr_aget(l_keyArray, l_i)
			_ = l_name
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(l_hashMap, l_name)
			_ = l_value
			if (jexc != 0) {
				break
			}
			l_value = jm_getNonNull_1__hS(StringUtil__s_getInstance_0(), l_value)
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_3c5cb8142884 int64 = 0
var jls_5329b833c19a int64 = 0
var jls_eef23dcf801c int64 = 0
var jls_ec009685f160 int64 = 0
var jls_cb72421bd0fe int64 = 0

