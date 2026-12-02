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
// jpackage org.allbinary.business.user.commerce.inventory.item
// jclass ItemData extends Object
var ItemData__sinit int64 = 0
var ItemData__sv_ITEM int64 = 0
func ItemData__sget_ITEM() int64 {
	ItemData__clinit()
	return ItemData__sv_ITEM
	return 0
}
func ItemData__sset_ITEM(v int64) int64 {
	ItemData__clinit()
	ItemData__sv_ITEM = v
	return v
	return 0
}
func ItemData__clinit() int64 {
	if (ItemData__sinit != 0) {
		return 0
	}
	ItemData__sinit = 1
	Object__clinit()
	ItemData__sv_ITEM = jr_literal(&jls_7ad850dfb370, "ITEM")
	return 0
	return 0
}
func ItemData__initFields(this int64) int64 {
	return 0
	return 0
}
func ItemData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ItemData__initFields(this)
	return 0
}
func ItemData__new_0() int64 {
	ItemData__clinit()
	var this int64 = jnew(jcid_ItemData, jsize_ItemData)
	_ = this
	ItemData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7ad850dfb370 int64 = 0

