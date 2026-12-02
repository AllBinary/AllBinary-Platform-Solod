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
// jpackage org.allbinary.business.user.commerce.inventory.item.custom
// jclass CustomItemData extends Object
var CustomItemData__sinit int64 = 0
var CustomItemData__sv_PACKAGE int64 = 0
func CustomItemData__sget_PACKAGE() int64 {
	CustomItemData__clinit()
	return CustomItemData__sv_PACKAGE
	return 0
}
func CustomItemData__sset_PACKAGE(v int64) int64 {
	CustomItemData__clinit()
	CustomItemData__sv_PACKAGE = v
	return v
	return 0
}
func CustomItemData__clinit() int64 {
	if (CustomItemData__sinit != 0) {
		return 0
	}
	CustomItemData__sinit = 1
	Object__clinit()
	CustomItemData__sv_PACKAGE = jr_literal(&jls_e6541afc8b5c, "CUSTOMITEM_PACKAGE")
	return 0
	return 0
}
func CustomItemData__initFields(this int64) int64 {
	return 0
	return 0
}
func CustomItemData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CustomItemData__initFields(this)
	return 0
}
func CustomItemData__new_0() int64 {
	CustomItemData__clinit()
	var this int64 = jnew(jcid_CustomItemData, jsize_CustomItemData)
	_ = this
	CustomItemData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_e6541afc8b5c int64 = 0

