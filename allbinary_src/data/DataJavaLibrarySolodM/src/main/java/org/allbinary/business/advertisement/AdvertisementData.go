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
// jpackage org.allbinary.business.advertisement
// jclass AdvertisementData extends Object
// jfield AdvertisementData NAME DESCRIPTION
var AdvertisementData__sinit int64 = 0
var AdvertisementData__sv_instance int64 = 0
func AdvertisementData__sget_instance() int64 {
	AdvertisementData__clinit()
	return AdvertisementData__sv_instance
	return 0
}
func AdvertisementData__sset_instance(v int64) int64 {
	AdvertisementData__clinit()
	AdvertisementData__sv_instance = v
	return v
	return 0
}
func AdvertisementData__clinit() int64 {
	if (AdvertisementData__sinit != 0) {
		return 0
	}
	AdvertisementData__sinit = 1
	Object__clinit()
	AdvertisementData__sv_instance = AdvertisementData__new_0()
	return 0
	return 0
}
func AdvertisementData__initFields(this int64) int64 {
	AdvertisementData__uset_NAME(this, jr_literal(&jls_63d5b8b53900, "ADVERTISEMENT_NAME"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementData__uset_DESCRIPTION(this, jr_literal(&jls_9ba2f5f4d8e9, "ADVERTISEMENT_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementData__s_getInstance_0() int64 {
	AdvertisementData__clinit()
	return AdvertisementData__sget_instance()
	return 0
	return 0
}
func AdvertisementData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementData__initFields(this)
	return 0
	return 0
}
func AdvertisementData__new_0() int64 {
	AdvertisementData__clinit()
	var this int64 = jnew(jcid_AdvertisementData, jsize_AdvertisementData)
	_ = this
	AdvertisementData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_63d5b8b53900 int64 = 0
var jls_9ba2f5f4d8e9 int64 = 0

