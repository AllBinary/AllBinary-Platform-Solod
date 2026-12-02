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
// jpackage org.allbinary.business.context.modules.storefront.statistics.advertisements
// jclass StoreFrontAdvertisementsStatisticsData extends Object
// jfield StoreFrontAdvertisementsStatisticsData NAME
var StoreFrontAdvertisementsStatisticsData__sinit int64 = 0
var StoreFrontAdvertisementsStatisticsData__sv_instance int64 = 0
func StoreFrontAdvertisementsStatisticsData__sget_instance() int64 {
	StoreFrontAdvertisementsStatisticsData__clinit()
	return StoreFrontAdvertisementsStatisticsData__sv_instance
	return 0
}
func StoreFrontAdvertisementsStatisticsData__sset_instance(v int64) int64 {
	StoreFrontAdvertisementsStatisticsData__clinit()
	StoreFrontAdvertisementsStatisticsData__sv_instance = v
	return v
	return 0
}
func StoreFrontAdvertisementsStatisticsData__clinit() int64 {
	if (StoreFrontAdvertisementsStatisticsData__sinit != 0) {
		return 0
	}
	StoreFrontAdvertisementsStatisticsData__sinit = 1
	Object__clinit()
	StoreFrontAdvertisementsStatisticsData__sv_instance = StoreFrontAdvertisementsStatisticsData__new_0()
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsData__initFields(this int64) int64 {
	StoreFrontAdvertisementsStatisticsData__uset_NAME(this, jr_literal(&jls_dd6381947585, "STOREFRONT_ADVERTISEMENTS_STATISTICS_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsData__s_getInstance_0() int64 {
	StoreFrontAdvertisementsStatisticsData__clinit()
	return StoreFrontAdvertisementsStatisticsData__sget_instance()
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontAdvertisementsStatisticsData__initFields(this)
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsData__new_0() int64 {
	StoreFrontAdvertisementsStatisticsData__clinit()
	var this int64 = jnew(jcid_StoreFrontAdvertisementsStatisticsData, jsize_StoreFrontAdvertisementsStatisticsData)
	_ = this
	StoreFrontAdvertisementsStatisticsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_dd6381947585 int64 = 0

