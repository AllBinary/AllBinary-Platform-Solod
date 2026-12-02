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
// jpackage org.allbinary.business.advertisement.campaign
// jclass AdvertisementCampaignData extends Object
// jfield AdvertisementCampaignData NAME DESCRIPTION CONFIG
var AdvertisementCampaignData__sinit int64 = 0
var AdvertisementCampaignData__sv_instance int64 = 0
func AdvertisementCampaignData__sget_instance() int64 {
	AdvertisementCampaignData__clinit()
	return AdvertisementCampaignData__sv_instance
	return 0
}
func AdvertisementCampaignData__sset_instance(v int64) int64 {
	AdvertisementCampaignData__clinit()
	AdvertisementCampaignData__sv_instance = v
	return v
	return 0
}
func AdvertisementCampaignData__clinit() int64 {
	if (AdvertisementCampaignData__sinit != 0) {
		return 0
	}
	AdvertisementCampaignData__sinit = 1
	Object__clinit()
	AdvertisementCampaignData__sv_instance = AdvertisementCampaignData__new_0()
	return 0
	return 0
}
func AdvertisementCampaignData__initFields(this int64) int64 {
	AdvertisementCampaignData__uset_NAME(this, jr_literal(&jls_c215d689a672, "ADVERTISEMENTCAMPAIGN_NAME"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignData__uset_DESCRIPTION(this, jr_literal(&jls_875cc2a54c57, "ADVERTISEMENTCAMPAIGN_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignData__uset_CONFIG(this, jr_literal(&jls_a3f113002b18, "ADVERTISEMENTCAMPAIGN_CONFIG"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementCampaignData__s_getInstance_0() int64 {
	AdvertisementCampaignData__clinit()
	return AdvertisementCampaignData__sget_instance()
	return 0
	return 0
}
func AdvertisementCampaignData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignData__initFields(this)
	return 0
	return 0
}
func AdvertisementCampaignData__new_0() int64 {
	AdvertisementCampaignData__clinit()
	var this int64 = jnew(jcid_AdvertisementCampaignData, jsize_AdvertisementCampaignData)
	_ = this
	AdvertisementCampaignData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_c215d689a672 int64 = 0
var jls_875cc2a54c57 int64 = 0
var jls_a3f113002b18 int64 = 0

