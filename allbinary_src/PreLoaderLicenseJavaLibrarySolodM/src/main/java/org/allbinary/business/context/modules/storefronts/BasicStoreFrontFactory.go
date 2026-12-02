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
// jpackage org.allbinary.business.context.modules.storefronts
// jclass BasicStoreFrontFactory extends Object
// jfield BasicStoreFrontFactory logUtil
var BasicStoreFrontFactory__sinit int64 = 0
var BasicStoreFrontFactory__sv_instance int64 = 0
func BasicStoreFrontFactory__sget_instance() int64 {
	BasicStoreFrontFactory__clinit()
	return BasicStoreFrontFactory__sv_instance
	return 0
}
func BasicStoreFrontFactory__sset_instance(v int64) int64 {
	BasicStoreFrontFactory__clinit()
	BasicStoreFrontFactory__sv_instance = v
	return v
	return 0
}
func BasicStoreFrontFactory__clinit() int64 {
	if (BasicStoreFrontFactory__sinit != 0) {
		return 0
	}
	BasicStoreFrontFactory__sinit = 1
	Object__clinit()
	BasicStoreFrontFactory__sv_instance = BasicStoreFrontFactory__new_0()
	return 0
	return 0
}
func BasicStoreFrontFactory__initFields(this int64) int64 {
	BasicStoreFrontFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicStoreFrontFactory__s_getInstance_0() int64 {
	BasicStoreFrontFactory__clinit()
	return BasicStoreFrontFactory__sget_instance()
	return 0
	return 0
}
func BasicStoreFrontFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicStoreFrontFactory__initFields(this)
	return 0
	return 0
}
func BasicStoreFrontFactory__new_0() int64 {
	BasicStoreFrontFactory__clinit()
	var this int64 = jnew(jcid_BasicStoreFrontFactory, jsize_BasicStoreFrontFactory)
	_ = this
	BasicStoreFrontFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicStoreFrontFactory__m_getInstance_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_storeFronts int64 = BasicStoreFrontsEntity__new_0()
		_ = l_storeFronts
		if (jexc != 0) {
			break
		}
		return jm_getStoreFrontInterface_1__hS(l_storeFronts, l_storeName)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(BasicStoreFrontFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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

