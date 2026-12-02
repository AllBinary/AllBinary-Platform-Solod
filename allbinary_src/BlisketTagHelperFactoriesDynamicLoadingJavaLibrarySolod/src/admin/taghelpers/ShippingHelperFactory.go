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
// jclass ShippingHelperFactory extends Object implements TagHelperFactoryInterface
var ShippingHelperFactory__sinit int64 = 0
var ShippingHelperFactory__sv_CLASSNAME int64 = 0
func ShippingHelperFactory__sget_CLASSNAME() int64 {
	ShippingHelperFactory__clinit()
	return ShippingHelperFactory__sv_CLASSNAME
	return 0
}
func ShippingHelperFactory__sset_CLASSNAME(v int64) int64 {
	ShippingHelperFactory__clinit()
	ShippingHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var ShippingHelperFactory__sv_FACTORYNAME int64 = 0
func ShippingHelperFactory__sget_FACTORYNAME() int64 {
	ShippingHelperFactory__clinit()
	return ShippingHelperFactory__sv_FACTORYNAME
	return 0
}
func ShippingHelperFactory__sset_FACTORYNAME(v int64) int64 {
	ShippingHelperFactory__clinit()
	ShippingHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func ShippingHelperFactory__clinit() int64 {
	if (ShippingHelperFactory__sinit != 0) {
		return 0
	}
	ShippingHelperFactory__sinit = 1
	Object__clinit()
	ShippingHelperFactory__sv_CLASSNAME = jr_literal(&jls_9ad471da8d44, "admin.taghelpers.ShippingHelper")
	ShippingHelperFactory__sv_FACTORYNAME = jr_literal(&jls_25f5696f909a, "ShippingHelperFactory")
	return 0
	return 0
}
func ShippingHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ShippingHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingHelperFactory__initFields(this)
	return 0
	return 0
}
func ShippingHelperFactory__new_0() int64 {
	ShippingHelperFactory__clinit()
	var this int64 = jnew(jcid_ShippingHelperFactory, jsize_ShippingHelperFactory)
	_ = this
	ShippingHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(ShippingHelperFactory__uget_FACTORYNAME(this), ShippingHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_9ad471da8d44 int64 = 0
var jls_25f5696f909a int64 = 0

