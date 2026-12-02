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
// jpackage org.allbinary.business.user.group
// jclass GroupData extends Object
var GroupData__sinit int64 = 0
var GroupData__sv_NAME int64 = 0
func GroupData__sget_NAME() int64 {
	GroupData__clinit()
	return GroupData__sv_NAME
	return 0
}
func GroupData__sset_NAME(v int64) int64 {
	GroupData__clinit()
	GroupData__sv_NAME = v
	return v
	return 0
}
func GroupData__clinit() int64 {
	if (GroupData__sinit != 0) {
		return 0
	}
	GroupData__sinit = 1
	Object__clinit()
	GroupData__sv_NAME = jr_literal(&jls_a9be6e5941d6, "GROUP_NAME")
	return 0
	return 0
}
func GroupData__initFields(this int64) int64 {
	return 0
	return 0
}
func GroupData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GroupData__initFields(this)
	return 0
	return 0
}
func GroupData__new_0() int64 {
	GroupData__clinit()
	var this int64 = jnew(jcid_GroupData, jsize_GroupData)
	_ = this
	GroupData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_a9be6e5941d6 int64 = 0

