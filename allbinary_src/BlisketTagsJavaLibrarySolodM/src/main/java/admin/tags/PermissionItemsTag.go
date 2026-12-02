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
// jpackage admin.tags
// jclass PermissionItemsTag extends TableTag
var PermissionItemsTag__sinit int64 = 0
func PermissionItemsTag__clinit() int64 {
	if (PermissionItemsTag__sinit != 0) {
		return 0
	}
	PermissionItemsTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func PermissionItemsTag__initFields(this int64) int64 {
	return 0
	return 0
}
func PermissionItemsTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PermissionItemsTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, PermissionItemsHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, PermissionItemsRequestHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PermissionItemsTag__new_0() int64 {
	PermissionItemsTag__clinit()
	var this int64 = jnew(jcid_PermissionItemsTag, jsize_PermissionItemsTag)
	_ = this
	PermissionItemsTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

