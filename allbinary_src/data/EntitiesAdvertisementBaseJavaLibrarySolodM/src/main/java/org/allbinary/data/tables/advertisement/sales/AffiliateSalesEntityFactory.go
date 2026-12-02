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
// jpackage org.allbinary.data.tables.advertisement.sales
// jclass AffiliateSalesEntityFactory extends Object
var AffiliateSalesEntityFactory__sinit int64 = 0
var AffiliateSalesEntityFactory__sv_CLASSNAME int64 = 0
func AffiliateSalesEntityFactory__sget_CLASSNAME() int64 {
	AffiliateSalesEntityFactory__clinit()
	return AffiliateSalesEntityFactory__sv_CLASSNAME
	return 0
}
func AffiliateSalesEntityFactory__sset_CLASSNAME(v int64) int64 {
	AffiliateSalesEntityFactory__clinit()
	AffiliateSalesEntityFactory__sv_CLASSNAME = v
	return v
	return 0
}
func AffiliateSalesEntityFactory__clinit() int64 {
	if (AffiliateSalesEntityFactory__sinit != 0) {
		return 0
	}
	AffiliateSalesEntityFactory__sinit = 1
	Object__clinit()
	AffiliateSalesEntityFactory__sv_CLASSNAME = jr_literal(&jls_478cff9f3bce, "org.allbinary.data.tables.AffiliatesSalesEntity")
	return 0
	return 0
}
func AffiliateSalesEntityFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AffiliateSalesEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AffiliateSalesEntityFactory__initFields(this)
	return 0
	return 0
}
func AffiliateSalesEntityFactory__new_0() int64 {
	AffiliateSalesEntityFactory__clinit()
	var this int64 = jnew(jcid_AffiliateSalesEntityFactory, jsize_AffiliateSalesEntityFactory)
	_ = this
	AffiliateSalesEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AffiliateSalesEntityFactory__s_getInstance_0() int64 {
	AffiliateSalesEntityFactory__clinit()
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return AffiliateSalesEntity__new_0()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_edd8a0a01867, "AffiliateEntityFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_478cff9f3bce int64 = 0
var jls_edd8a0a01867 int64 = 0

