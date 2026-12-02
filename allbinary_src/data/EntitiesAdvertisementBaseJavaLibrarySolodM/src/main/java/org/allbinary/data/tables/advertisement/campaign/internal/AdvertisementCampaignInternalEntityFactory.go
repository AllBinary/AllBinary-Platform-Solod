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
// jpackage org.allbinary.data.tables.advertisement.campaign.internal
// jclass AdvertisementCampaignInternalEntityFactory extends Object
var AdvertisementCampaignInternalEntityFactory__sinit int64 = 0
var AdvertisementCampaignInternalEntityFactory__sv_CLASSNAME int64 = 0
func AdvertisementCampaignInternalEntityFactory__sget_CLASSNAME() int64 {
	AdvertisementCampaignInternalEntityFactory__clinit()
	return AdvertisementCampaignInternalEntityFactory__sv_CLASSNAME
	return 0
}
func AdvertisementCampaignInternalEntityFactory__sset_CLASSNAME(v int64) int64 {
	AdvertisementCampaignInternalEntityFactory__clinit()
	AdvertisementCampaignInternalEntityFactory__sv_CLASSNAME = v
	return v
	return 0
}
func AdvertisementCampaignInternalEntityFactory__clinit() int64 {
	if (AdvertisementCampaignInternalEntityFactory__sinit != 0) {
		return 0
	}
	AdvertisementCampaignInternalEntityFactory__sinit = 1
	Object__clinit()
	AdvertisementCampaignInternalEntityFactory__sv_CLASSNAME = jr_literal(&jls_47819cba27ff, "org.allbinary.data.tables.AdvertisementCampaignEntity")
	return 0
	return 0
}
func AdvertisementCampaignInternalEntityFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AdvertisementCampaignInternalEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignInternalEntityFactory__initFields(this)
	return 0
	return 0
}
func AdvertisementCampaignInternalEntityFactory__new_0() int64 {
	AdvertisementCampaignInternalEntityFactory__clinit()
	var this int64 = jnew(jcid_AdvertisementCampaignInternalEntityFactory, jsize_AdvertisementCampaignInternalEntityFactory)
	_ = this
	AdvertisementCampaignInternalEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdvertisementCampaignInternalEntityFactory__s_getInstance_0() int64 {
	AdvertisementCampaignInternalEntityFactory__clinit()
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return AdvertisementCampaignInternalEntity__new_0()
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
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_87135715f88b, "AdvertisementCampaignEntityFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_47819cba27ff int64 = 0
var jls_87135715f88b int64 = 0

