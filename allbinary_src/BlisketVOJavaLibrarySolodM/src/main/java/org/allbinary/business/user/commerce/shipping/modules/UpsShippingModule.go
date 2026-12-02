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
// jclass UpsShippingModule extends Object implements ShippingInterface
// jfield UpsShippingModule name description
var UpsShippingModule__sinit int64 = 0
func UpsShippingModule__clinit() int64 {
	if (UpsShippingModule__sinit != 0) {
		return 0
	}
	UpsShippingModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UpsShippingModule__initFields(this int64) int64 {
	UpsShippingModule__uset_name(this, jr_literal(&jls_99c6db8825cb, "UPS"))
	if (jexc != 0) {
		return 0
	}
	UpsShippingModule__uset_description(this, jr_literal(&jls_f08fd4b3bfad, "Brown Mail"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UpsShippingModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UpsShippingModule__initFields(this)
	return 0
	return 0
}
func UpsShippingModule__new_0() int64 {
	UpsShippingModule__clinit()
	var this int64 = jnew(jcid_UpsShippingModule, jsize_UpsShippingModule)
	_ = this
	UpsShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UpsShippingModule__m_getCost_1__pO(this int64, p_order int64) int64 {
	var l_order int64 = p_order
	_ = l_order
	return Money__new_0()
	return 0
	return 0
}
func UpsShippingModule__m_getDescription_0(this int64) int64 {
	return UpsShippingModule__uget_description(this)
	return 0
	return 0
}
func UpsShippingModule__m_getName_0(this int64) int64 {
	return UpsShippingModule__uget_name(this)
	return 0
	return 0
}
var jls_99c6db8825cb int64 = 0
var jls_f08fd4b3bfad int64 = 0

