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
// jpackage org.allbinary.data.tables.context.module.storefronts
// jclass StoreFrontsEntityFactory extends Object
// jfield StoreFrontsEntityFactory logUtil
var StoreFrontsEntityFactory__sinit int64 = 0
var StoreFrontsEntityFactory__sv_instance int64 = 0
func StoreFrontsEntityFactory__sget_instance() int64 {
	StoreFrontsEntityFactory__clinit()
	return StoreFrontsEntityFactory__sv_instance
	return 0
}
func StoreFrontsEntityFactory__sset_instance(v int64) int64 {
	StoreFrontsEntityFactory__clinit()
	StoreFrontsEntityFactory__sv_instance = v
	return v
	return 0
}
func StoreFrontsEntityFactory__clinit() int64 {
	if (StoreFrontsEntityFactory__sinit != 0) {
		return 0
	}
	StoreFrontsEntityFactory__sinit = 1
	Object__clinit()
	StoreFrontsEntityFactory__sv_instance = StoreFrontsEntityFactory__new_0()
	return 0
	return 0
}
func StoreFrontsEntityFactory__initFields(this int64) int64 {
	StoreFrontsEntityFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsEntityFactory__s_getInstance_0() int64 {
	StoreFrontsEntityFactory__clinit()
	return StoreFrontsEntityFactory__sget_instance()
	return 0
	return 0
}
func StoreFrontsEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontsEntityFactory__initFields(this)
	return 0
	return 0
}
func StoreFrontsEntityFactory__new_0() int64 {
	StoreFrontsEntityFactory__clinit()
	var this int64 = jnew(jcid_StoreFrontsEntityFactory, jsize_StoreFrontsEntityFactory)
	_ = this
	StoreFrontsEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontsEntityFactory__m_getStoreFrontsEntityInstance_0(this int64) int64 {
	for {
		return StoreFrontsEntity__new_0()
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
			jm_put_4__hSOSU(StoreFrontsEntityFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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

