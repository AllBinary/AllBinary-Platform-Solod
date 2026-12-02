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
// jpackage org.allbinary.business.context.modules.storefront.statistics
// jclass StoreFrontStatisticsData extends Object
// jfield StoreFrontStatisticsData NAME
var StoreFrontStatisticsData__sinit int64 = 0
var StoreFrontStatisticsData__sv_instance int64 = 0
func StoreFrontStatisticsData__sget_instance() int64 {
	StoreFrontStatisticsData__clinit()
	return StoreFrontStatisticsData__sv_instance
	return 0
}
func StoreFrontStatisticsData__sset_instance(v int64) int64 {
	StoreFrontStatisticsData__clinit()
	StoreFrontStatisticsData__sv_instance = v
	return v
	return 0
}
func StoreFrontStatisticsData__clinit() int64 {
	if (StoreFrontStatisticsData__sinit != 0) {
		return 0
	}
	StoreFrontStatisticsData__sinit = 1
	Object__clinit()
	StoreFrontStatisticsData__sv_instance = StoreFrontStatisticsData__new_0()
	return 0
	return 0
}
func StoreFrontStatisticsData__initFields(this int64) int64 {
	StoreFrontStatisticsData__uset_NAME(this, jr_literal(&jls_cfa452deb789, "STOREFRONT_STATISTICS_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontStatisticsData__s_getInstance_0() int64 {
	StoreFrontStatisticsData__clinit()
	return StoreFrontStatisticsData__sget_instance()
	return 0
	return 0
}
func StoreFrontStatisticsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontStatisticsData__initFields(this)
	return 0
	return 0
}
func StoreFrontStatisticsData__new_0() int64 {
	StoreFrontStatisticsData__clinit()
	var this int64 = jnew(jcid_StoreFrontStatisticsData, jsize_StoreFrontStatisticsData)
	_ = this
	StoreFrontStatisticsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_cfa452deb789 int64 = 0

