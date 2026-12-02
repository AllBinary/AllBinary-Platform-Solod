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
// jpackage org.allbinary.data.tables.user.commerce.inventory.item
// jclass InventoryEntityFactory extends Object
// jfield InventoryEntityFactory logUtil
var InventoryEntityFactory__sinit int64 = 0
var InventoryEntityFactory__sv_instance int64 = 0
func InventoryEntityFactory__sget_instance() int64 {
	InventoryEntityFactory__clinit()
	return InventoryEntityFactory__sv_instance
	return 0
}
func InventoryEntityFactory__sset_instance(v int64) int64 {
	InventoryEntityFactory__clinit()
	InventoryEntityFactory__sv_instance = v
	return v
	return 0
}
func InventoryEntityFactory__clinit() int64 {
	if (InventoryEntityFactory__sinit != 0) {
		return 0
	}
	InventoryEntityFactory__sinit = 1
	Object__clinit()
	InventoryEntityFactory__sv_instance = InventoryEntityFactory__new_0()
	return 0
	return 0
}
func InventoryEntityFactory__initFields(this int64) int64 {
	InventoryEntityFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryEntityFactory__s_getInstance_0() int64 {
	InventoryEntityFactory__clinit()
	return InventoryEntityFactory__sget_instance()
	return 0
	return 0
}
func InventoryEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventoryEntityFactory__initFields(this)
	return 0
	return 0
}
func InventoryEntityFactory__new_0() int64 {
	InventoryEntityFactory__clinit()
	var this int64 = jnew(jcid_InventoryEntityFactory, jsize_InventoryEntityFactory)
	_ = this
	InventoryEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryEntityFactory__m_getInventoryEntityInstance_0(this int64) int64 {
	for {
		return InventoryEntity__new_0()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryEntityFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_2abe13fae6f5, "getInventoryEntityInstance()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2abe13fae6f5 int64 = 0

