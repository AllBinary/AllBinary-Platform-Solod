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
// jpackage admin.taghelpers
// jclass InventoryRequestHelperFactory extends Object implements TagHelperFactoryInterface
var InventoryRequestHelperFactory__sinit int64 = 0
var InventoryRequestHelperFactory__sv_CLASSNAME int64 = 0
func InventoryRequestHelperFactory__sget_CLASSNAME() int64 {
	InventoryRequestHelperFactory__clinit()
	return InventoryRequestHelperFactory__sv_CLASSNAME
	return 0
}
func InventoryRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	InventoryRequestHelperFactory__clinit()
	InventoryRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var InventoryRequestHelperFactory__sv_FACTORYNAME int64 = 0
func InventoryRequestHelperFactory__sget_FACTORYNAME() int64 {
	InventoryRequestHelperFactory__clinit()
	return InventoryRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func InventoryRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	InventoryRequestHelperFactory__clinit()
	InventoryRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func InventoryRequestHelperFactory__clinit() int64 {
	if (InventoryRequestHelperFactory__sinit != 0) {
		return 0
	}
	InventoryRequestHelperFactory__sinit = 1
	Object__clinit()
	InventoryRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_2be7b315e5a3, "admin.taghelpers.InventoryRequestHelper")
	InventoryRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_6be3cd92d60b, "InventoryRequestHelperFactory")
	return 0
	return 0
}
func InventoryRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InventoryRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventoryRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func InventoryRequestHelperFactory__new_0() int64 {
	InventoryRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_InventoryRequestHelperFactory, jsize_InventoryRequestHelperFactory)
	_ = this
	InventoryRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(InventoryRequestHelperFactory__uget_FACTORYNAME(this), InventoryRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_2be7b315e5a3 int64 = 0
var jls_6be3cd92d60b int64 = 0

