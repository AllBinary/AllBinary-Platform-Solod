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
// jpackage org.allbinary.business.context.modules.storefront.statistics.users
// jclass StoreFrontUsersStatisticsData extends Object
// jfield StoreFrontUsersStatisticsData NAME NUMBEROFUSERS
var StoreFrontUsersStatisticsData__sinit int64 = 0
var StoreFrontUsersStatisticsData__sv_instance int64 = 0
func StoreFrontUsersStatisticsData__sget_instance() int64 {
	StoreFrontUsersStatisticsData__clinit()
	return StoreFrontUsersStatisticsData__sv_instance
	return 0
}
func StoreFrontUsersStatisticsData__sset_instance(v int64) int64 {
	StoreFrontUsersStatisticsData__clinit()
	StoreFrontUsersStatisticsData__sv_instance = v
	return v
	return 0
}
func StoreFrontUsersStatisticsData__clinit() int64 {
	if (StoreFrontUsersStatisticsData__sinit != 0) {
		return 0
	}
	StoreFrontUsersStatisticsData__sinit = 1
	Object__clinit()
	StoreFrontUsersStatisticsData__sv_instance = StoreFrontUsersStatisticsData__new_0()
	return 0
	return 0
}
func StoreFrontUsersStatisticsData__initFields(this int64) int64 {
	StoreFrontUsersStatisticsData__uset_NAME(this, jr_literal(&jls_4daf2325c73e, "STOREFRONT_USERS_STATISTICS_NAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontUsersStatisticsData__uset_NUMBEROFUSERS(this, jr_literal(&jls_d00be2d19bf2, "STOREFRONT_USERS_STATISTICS_NUMBER_OF_USERS"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontUsersStatisticsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontUsersStatisticsData__initFields(this)
	return 0
	return 0
}
func StoreFrontUsersStatisticsData__new_0() int64 {
	StoreFrontUsersStatisticsData__clinit()
	var this int64 = jnew(jcid_StoreFrontUsersStatisticsData, jsize_StoreFrontUsersStatisticsData)
	_ = this
	StoreFrontUsersStatisticsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontUsersStatisticsData__s_getInstance_0() int64 {
	StoreFrontUsersStatisticsData__clinit()
	return StoreFrontUsersStatisticsData__sget_instance()
	return 0
	return 0
}
var jls_4daf2325c73e int64 = 0
var jls_d00be2d19bf2 int64 = 0

