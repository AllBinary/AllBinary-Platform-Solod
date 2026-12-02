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
// jpackage org.allbinary.business.user.commerce.inventory.item.permission
// jclass PermissionItemData extends Object
var PermissionItemData__sinit int64 = 0
var PermissionItemData__sv_WHO int64 = 0
func PermissionItemData__sget_WHO() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_WHO
	return 0
}
func PermissionItemData__sset_WHO(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_WHO = v
	return v
	return 0
}
var PermissionItemData__sv_WHAT int64 = 0
func PermissionItemData__sget_WHAT() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_WHAT
	return 0
}
func PermissionItemData__sset_WHAT(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_WHAT = v
	return v
	return 0
}
var PermissionItemData__sv_TYPE int64 = 0
func PermissionItemData__sget_TYPE() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_TYPE
	return 0
}
func PermissionItemData__sset_TYPE(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_TYPE = v
	return v
	return 0
}
var PermissionItemData__sv_START_TIME int64 = 0
func PermissionItemData__sget_START_TIME() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_START_TIME
	return 0
}
func PermissionItemData__sset_START_TIME(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_START_TIME = v
	return v
	return 0
}
var PermissionItemData__sv_END_TIME int64 = 0
func PermissionItemData__sget_END_TIME() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_END_TIME
	return 0
}
func PermissionItemData__sset_END_TIME(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_END_TIME = v
	return v
	return 0
}
var PermissionItemData__sv_REMOTE_ADDR int64 = 0
func PermissionItemData__sget_REMOTE_ADDR() int64 {
	PermissionItemData__clinit()
	return PermissionItemData__sv_REMOTE_ADDR
	return 0
}
func PermissionItemData__sset_REMOTE_ADDR(v int64) int64 {
	PermissionItemData__clinit()
	PermissionItemData__sv_REMOTE_ADDR = v
	return v
	return 0
}
func PermissionItemData__clinit() int64 {
	if (PermissionItemData__sinit != 0) {
		return 0
	}
	PermissionItemData__sinit = 1
	Object__clinit()
	PermissionItemData__sv_WHO = jr_literal(&jls_0c7cb47e9f3a, "PERMISSIONSITEM_WHO")
	PermissionItemData__sv_WHAT = jr_literal(&jls_6c089c93e87d, "PERMISSIONSITEM_WHAT")
	PermissionItemData__sv_TYPE = jr_literal(&jls_d52a9fa45360, "PERMISSIONSITEM_TYPE")
	PermissionItemData__sv_START_TIME = jr_literal(&jls_b31a9023a053, "PERMISSIONSITEM_START_TIME")
	PermissionItemData__sv_END_TIME = jr_literal(&jls_444a307379d1, "PERMISSIONSITEM_END_TIME")
	PermissionItemData__sv_REMOTE_ADDR = jr_literal(&jls_335d12978487, "PERMISSIONSITEM_REMOTE_ADDR")
	return 0
	return 0
}
func PermissionItemData__initFields(this int64) int64 {
	return 0
	return 0
}
func PermissionItemData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return PermissionItemData__initFields(this)
	return 0
}
func PermissionItemData__new_0() int64 {
	PermissionItemData__clinit()
	var this int64 = jnew(jcid_PermissionItemData, jsize_PermissionItemData)
	_ = this
	PermissionItemData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_0c7cb47e9f3a int64 = 0
var jls_6c089c93e87d int64 = 0
var jls_d52a9fa45360 int64 = 0
var jls_b31a9023a053 int64 = 0
var jls_444a307379d1 int64 = 0
var jls_335d12978487 int64 = 0

