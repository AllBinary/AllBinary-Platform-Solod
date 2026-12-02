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
// jpackage org.allbinary.data.tables.advertisement.areas
// jclass AdvertisementAreasEntityFactory extends Object
var AdvertisementAreasEntityFactory__sinit int64 = 0
var AdvertisementAreasEntityFactory__sv_CLASSNAME int64 = 0
func AdvertisementAreasEntityFactory__sget_CLASSNAME() int64 {
	AdvertisementAreasEntityFactory__clinit()
	return AdvertisementAreasEntityFactory__sv_CLASSNAME
	return 0
}
func AdvertisementAreasEntityFactory__sset_CLASSNAME(v int64) int64 {
	AdvertisementAreasEntityFactory__clinit()
	AdvertisementAreasEntityFactory__sv_CLASSNAME = v
	return v
	return 0
}
func AdvertisementAreasEntityFactory__clinit() int64 {
	if (AdvertisementAreasEntityFactory__sinit != 0) {
		return 0
	}
	AdvertisementAreasEntityFactory__sinit = 1
	Object__clinit()
	AdvertisementAreasEntityFactory__sv_CLASSNAME = jr_literal(&jls_301d969ce544, "org.allbinary.data.tables.AdvertisementEntity")
	return 0
	return 0
}
func AdvertisementAreasEntityFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AdvertisementAreasEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreasEntityFactory__initFields(this)
	return 0
	return 0
}
func AdvertisementAreasEntityFactory__new_0() int64 {
	AdvertisementAreasEntityFactory__clinit()
	var this int64 = jnew(jcid_AdvertisementAreasEntityFactory, jsize_AdvertisementAreasEntityFactory)
	_ = this
	AdvertisementAreasEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdvertisementAreasEntityFactory__s_getInstance_0() int64 {
	AdvertisementAreasEntityFactory__clinit()
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return AdvertisementAreasEntity__new_0()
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
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_89d3bd2277c2, "AdvertisementAreasEntityFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_301d969ce544 int64 = 0
var jls_89d3bd2277c2 int64 = 0

