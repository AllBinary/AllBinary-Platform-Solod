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
// jpackage org.allbinary.business.advertisement.search
// jclass AdvertisementSearchData extends Object
// jfield AdvertisementSearchData TITLE PRICE RELEVANCY POPULARITY
var AdvertisementSearchData__sinit int64 = 0
var AdvertisementSearchData__sv_instance int64 = 0
func AdvertisementSearchData__sget_instance() int64 {
	AdvertisementSearchData__clinit()
	return AdvertisementSearchData__sv_instance
	return 0
}
func AdvertisementSearchData__sset_instance(v int64) int64 {
	AdvertisementSearchData__clinit()
	AdvertisementSearchData__sv_instance = v
	return v
	return 0
}
func AdvertisementSearchData__clinit() int64 {
	if (AdvertisementSearchData__sinit != 0) {
		return 0
	}
	AdvertisementSearchData__sinit = 1
	Object__clinit()
	AdvertisementSearchData__sv_instance = AdvertisementSearchData__new_0()
	return 0
	return 0
}
func AdvertisementSearchData__initFields(this int64) int64 {
	AdvertisementSearchData__uset_TITLE(this, jr_literal(&jls_dd417772dde0, "AFFILIATE_TITLE"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementSearchData__uset_PRICE(this, jr_literal(&jls_f3d092d0c1b1, "AFFILIATE_PRICE"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementSearchData__uset_RELEVANCY(this, jr_literal(&jls_f2714ea30979, "AFFILIATE_RELEVANCY"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementSearchData__uset_POPULARITY(this, jr_literal(&jls_cea6f899d220, "AFFILIATE_POPULARITY"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementSearchData__s_getInstance_0() int64 {
	AdvertisementSearchData__clinit()
	return AdvertisementSearchData__sget_instance()
	return 0
	return 0
}
func AdvertisementSearchData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementSearchData__initFields(this)
	return 0
	return 0
}
func AdvertisementSearchData__new_0() int64 {
	AdvertisementSearchData__clinit()
	var this int64 = jnew(jcid_AdvertisementSearchData, jsize_AdvertisementSearchData)
	_ = this
	AdvertisementSearchData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_dd417772dde0 int64 = 0
var jls_f3d092d0c1b1 int64 = 0
var jls_f2714ea30979 int64 = 0
var jls_cea6f899d220 int64 = 0

