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
// jclass UspsShippingModule extends Object implements ShippingInterface
// jfield UspsShippingModule name description
var UspsShippingModule__sinit int64 = 0
func UspsShippingModule__clinit() int64 {
	if (UspsShippingModule__sinit != 0) {
		return 0
	}
	UspsShippingModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UspsShippingModule__initFields(this int64) int64 {
	UspsShippingModule__uset_name(this, jr_literal(&jls_c82ce24a40aa, "USPS"))
	if (jexc != 0) {
		return 0
	}
	UspsShippingModule__uset_description(this, jr_literal(&jls_d98b531aedf5, "Snail Mail"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UspsShippingModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UspsShippingModule__initFields(this)
	return 0
	return 0
}
func UspsShippingModule__new_0() int64 {
	UspsShippingModule__clinit()
	var this int64 = jnew(jcid_UspsShippingModule, jsize_UspsShippingModule)
	_ = this
	UspsShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UspsShippingModule__m_getCost_1__pO(this int64, p_order int64) int64 {
	var l_order int64 = p_order
	_ = l_order
	return Money__new_0()
	return 0
	return 0
}
func UspsShippingModule__m_getDescription_0(this int64) int64 {
	return UspsShippingModule__uget_description(this)
	return 0
	return 0
}
func UspsShippingModule__m_getName_0(this int64) int64 {
	return UspsShippingModule__uget_name(this)
	return 0
	return 0
}
var jls_c82ce24a40aa int64 = 0
var jls_d98b531aedf5 int64 = 0

