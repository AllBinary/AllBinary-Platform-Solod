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
// jpackage org.allbinary.business.user.commerce.inventory
// jclass InventoryData extends Object
var InventoryData__sinit int64 = 0
var InventoryData__sv_INVENTORY int64 = 0
func InventoryData__sget_INVENTORY() int64 {
	InventoryData__clinit()
	return InventoryData__sv_INVENTORY
	return 0
}
func InventoryData__sset_INVENTORY(v int64) int64 {
	InventoryData__clinit()
	InventoryData__sv_INVENTORY = v
	return v
	return 0
}
func InventoryData__clinit() int64 {
	if (InventoryData__sinit != 0) {
		return 0
	}
	InventoryData__sinit = 1
	Object__clinit()
	InventoryData__sv_INVENTORY = jr_literal(&jls_0ca496a488e3, "INVENTORY")
	return 0
	return 0
}
func InventoryData__initFields(this int64) int64 {
	return 0
	return 0
}
func InventoryData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InventoryData__initFields(this)
	return 0
}
func InventoryData__new_0() int64 {
	InventoryData__clinit()
	var this int64 = jnew(jcid_InventoryData, jsize_InventoryData)
	_ = this
	InventoryData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_0ca496a488e3 int64 = 0

