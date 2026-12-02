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
// jpackage org.allbinary.business.forward
// jclass ForwardData extends Object
// jfield ForwardData PAGE NAME VALUE
var ForwardData__sinit int64 = 0
var ForwardData__sv_instance int64 = 0
func ForwardData__sget_instance() int64 {
	ForwardData__clinit()
	return ForwardData__sv_instance
	return 0
}
func ForwardData__sset_instance(v int64) int64 {
	ForwardData__clinit()
	ForwardData__sv_instance = v
	return v
	return 0
}
func ForwardData__clinit() int64 {
	if (ForwardData__sinit != 0) {
		return 0
	}
	ForwardData__sinit = 1
	Object__clinit()
	ForwardData__sv_instance = ForwardData__new_0()
	return 0
	return 0
}
func ForwardData__initFields(this int64) int64 {
	ForwardData__uset_PAGE(this, jr_literal(&jls_a510eadcad1c, "FORWARD_PAGE"))
	if (jexc != 0) {
		return 0
	}
	ForwardData__uset_NAME(this, jr_literal(&jls_6923c2c38ad0, "FORWARD_NAME"))
	if (jexc != 0) {
		return 0
	}
	ForwardData__uset_VALUE(this, jr_literal(&jls_809a7b027c6a, "FORWARD_VALUE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ForwardData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ForwardData__initFields(this)
	return 0
	return 0
}
func ForwardData__new_0() int64 {
	ForwardData__clinit()
	var this int64 = jnew(jcid_ForwardData, jsize_ForwardData)
	_ = this
	ForwardData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ForwardData__s_getInstance_0() int64 {
	ForwardData__clinit()
	return ForwardData__sget_instance()
	return 0
	return 0
}
var jls_a510eadcad1c int64 = 0
var jls_6923c2c38ad0 int64 = 0
var jls_809a7b027c6a int64 = 0

