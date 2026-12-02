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
// jpackage org.allbinary.business.user.commerce.shipping
// jclass ShippingMethods extends Object implements ShippingMethodsInterface
// jfield ShippingMethods logUtil commonStrings shippingVector defaultShippingMethodInterface
var ShippingMethods__sinit int64 = 0
func ShippingMethods__clinit() int64 {
	if (ShippingMethods__sinit != 0) {
		return 0
	}
	ShippingMethods__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ShippingMethods__initFields(this int64) int64 {
	ShippingMethods__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ShippingMethods__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingMethods__init_2(this int64, p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingMethods__initFields(this)
	ShippingMethods__uset_defaultShippingMethodInterface(this, jm_getDefaultInstance_0(ShippingMethodsFactory__new_2(l_abeClientInformation, l_storeFrontInterface)))
	if (jexc != 0) {
		return 0
	}
	ShippingMethods__uset_shippingVector(this, jm_getInstance_0(ShippingMethodsFactory__new_2(l_abeClientInformation, l_storeFrontInterface)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingMethods__new_2(p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	ShippingMethods__clinit()
	var this int64 = jnew(jcid_ShippingMethods, jsize_ShippingMethods)
	_ = this
	ShippingMethods__init_2(this, p_abeClientInformation, p_storeFrontInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingMethods__m_get_0(this int64) int64 {
	return ShippingMethods__uget_shippingVector(this)
	return 0
	return 0
}
func ShippingMethods__m_getShippingInterface_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_shipping int64 = 0
	_ = l_shipping
	var l_size int64 = jm_size_0(ShippingMethods__uget_shippingVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70384 bool = true
		_ = jfirst_N70384
		for {
			if (!jfirst_N70384) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70384 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_shipping = jm_get_1__hI(ShippingMethods__uget_shippingVector(this), l_index)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(l_name, jm_getName_0(l_shipping)) == 0))) {
				return l_shipping
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_error int64 = jr_concat(jr_literal(&jls_48d0ab3d63f4, "Error Finding Shipping: "), l_name)
	_ = l_error
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SHIPPINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(ShippingMethods__uget_logUtil(this), jgetf_EXCEPTION(ShippingMethods__uget_commonStrings(this)), this, jr_literal(&jls_863d76d7d136, "getShippingInterface(String name)"))
		if (jexc != 0) {
			return 0
		}
	}
	jthrow(Exception__new_1(l_error))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingMethods__m_getDefault_0(this int64) int64 {
	return ShippingMethods__uget_defaultShippingMethodInterface(this)
	return 0
	return 0
}
var jls_48d0ab3d63f4 int64 = 0
var jls_863d76d7d136 int64 = 0

