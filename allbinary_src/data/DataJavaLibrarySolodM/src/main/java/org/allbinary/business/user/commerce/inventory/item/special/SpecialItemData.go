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
// jpackage org.allbinary.business.user.commerce.inventory.item.special
// jclass SpecialItemData extends Object
var SpecialItemData__sinit int64 = 0
var SpecialItemData__sv_START_TIME int64 = 0
func SpecialItemData__sget_START_TIME() int64 {
	SpecialItemData__clinit()
	return SpecialItemData__sv_START_TIME
	return 0
}
func SpecialItemData__sset_START_TIME(v int64) int64 {
	SpecialItemData__clinit()
	SpecialItemData__sv_START_TIME = v
	return v
	return 0
}
var SpecialItemData__sv_END_TIME int64 = 0
func SpecialItemData__sget_END_TIME() int64 {
	SpecialItemData__clinit()
	return SpecialItemData__sv_END_TIME
	return 0
}
func SpecialItemData__sset_END_TIME(v int64) int64 {
	SpecialItemData__clinit()
	SpecialItemData__sv_END_TIME = v
	return v
	return 0
}
func SpecialItemData__clinit() int64 {
	if (SpecialItemData__sinit != 0) {
		return 0
	}
	SpecialItemData__sinit = 1
	Object__clinit()
	SpecialItemData__sv_START_TIME = jr_literal(&jls_b110d3d8352d, "SPECIALITEM_START_TIME")
	SpecialItemData__sv_END_TIME = jr_literal(&jls_bbb149082a83, "SPECIALITEM_END_TIME")
	return 0
	return 0
}
func SpecialItemData__initFields(this int64) int64 {
	return 0
	return 0
}
func SpecialItemData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SpecialItemData__initFields(this)
	return 0
}
func SpecialItemData__new_0() int64 {
	SpecialItemData__clinit()
	var this int64 = jnew(jcid_SpecialItemData, jsize_SpecialItemData)
	_ = this
	SpecialItemData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_b110d3d8352d int64 = 0
var jls_bbb149082a83 int64 = 0

