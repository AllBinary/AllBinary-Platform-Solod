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
// jclass ShippingAddressHelperFactory extends Object implements TagHelperFactoryInterface
var ShippingAddressHelperFactory__sinit int64 = 0
var ShippingAddressHelperFactory__sv_CLASSNAME int64 = 0
func ShippingAddressHelperFactory__sget_CLASSNAME() int64 {
	ShippingAddressHelperFactory__clinit()
	return ShippingAddressHelperFactory__sv_CLASSNAME
	return 0
}
func ShippingAddressHelperFactory__sset_CLASSNAME(v int64) int64 {
	ShippingAddressHelperFactory__clinit()
	ShippingAddressHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var ShippingAddressHelperFactory__sv_FACTORYNAME int64 = 0
func ShippingAddressHelperFactory__sget_FACTORYNAME() int64 {
	ShippingAddressHelperFactory__clinit()
	return ShippingAddressHelperFactory__sv_FACTORYNAME
	return 0
}
func ShippingAddressHelperFactory__sset_FACTORYNAME(v int64) int64 {
	ShippingAddressHelperFactory__clinit()
	ShippingAddressHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func ShippingAddressHelperFactory__clinit() int64 {
	if (ShippingAddressHelperFactory__sinit != 0) {
		return 0
	}
	ShippingAddressHelperFactory__sinit = 1
	Object__clinit()
	ShippingAddressHelperFactory__sv_CLASSNAME = jr_literal(&jls_47b61671a10b, "admin.taghelpers.ShippingAddressHelper")
	ShippingAddressHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1b3c97cbb8e6, "ShippingAddressHelperFactory")
	return 0
	return 0
}
func ShippingAddressHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ShippingAddressHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingAddressHelperFactory__initFields(this)
	return 0
	return 0
}
func ShippingAddressHelperFactory__new_0() int64 {
	ShippingAddressHelperFactory__clinit()
	var this int64 = jnew(jcid_ShippingAddressHelperFactory, jsize_ShippingAddressHelperFactory)
	_ = this
	ShippingAddressHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingAddressHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(ShippingAddressHelperFactory__uget_FACTORYNAME(this), ShippingAddressHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_47b61671a10b int64 = 0
var jls_1b3c97cbb8e6 int64 = 0

