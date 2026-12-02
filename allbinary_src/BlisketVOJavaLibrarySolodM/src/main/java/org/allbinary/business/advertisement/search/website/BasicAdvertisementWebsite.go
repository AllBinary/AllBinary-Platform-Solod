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
// jpackage org.allbinary.business.advertisement.search.website
// jclass BasicAdvertisementWebsite extends Object implements AdvertisementWebsiteInterface
// jfield BasicAdvertisementWebsite websiteId
var BasicAdvertisementWebsite__sinit int64 = 0
func BasicAdvertisementWebsite__clinit() int64 {
	if (BasicAdvertisementWebsite__sinit != 0) {
		return 0
	}
	BasicAdvertisementWebsite__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicAdvertisementWebsite__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicAdvertisementWebsite__init_1(this int64, p_websiteId int64) int64 {
	var l_websiteId int64 = p_websiteId
	_ = l_websiteId
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicAdvertisementWebsite__initFields(this)
	BasicAdvertisementWebsite__uset_websiteId(this, l_websiteId)
	return 0
	return 0
}
func BasicAdvertisementWebsite__new_1(p_websiteId int64) int64 {
	BasicAdvertisementWebsite__clinit()
	var this int64 = jnew(jcid_BasicAdvertisementWebsite, jsize_BasicAdvertisementWebsite)
	_ = this
	BasicAdvertisementWebsite__init_1(this, p_websiteId)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicAdvertisementWebsite__m_toString_0(this int64) int64 {
	return BasicAdvertisementWebsite__uget_websiteId(this)
	return 0
	return 0
}

