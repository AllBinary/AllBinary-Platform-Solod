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
// jclass CheckType extends Object
// jfield CheckType types
var CheckType__sinit int64 = 0
func CheckType__clinit() int64 {
	if (CheckType__sinit != 0) {
		return 0
	}
	CheckType__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CheckType__initFields(this int64) int64 {
	CheckType__uset_types(this, jr_aput(jr_aput(jr_aput(jr_newArray(3), 0, jr_literal(&jls_7f9a9fcfb491, "Check")), 1, jr_literal(&jls_d65c7996c1a0, "Money Order")), 2, jr_literal(&jls_35b41e312944, "Cashiers Check")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CheckType__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CheckType__initFields(this)
	return 0
	return 0
}
func CheckType__new_0() int64 {
	CheckType__clinit()
	var this int64 = jnew(jcid_CheckType, jsize_CheckType)
	_ = this
	CheckType__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7f9a9fcfb491 int64 = 0
var jls_d65c7996c1a0 int64 = 0
var jls_35b41e312944 int64 = 0

