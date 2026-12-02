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
// jclass BillingAddressHelperFactory extends Object implements TagHelperFactoryInterface
var BillingAddressHelperFactory__sinit int64 = 0
var BillingAddressHelperFactory__sv_CLASSNAME int64 = 0
func BillingAddressHelperFactory__sget_CLASSNAME() int64 {
	BillingAddressHelperFactory__clinit()
	return BillingAddressHelperFactory__sv_CLASSNAME
	return 0
}
func BillingAddressHelperFactory__sset_CLASSNAME(v int64) int64 {
	BillingAddressHelperFactory__clinit()
	BillingAddressHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BillingAddressHelperFactory__sv_FACTORYNAME int64 = 0
func BillingAddressHelperFactory__sget_FACTORYNAME() int64 {
	BillingAddressHelperFactory__clinit()
	return BillingAddressHelperFactory__sv_FACTORYNAME
	return 0
}
func BillingAddressHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BillingAddressHelperFactory__clinit()
	BillingAddressHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BillingAddressHelperFactory__clinit() int64 {
	if (BillingAddressHelperFactory__sinit != 0) {
		return 0
	}
	BillingAddressHelperFactory__sinit = 1
	Object__clinit()
	BillingAddressHelperFactory__sv_CLASSNAME = jr_literal(&jls_0022e61b6e34, "admin.taghelpers.BillingAddressHelper")
	BillingAddressHelperFactory__sv_FACTORYNAME = jr_literal(&jls_bf5df027e7c2, "BillingAddressHelperFactory")
	return 0
	return 0
}
func BillingAddressHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BillingAddressHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BillingAddressHelperFactory__initFields(this)
	return 0
	return 0
}
func BillingAddressHelperFactory__new_0() int64 {
	BillingAddressHelperFactory__clinit()
	var this int64 = jnew(jcid_BillingAddressHelperFactory, jsize_BillingAddressHelperFactory)
	_ = this
	BillingAddressHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BillingAddressHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BillingAddressHelperFactory__uget_FACTORYNAME(this), BillingAddressHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_0022e61b6e34 int64 = 0
var jls_bf5df027e7c2 int64 = 0

