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
// jpackage org.allbinary.business.installer
// jclass Portion extends Object
// jfield Portion current total
var Portion__sinit int64 = 0
func Portion__clinit() int64 {
	if (Portion__sinit != 0) {
		return 0
	}
	Portion__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Portion__initFields(this int64) int64 {
	return 0
	return 0
}
func Portion__init_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Portion__initFields(this)
	Portion__uset_current(this, jm_get_1__hS(l_hashMap, jr_literal(&jls_a3b445a9a9ee, "current")))
	if (jexc != 0) {
		return 0
	}
	Portion__uset_total(this, jm_get_1__hS(l_hashMap, jr_literal(&jls_d6f0a25451b7, "total")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Portion__new_1(p_hashMap int64) int64 {
	Portion__clinit()
	var this int64 = jnew(jcid_Portion, jsize_Portion)
	_ = this
	Portion__init_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Portion__m_getCurrent_0(this int64) int64 {
	return Portion__uget_current(this)
	return 0
	return 0
}
func Portion__m_getTotal_0(this int64) int64 {
	return Portion__uget_total(this)
	return 0
	return 0
}
var jls_a3b445a9a9ee int64 = 0
var jls_d6f0a25451b7 int64 = 0

