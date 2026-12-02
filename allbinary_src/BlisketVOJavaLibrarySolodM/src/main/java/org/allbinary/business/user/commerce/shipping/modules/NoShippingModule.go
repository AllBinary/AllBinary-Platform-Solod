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
// jpackage org.allbinary.business.user.commerce.shipping.modules
// jclass NoShippingModule extends Object implements ShippingInterface
// jfield NoShippingModule commonStrings name description
var NoShippingModule__sinit int64 = 0
func NoShippingModule__clinit() int64 {
	if (NoShippingModule__sinit != 0) {
		return 0
	}
	NoShippingModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func NoShippingModule__initFields(this int64) int64 {
	NoShippingModule__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	NoShippingModule__uset_name(this, jr_literal(&jls_6b98f1659331, "No Shipping"))
	if (jexc != 0) {
		return 0
	}
	NoShippingModule__uset_description(this, jr_literal(&jls_80b2a096a9f7, "This shipping method is for items that are not shipped."))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NoShippingModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NoShippingModule__initFields(this)
	return 0
	return 0
}
func NoShippingModule__new_0() int64 {
	NoShippingModule__clinit()
	var this int64 = jnew(jcid_NoShippingModule, jsize_NoShippingModule)
	_ = this
	NoShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoShippingModule__m_getCost_1__pO(this int64, p_order int64) int64 {
	var l_order int64 = p_order
	_ = l_order
	return Money__new_0()
	return 0
	return 0
}
func NoShippingModule__m_getDescription_0(this int64) int64 {
	return NoShippingModule__uget_description(this)
	return 0
	return 0
}
func NoShippingModule__m_getName_0(this int64) int64 {
	return NoShippingModule__uget_name(this)
	return 0
	return 0
}
var jls_6b98f1659331 int64 = 0
var jls_80b2a096a9f7 int64 = 0

