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
// jpackage org.allbinary.business.user.commerce.money.payment.types
// jclass TenderTypeFactory extends Object
// jfield TenderTypeFactory CREDITCARD CHECK ACH
var TenderTypeFactory__sinit int64 = 0
var TenderTypeFactory__sv_instance int64 = 0
func TenderTypeFactory__sget_instance() int64 {
	TenderTypeFactory__clinit()
	return TenderTypeFactory__sv_instance
	return 0
}
func TenderTypeFactory__sset_instance(v int64) int64 {
	TenderTypeFactory__clinit()
	TenderTypeFactory__sv_instance = v
	return v
	return 0
}
func TenderTypeFactory__clinit() int64 {
	if (TenderTypeFactory__sinit != 0) {
		return 0
	}
	TenderTypeFactory__sinit = 1
	Object__clinit()
	TenderTypeFactory__sv_instance = TenderTypeFactory__new_0()
	return 0
	return 0
}
func TenderTypeFactory__initFields(this int64) int64 {
	TenderTypeFactory__uset_CREDITCARD(this, TenderType__new_1(jr_literal(&jls_2daecda5d958, "Credit Card")))
	if (jexc != 0) {
		return 0
	}
	TenderTypeFactory__uset_CHECK(this, TenderType__new_1(jr_literal(&jls_7f9a9fcfb491, "Check")))
	if (jexc != 0) {
		return 0
	}
	TenderTypeFactory__uset_ACH(this, TenderType__new_1(jr_literal(&jls_83849b80c6f3, "Ach")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TenderTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TenderTypeFactory__initFields(this)
	return 0
}
func TenderTypeFactory__new_0() int64 {
	TenderTypeFactory__clinit()
	var this int64 = jnew(jcid_TenderTypeFactory, jsize_TenderTypeFactory)
	_ = this
	TenderTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TenderTypeFactory__s_getInstance_0() int64 {
	TenderTypeFactory__clinit()
	return TenderTypeFactory__sget_instance()
	return 0
	return 0
}
var jls_2daecda5d958 int64 = 0
var jls_7f9a9fcfb491 int64 = 0
var jls_83849b80c6f3 int64 = 0

