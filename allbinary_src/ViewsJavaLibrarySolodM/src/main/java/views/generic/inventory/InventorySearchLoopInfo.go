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
// jpackage views.generic.inventory
// jclass InventorySearchLoopInfo extends Object
// jfield InventorySearchLoopInfo lastPage currentPage numberOfResultsOnCurrentPage numberOfResults CURRENT NUM LAST
var InventorySearchLoopInfo__sinit int64 = 0
func InventorySearchLoopInfo__clinit() int64 {
	if (InventorySearchLoopInfo__sinit != 0) {
		return 0
	}
	InventorySearchLoopInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InventorySearchLoopInfo__initFields(this int64) int64 {
	InventorySearchLoopInfo__uset_lastPage(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_currentPage(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_numberOfResultsOnCurrentPage(this, 0)
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_numberOfResults(this, 0)
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_CURRENT(this, jr_literal(&jls_2b6c1cccdf7e, "current: "))
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_NUM(this, jr_literal(&jls_848b78002788, " num: "))
	if (jexc != 0) {
		return 0
	}
	InventorySearchLoopInfo__uset_LAST(this, jr_literal(&jls_d74374d20e0d, " last: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventorySearchLoopInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InventorySearchLoopInfo__initFields(this)
	return 0
}
func InventorySearchLoopInfo__new_0() int64 {
	InventorySearchLoopInfo__clinit()
	var this int64 = jnew(jcid_InventorySearchLoopInfo, jsize_InventorySearchLoopInfo)
	_ = this
	InventorySearchLoopInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventorySearchLoopInfo__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InventorySearchLoopInfo__uget_CURRENT(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, InventorySearchLoopInfo__uget_currentPage(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InventorySearchLoopInfo__uget_NUM(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, InventorySearchLoopInfo__uget_numberOfResults(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InventorySearchLoopInfo__uget_LAST(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, InventorySearchLoopInfo__uget_lastPage(this))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
var jls_2b6c1cccdf7e int64 = 0
var jls_848b78002788 int64 = 0
var jls_d74374d20e0d int64 = 0

