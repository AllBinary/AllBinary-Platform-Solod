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
// jpackage taghelpers
// jclass InventoryHelperFactory extends Object
var InventoryHelperFactory__sinit int64 = 0
var InventoryHelperFactory__sv_CLASSNAME int64 = 0
func InventoryHelperFactory__sget_CLASSNAME() int64 {
	InventoryHelperFactory__clinit()
	return InventoryHelperFactory__sv_CLASSNAME
	return 0
}
func InventoryHelperFactory__sset_CLASSNAME(v int64) int64 {
	InventoryHelperFactory__clinit()
	InventoryHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var InventoryHelperFactory__sv_FACTORYNAME int64 = 0
func InventoryHelperFactory__sget_FACTORYNAME() int64 {
	InventoryHelperFactory__clinit()
	return InventoryHelperFactory__sv_FACTORYNAME
	return 0
}
func InventoryHelperFactory__sset_FACTORYNAME(v int64) int64 {
	InventoryHelperFactory__clinit()
	InventoryHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func InventoryHelperFactory__clinit() int64 {
	if (InventoryHelperFactory__sinit != 0) {
		return 0
	}
	InventoryHelperFactory__sinit = 1
	Object__clinit()
	InventoryHelperFactory__sv_CLASSNAME = jr_literal(&jls_30f4c1154c98, "taghelpers.InventoryHelper")
	InventoryHelperFactory__sv_FACTORYNAME = jr_literal(&jls_f646221e8a8f, "taghelpers.InventoryHelperFactory")
	return 0
	return 0
}
func InventoryHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InventoryHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventoryHelperFactory__initFields(this)
	return 0
	return 0
}
func InventoryHelperFactory__new_0() int64 {
	InventoryHelperFactory__clinit()
	var this int64 = jnew(jcid_InventoryHelperFactory, jsize_InventoryHelperFactory)
	_ = this
	InventoryHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryHelperFactory__s_getInstance_2__pOO(p_hashMap int64, p_pageContext int64) int64 {
	InventoryHelperFactory__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(InventoryHelperFactory__uget_FACTORYNAME(0), InventoryHelperFactory__uget_CLASSNAME(0), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_30f4c1154c98 int64 = 0
var jls_f646221e8a8f int64 = 0

