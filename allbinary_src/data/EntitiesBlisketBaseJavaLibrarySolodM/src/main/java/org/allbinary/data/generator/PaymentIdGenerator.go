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
// jpackage org.allbinary.data.generator
// jclass PaymentIdGenerator extends UniqueIdGenerator
// jfield PaymentIdGenerator IDFILE
var PaymentIdGenerator__sinit int64 = 0
func PaymentIdGenerator__clinit() int64 {
	if (PaymentIdGenerator__sinit != 0) {
		return 0
	}
	PaymentIdGenerator__sinit = 1
	UniqueIdGenerator__clinit()
	return 0
	return 0
}
func PaymentIdGenerator__initFields(this int64) int64 {
	PaymentIdGenerator__uset_IDFILE(this, jr_literal(&jls_7b9506702e31, "paymentId"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentIdGenerator__init_0(this int64) int64 {
	UniqueIdGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentIdGenerator__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentIdGenerator__uget_IDFILE(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UniqueIdGenerator__sget_EXT())
	if (jexc != 0) {
		return 0
	}
	UniqueIdGenerator__m_setFile_2__hSS(this, jm_toString_0(l_stringBuffer), PaymentIdGenerator__uget_IDFILE(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentIdGenerator__new_0() int64 {
	PaymentIdGenerator__clinit()
	var this int64 = jnew(jcid_PaymentIdGenerator, jsize_PaymentIdGenerator)
	_ = this
	PaymentIdGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7b9506702e31 int64 = 0

