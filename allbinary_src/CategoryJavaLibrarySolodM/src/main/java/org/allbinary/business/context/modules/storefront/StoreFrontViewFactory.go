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
// jpackage org.allbinary.business.context.modules.storefront
// jclass StoreFrontViewFactory extends Object
// jfield StoreFrontViewFactory logUtil
var StoreFrontViewFactory__sinit int64 = 0
func StoreFrontViewFactory__clinit() int64 {
	if (StoreFrontViewFactory__sinit != 0) {
		return 0
	}
	StoreFrontViewFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreFrontViewFactory__initFields(this int64) int64 {
	StoreFrontViewFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontViewFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontViewFactory__initFields(this)
	return 0
	return 0
}
func StoreFrontViewFactory__new_0() int64 {
	StoreFrontViewFactory__clinit()
	var this int64 = jnew(jcid_StoreFrontViewFactory, jsize_StoreFrontViewFactory)
	_ = this
	StoreFrontViewFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontViewFactory__s_getInstance_1__pS(p_storeName int64) int64 {
	StoreFrontViewFactory__clinit()
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_storeFronts int64 = jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0())
		_ = l_storeFronts
		if (jexc != 0) {
			break
		}
		return StoreFrontView__new_1(jm_getStoreFrontInterface_1__hS(l_storeFronts, l_storeName))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_7cc4db89d50d, "StoreFrontFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_7cc4db89d50d int64 = 0

