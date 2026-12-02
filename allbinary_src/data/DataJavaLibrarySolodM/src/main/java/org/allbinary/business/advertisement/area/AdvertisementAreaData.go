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
// jpackage org.allbinary.business.advertisement.area
// jclass AdvertisementAreaData extends Object
// jfield AdvertisementAreaData NAME DESCRIPTION CONSTRAINTS
var AdvertisementAreaData__sinit int64 = 0
var AdvertisementAreaData__sv_instance int64 = 0
func AdvertisementAreaData__sget_instance() int64 {
	AdvertisementAreaData__clinit()
	return AdvertisementAreaData__sv_instance
	return 0
}
func AdvertisementAreaData__sset_instance(v int64) int64 {
	AdvertisementAreaData__clinit()
	AdvertisementAreaData__sv_instance = v
	return v
	return 0
}
func AdvertisementAreaData__clinit() int64 {
	if (AdvertisementAreaData__sinit != 0) {
		return 0
	}
	AdvertisementAreaData__sinit = 1
	Object__clinit()
	AdvertisementAreaData__sv_instance = AdvertisementAreaData__new_0()
	return 0
	return 0
}
func AdvertisementAreaData__initFields(this int64) int64 {
	AdvertisementAreaData__uset_NAME(this, jr_literal(&jls_63d5b8b53900, "ADVERTISEMENT_NAME"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaData__uset_DESCRIPTION(this, jr_literal(&jls_9ba2f5f4d8e9, "ADVERTISEMENT_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaData__uset_CONSTRAINTS(this, jr_literal(&jls_ab3000de92b6, "ADVERTISEMENT_CONSTRAINTS"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementAreaData__s_getInstance_0() int64 {
	AdvertisementAreaData__clinit()
	return AdvertisementAreaData__sget_instance()
	return 0
	return 0
}
func AdvertisementAreaData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaData__initFields(this)
	return 0
	return 0
}
func AdvertisementAreaData__new_0() int64 {
	AdvertisementAreaData__clinit()
	var this int64 = jnew(jcid_AdvertisementAreaData, jsize_AdvertisementAreaData)
	_ = this
	AdvertisementAreaData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_63d5b8b53900 int64 = 0
var jls_9ba2f5f4d8e9 int64 = 0
var jls_ab3000de92b6 int64 = 0

