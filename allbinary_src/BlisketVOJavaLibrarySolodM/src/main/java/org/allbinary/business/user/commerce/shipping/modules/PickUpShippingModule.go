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
// jclass PickUpShippingModule extends Object implements ShippingInterface
// jfield PickUpShippingModule commonStrings name description
var PickUpShippingModule__sinit int64 = 0
func PickUpShippingModule__clinit() int64 {
	if (PickUpShippingModule__sinit != 0) {
		return 0
	}
	PickUpShippingModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PickUpShippingModule__initFields(this int64) int64 {
	PickUpShippingModule__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PickUpShippingModule__uset_name(this, jr_literal(&jls_ca90db5baddc, "No Shipping (For Pickup Orders Only)"))
	if (jexc != 0) {
		return 0
	}
	PickUpShippingModule__uset_description(this, jr_literal(&jls_fdbe3cf9a2d4, "This shipping method is for pickup orders only."))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PickUpShippingModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PickUpShippingModule__initFields(this)
	return 0
	return 0
}
func PickUpShippingModule__new_0() int64 {
	PickUpShippingModule__clinit()
	var this int64 = jnew(jcid_PickUpShippingModule, jsize_PickUpShippingModule)
	_ = this
	PickUpShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PickUpShippingModule__m_getCost_1__pO(this int64, p_order int64) int64 {
	var l_order int64 = p_order
	_ = l_order
	return Money__new_0()
	return 0
	return 0
}
func PickUpShippingModule__m_getDescription_0(this int64) int64 {
	return PickUpShippingModule__uget_description(this)
	return 0
	return 0
}
func PickUpShippingModule__m_getName_0(this int64) int64 {
	return PickUpShippingModule__uget_name(this)
	return 0
	return 0
}
var jls_ca90db5baddc int64 = 0
var jls_fdbe3cf9a2d4 int64 = 0

