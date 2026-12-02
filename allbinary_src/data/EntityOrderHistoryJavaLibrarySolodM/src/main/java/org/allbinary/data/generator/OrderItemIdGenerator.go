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
// jclass OrderItemIdGenerator extends UniqueIdGenerator
// jfield OrderItemIdGenerator IDFILE
var OrderItemIdGenerator__sinit int64 = 0
func OrderItemIdGenerator__clinit() int64 {
	if (OrderItemIdGenerator__sinit != 0) {
		return 0
	}
	OrderItemIdGenerator__sinit = 1
	UniqueIdGenerator__clinit()
	return 0
	return 0
}
func OrderItemIdGenerator__initFields(this int64) int64 {
	OrderItemIdGenerator__uset_IDFILE(this, jr_literal(&jls_5b3c0ca7667b, "orderitemId.unq"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderItemIdGenerator__init_0(this int64) int64 {
	UniqueIdGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderItemIdGenerator__initFields(this)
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
	jm_append_1__hS(l_stringBuffer, OrderItemIdGenerator__uget_IDFILE(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UniqueIdGenerator__sget_EXT())
	if (jexc != 0) {
		return 0
	}
	UniqueIdGenerator__m_setFile_2__hSS(this, jm_toString_0(l_stringBuffer), OrderItemIdGenerator__uget_IDFILE(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderItemIdGenerator__new_0() int64 {
	OrderItemIdGenerator__clinit()
	var this int64 = jnew(jcid_OrderItemIdGenerator, jsize_OrderItemIdGenerator)
	_ = this
	OrderItemIdGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_5b3c0ca7667b int64 = 0

